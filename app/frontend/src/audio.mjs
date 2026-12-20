const rate = 48000
const fade = 0.002

export function schedule(next, now) {
  // 遅れて届いた音声を再開直後に捨てると、次の到着遅れで再び再生待ちが尽きる。
  const queued = Math.round((next - now) * rate)
  if (queued > 0.055 * rate) return
  if (!next) return now + 0.015
  if (queued <= fade * rate) return now + 0.005
  return next
}

// 受信側では通信中に抜けた区間が分からない。通常の傾きから外れた段差だけをならす。
export function join(samples, previous, slope, skipped) {
  const jump = Math.abs(samples[0] - previous)
  const adjacent = Math.max(slope, variation(samples, 0))
  if (!skipped && jump <= Math.max(0.04, 4 * adjacent)) return
  const length = fade * rate
  for (let i = 0; i < length; i++) {
    samples[i] = previous + (samples[i] - previous) * (i / length)
  }
}

function variation(samples, start) {
  let peak = 0
  for (let i = start + 1; i < start + 8; i++) {
    peak = Math.max(peak, Math.abs(samples[i] - samples[i - 1]))
  }
  return peak
}

export function playback(button) {
  let context
  try {
    // 出力が44.1 kHzのとき、10msごとに変換すると音の境目で波形が飛ぶ。
    context = new AudioContext({ latencyHint: 'interactive', sampleRate: rate })
  } catch {
    return
  }
  let next = 0
  let muted = false
  let skipped = false
  let previous = 0
  let slope = 0
  function label() {
    button.textContent = muted || context.state !== 'running' ? '音声を再生' : '消音'
  }
  context.onstatechange = label
  const gain = context.createGain()
  gain.connect(context.destination)
  const envelope = context.createGain()
  envelope.connect(gain)
  function resume() {
    context.resume().catch(label)
  }
  button.onclick = () => {
    muted = !muted && context.state === 'running'
    gain.gain.value = muted ? 0 : 1
    if (!muted) resume()
    label()
    document.querySelector('canvas')?.focus({ preventScroll: true })
  }
  // 接続ボタンの操作中に開始し、承認待ちでWebViewの再生許可が失われるのを防ぐ。
  resume()
  return {
    play(data) {
      if (!(data instanceof ArrayBuffer) || data.byteLength !== 960) return
      if (button.hidden) {
        label()
        button.hidden = false
      }
      if (muted || context.state !== 'running') return
      const now = context.currentTime
      const start = schedule(next, now)
      if (start === undefined) {
        skipped = true
        return
      }
      // 次の音声が間に合ったときだけ、直前の末尾のフェードを取り消す。
      const level = envelope.gain
      if (start === next) {
        level.cancelScheduledValues(next - fade)
      } else {
        level.setValueAtTime(0, start)
        level.linearRampToValueAtTime(1, start + fade)
      }
      const buffer = context.createBuffer(1, 480, rate)
      const samples = buffer.getChannelData(0)
      const view = new DataView(data)
      for (let i = 0; i < samples.length; i++) samples[i] = view.getInt16(i * 2, true) / 32768
      if (start === next) join(samples, previous, slope, skipped)
      skipped = false
      previous = samples[samples.length - 1]
      slope = variation(samples, samples.length - 8)
      const source = context.createBufferSource()
      source.buffer = buffer
      source.connect(envelope)
      source.start(start)
      next = start + buffer.duration
      level.setValueAtTime(1, next - fade)
      level.linearRampToValueAtTime(0, next)
    },
    close() {
      button.hidden = true
      button.onclick = null
      context.onstatechange = null
      envelope.disconnect()
      gain.disconnect()
      context.close().catch(() => {})
    },
  }
}
