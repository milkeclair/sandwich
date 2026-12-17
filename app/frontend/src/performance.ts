function format(value: number | undefined, unit: string) {
  return value === undefined ? '未取得' : value.toFixed(1) + unit
}
export class Metrics {
  track?: string
  codec: string
  constructor(codec: string) {
    this.codec = codec
  }
  frames = 0
  received = 0
  decoded = 0
  decode = 0
  encode?: number
  previous?: { time: number; rx: number; tx: number }
  start = performance.now()
  async read(peer: RTCPeerConnection) {
    const now = performance.now()
    const fps = (this.frames * 1000) / (now - this.start)
    const loss = this.received ? 100 * (1 - this.frames / this.received) : undefined
    const decode = this.decoded ? this.decode / this.decoded : undefined
    this.start = now
    this.frames = this.received = this.decode = this.decoded = 0
    let rtt: number | undefined
    let rx: number | undefined
    let tx: number | undefined
    let jitter: number | undefined
    let lost: number | undefined
    const reports = await peer.getStats()
    for (const item of reports.values()) {
      if (!this.track || item.type !== 'inbound-rtp' || item.trackIdentifier !== this.track)
        continue
      if (Number.isFinite(item.jitter)) jitter = item.jitter * 1000
      if (Number.isFinite(item.packetsLost)) lost = item.packetsLost
    }
    for (const report of reports.values()) {
      if (report.type !== 'candidate-pair' || !report.nominated || report.state !== 'succeeded')
        continue
      rtt =
        report.currentRoundTripTime === undefined ? undefined : report.currentRoundTripTime * 1000
      const last = this.previous
      if (last && now > last.time) {
        rx = ((report.bytesReceived - last.rx) * 8) / (now - last.time)
        tx = ((report.bytesSent - last.tx) * 8) / (now - last.time)
      }
      this.previous = { rx: report.bytesReceived, tx: report.bytesSent, time: now }
      break
    }
    return [
      '操作側 ' + this.codec,
      format(fps, ' FPS'),
      '描画落ち ' + format(loss, '%'),
      'RTT ' + format(rtt, ' ms'),
      '受信 ' + format(rx, ' kbps'),
      '送信 ' + format(tx, ' kbps'),
      '復号 ' + format(decode, ' ms'),
      'ホスト符号化 ' + format(this.encode, ' ms'),
      'ジッター ' + format(jitter, ' ms'),
      '累積パケットロス ' + (lost === undefined ? '未取得' : lost + ' 個'),
    ].join(' ｜ ')
  }
}
