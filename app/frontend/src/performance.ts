function format(value: number | undefined, unit: string) {
  return value === undefined || !Number.isFinite(value) ? '未取得' : value.toFixed(1) + unit
}
function bitrate(bytes: number, previous: number, elapsed: number) {
  if (!Number.isFinite(bytes) || !Number.isFinite(previous) || bytes < previous) return undefined
  return ((bytes - previous) * 8) / elapsed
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
  previous?: { id: string; time: number; rx: number; tx: number }
  private inbound?: { id: string; frames: number; seconds: number }
  private presented?: number
  start = performance.now()
  present(count: number) {
    this.received += this.presented === undefined ? 1 : Math.max(1, count - this.presented)
    this.presented = count
  }
  async read(peer: Pick<RTCPeerConnection, 'getStats'>) {
    const now = performance.now()
    const fps = (this.frames * 1000) / (now - this.start)
    const drawn = this.frames
    let loss = this.received ? 100 * (1 - this.frames / this.received) : undefined
    let decode = this.decoded ? this.decode / this.decoded : undefined
    this.start = now
    this.frames = this.received = this.decode = this.decoded = 0
    let rtt: number | undefined
    let rx: number | undefined
    let tx: number | undefined
    let jitter: number | undefined
    let lost: number | undefined
    const previous = this.inbound
    this.inbound = undefined
    const reports = await peer.getStats()
    let selected: string | undefined
    for (const item of reports.values()) {
      if (item.type === 'transport' && item.selectedCandidatePairId)
        selected = item.selectedCandidatePairId
      if (!this.track || item.type !== 'inbound-rtp' || item.trackIdentifier !== this.track)
        continue
      // 直接描画には動画要素のフレーム単位の復号時間がない。
      if (Number.isFinite(item.framesDecoded)) {
        this.inbound = { id: item.id, frames: item.framesDecoded, seconds: item.totalDecodeTime }
        if (previous && previous.id === item.id) {
          const frames = item.framesDecoded - previous.frames
          const seconds = item.totalDecodeTime - previous.seconds
          if (frames > 0) {
            loss ??= Math.max(0, 100 * (1 - drawn / frames))
            if (seconds >= 0) decode ??= (seconds * 1000) / frames
          }
        }
      }
      if (Number.isFinite(item.jitter)) jitter = item.jitter * 1000
      if (Number.isFinite(item.packetsLost)) lost = item.packetsLost
    }
    const last = this.previous
    this.previous = undefined
    for (const report of reports.values()) {
      if (report.type !== 'candidate-pair' || report.state !== 'succeeded') continue
      // ブラウザでは経路変更後も以前の候補にnominatedが残り得る。Pionからは選択済みの候補だけが届く。
      if (selected ? report.id !== selected : !report.nominated) continue
      if (Number.isFinite(report.currentRoundTripTime)) rtt = report.currentRoundTripTime * 1000
      if (last && last.id === report.id && now > last.time) {
        rx = bitrate(report.bytesReceived, last.rx, now - last.time)
        tx = bitrate(report.bytesSent, last.tx, now - last.time)
      }
      this.previous = { id: report.id, rx: report.bytesReceived, tx: report.bytesSent, time: now }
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
