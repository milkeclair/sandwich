function format(value: number | undefined, unit: string) {
  return value === undefined ? '未取得' : value.toFixed(1) + unit
}
export class Metrics {
  frames = 0
  received = 0
  decode = 0
  encode?: number
  previous?: { time: number; rx: number; tx: number }
  start = performance.now()
  async read(peer: RTCPeerConnection) {
    const now = performance.now()
    const fps = (this.frames * 1000) / (now - this.start)
    const loss = this.received ? 100 * (1 - this.frames / this.received) : undefined
    const decode = this.frames ? this.decode / this.frames : undefined
    this.start = now
    this.frames = this.received = this.decode = 0
    let rtt: number | undefined
    let rx: number | undefined
    let tx: number | undefined
    const reports = await peer.getStats()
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
      '操作側 JPEG',
      format(fps, ' FPS'),
      '描画落ち ' + format(loss, '%'),
      'RTT ' + format(rtt, ' ms'),
      '受信 ' + format(rx, ' kbps'),
      '送信 ' + format(tx, ' kbps'),
      '復号 ' + format(decode, ' ms'),
      'ホスト符号化 ' + format(this.encode, ' ms'),
      'ジッター・パケットロス 未取得',
    ].join(' ｜ ')
  }
}
