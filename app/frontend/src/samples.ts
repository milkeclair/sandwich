const hostFields = [
  'hostIntervalUs',
  'targetBps',
  'hostFrames',
  'hostBuffered',
  'captureUsMean',
  'captureUsP95',
  'captureUsMax',
  'convertUsMean',
  'convertUsP95',
  'convertUsMax',
  'compressUsMean',
  'compressUsP95',
  'compressUsMax',
  'writeUsMean',
  'writeUsP95',
  'writeUsMax',
  'frameBytesMean',
  'frameBytesP95',
  'frameBytesMax',
]

export function hostSample(raw: unknown) {
  const values: Record<string, number> = {}
  if (raw && typeof raw === 'object') {
    for (const [key, value] of Object.entries(raw)) {
      if (
        hostFields.includes(key) &&
        typeof value === 'number' &&
        Number.isSafeInteger(value) &&
        value >= 0
      )
        values[key] = value
    }
  }
  return values
}

const fields = [
  ...hostFields,
  'width',
  'height',
  'targetFps',
  'intervalMs',
  'fps',
  'drawn',
  'decoded',
  'drawLossPct',
  'decodeMs',
  'encodeMs',
  'rttMs',
  'rxKbps',
  'txKbps',
  'jitterMs',
  'received',
  'missing',
  'retransmitted',
  'packetLossPct',
]
const history: { time: number; line: string }[] = []
let bytes = 0
const duration = 15 * 60 * 1000
const listeners = new Set<() => void>()

export function observeSamples(listener: () => void) {
  listeners.add(listener)
  return () => {
    listeners.delete(listener)
  }
}
export function hasSamples() {
  return history.length > 0
}
export function clearSamples() {
  history.length = 0
  bytes = 0
  for (const listener of listeners) listener()
}
export function addSample(sample: Record<string, number | undefined>) {
  const first = !hasSamples()
  const time = performance.now()
  const row: Record<string, number> = { timeMs: Date.now() }
  // WebRTCの統計には通信先やトラックの識別子も含まれる。
  for (const key of fields) {
    const value = sample[key]
    if (typeof value === 'number' && Number.isFinite(value)) row[key] = Number(value.toFixed(3))
  }
  // 数値と固定のASCIIキーだけなので、改行を含めても文字数とUTF-8のバイト数が一致する。
  const line = JSON.stringify(row)
  history.push({ time, line })
  bytes += line.length + 1
  while (history.length > 900 || bytes > 1024 * 1024 || time - history[0].time >= duration) {
    bytes -= history[0].line.length + 1
    history.shift()
  }
  if (first) for (const listener of listeners) listener()
}
export function samples() {
  return history.map((row) => row.line).join('\n')
}
