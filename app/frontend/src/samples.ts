const hostFields = [
  'hostIntervalUs',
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
  while (history.length >= 900 || (history.length && time - history[0].time >= duration))
    history.shift()
  history.push({ time, line: JSON.stringify(row) })
  if (first) for (const listener of listeners) listener()
}
export function samples() {
  return history.map((row) => row.line).join('\n')
}
