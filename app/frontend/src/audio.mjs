export function playback(button) {
  let context
  try {
    context = new AudioContext({ latencyHint: 'interactive' })
  } catch {
    return
  }
  let next = 0
  let muted = false
  function label() {
    button.textContent = muted || context.state !== 'running' ? '音声を再生' : '消音'
  }
  context.onstatechange = label
  const gain = context.createGain()
  gain.connect(context.destination)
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
      if (next > now + 0.04) return
      if (next <= now) next = now + 0.015
      const buffer = context.createBuffer(1, 480, 48000)
      const samples = buffer.getChannelData(0)
      const view = new DataView(data)
      for (let i = 0; i < samples.length; i++) samples[i] = view.getInt16(i * 2, true) / 32768
      const source = context.createBufferSource()
      source.buffer = buffer
      source.connect(gain)
      source.start(next)
      next += buffer.duration
    },
    close() {
      button.hidden = true
      button.onclick = null
      context.onstatechange = null
      gain.disconnect()
      context.close().catch(() => {})
    },
  }
}
