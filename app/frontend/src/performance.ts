import { hostSample } from './samples'

function format(value: number | undefined, unit: string) {
  return value === undefined || !Number.isFinite(value) ? '未取得' : value.toFixed(1) + unit
}
function bitrate(bytes: number, previous: number, elapsed: number) {
  if (!Number.isFinite(bytes) || !Number.isFinite(previous) || bytes < previous) return undefined
  return ((bytes - previous) * 8) / elapsed
}

function delta(current: number, previous?: number) {
  if (
    !Number.isSafeInteger(current) ||
    previous === undefined ||
    !Number.isSafeInteger(previous) ||
    current < previous
  )
    return
  return current - previous
}

export class Metrics {
  sample?: Record<string, number | undefined>

  host?: unknown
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
  private inbound?: {
    id: string
    track: string
    frames: number
    seconds: number
    received: number
    lost: number
    retransmitted: number
  }
  private presented?: number
  start = performance.now()
  present(count: number) {
    this.received += this.presented === undefined ? 1 : Math.max(1, count - this.presented)
    this.presented = count
  }
  async read(peer: Pick<RTCPeerConnection, 'getStats'>) {
    const now = performance.now()
    const interval = now - this.start
    const fps = interval > 0 ? (this.frames * 1000) / interval : undefined
    const track = this.track
    const host = hostSample(this.host)
    this.host = undefined
    const encode = this.encode
    this.sample = undefined
    this.encode = undefined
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
    const last = this.previous
    this.previous = undefined
    let received: number | undefined
    let missing: number | undefined
    let retransmitted: number | undefined
    let decoded: number | undefined
    const reports = await peer.getStats()
    let selected: string | undefined
    for (const item of reports.values()) {
      if (item.type === 'transport' && item.selectedCandidatePairId)
        selected = item.selectedCandidatePairId
      if (!track || item.type !== 'inbound-rtp' || item.trackIdentifier !== track) continue
      this.inbound = {
        id: item.id,
        track,
        frames: item.framesDecoded,
        seconds: item.totalDecodeTime,
        received: item.packetsReceived,
        lost: item.packetsLost,
        retransmitted: item.retransmittedPacketsReceived,
      }
      if (previous && previous.id === item.id && previous.track === track) {
        received = delta(item.packetsReceived, previous.received)
        missing = delta(item.packetsLost, previous.lost)
        retransmitted = delta(item.retransmittedPacketsReceived, previous.retransmitted)
        decoded = delta(item.framesDecoded, previous.frames)
        // 直接描画には動画要素のフレーム単位の復号時間がない。
        if (decoded) {
          const seconds = item.totalDecodeTime - previous.seconds
          loss ??= Math.max(0, 100 * (1 - drawn / decoded))
          if (seconds >= 0) decode ??= (seconds * 1000) / decoded
        }
      }
      if (Number.isFinite(item.jitter)) jitter = item.jitter * 1000
      if (Number.isFinite(item.packetsLost)) lost = item.packetsLost
    }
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
    const packetLoss =
      received !== undefined && missing !== undefined && received + missing > 0
        ? (100 * missing) / (received + missing)
        : undefined
    this.sample = {
      ...host,
      intervalMs: interval,
      fps,
      drawn,
      decoded,
      drawLossPct: loss,
      decodeMs: decode,
      encodeMs: encode,
      rttMs: rtt,
      rxKbps: rx,
      txKbps: tx,
      jitterMs: jitter,
      received,
      missing,
      retransmitted,
      packetLossPct: packetLoss,
    }
    return [
      '操作側 ' + this.codec,
      format(fps, ' FPS'),
      '描画落ち ' + format(loss, '%'),
      'RTT ' + format(rtt, ' ms'),
      '受信 ' + format(rx, ' kbps'),
      '送信 ' + format(tx, ' kbps'),
      '復号 ' + format(decode, ' ms'),
      ...(host.hostFrames
        ? [
            '映像目標 ' + format(host.targetBps / 1000000, ' Mbps'),
            '取得 ' + format(host.captureUsMean / 1000, ' ms'),
            '色変換 ' + format(host.convertUsMean / 1000, ' ms'),
            '圧縮 ' + format(host.compressUsMean / 1000, ' ms'),
            '送出 ' + format(host.writeUsMean / 1000, ' ms'),
          ]
        : ['ホスト符号化 ' + format(encode, ' ms')]),
      'ジッター ' + format(jitter, ' ms'),
      '区間損失率 ' + format(packetLoss, '%'),
      '累積パケットロス ' + (lost === undefined ? '未取得' : lost + ' 個'),
    ].join(' ｜ ')
  }
}
