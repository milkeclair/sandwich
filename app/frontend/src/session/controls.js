import { recording } from '../Diagnostics'
import { Metrics } from '../performance'
import { addSample } from '../samples'
import { $, statusText } from './status'

export function bindControls(state, { video, zoom, fps, monitor, transmit, finish }) {
  const tools = $('#tools')
  tools.ontoggle = () => {
    if (!tools.open && !video.hidden) video.focus({ preventScroll: true })
  }
  function scale() {
    const fit = zoom.value === '100'
    video.style.setProperty('--zoom', fit ? '' : zoom.value + '%')
    video.style.setProperty('--height', fit ? '' : 'auto')
    video.parentElement.scrollTo(0, 0)
  }
  zoom.onchange = () => {
    transmit('reset')
    scale()
    video.focus({ preventScroll: true })
  }
  $('#stats').onclick = () => {
    const session = state.current
    if (!session?.enabled) return
    const output = $('#metrics')
    output.hidden = !output.hidden
    updateStats(session)
    video.focus()
  }
  function updateStats(session) {
    const output = $('#metrics')
    if (session.enabled && recording() && session.metrics) {
      output.textContent = output.hidden ? '' : '計測中…'
      return
    }
    const measuring = session.enabled && (!output.hidden || recording())
    if (session.enabled && Boolean(session.metrics) !== measuring)
      transmit('metrics', { enabled: measuring })
    clearInterval(session.stats)
    output.textContent = ''
    session.metrics = undefined
    if (measuring) {
      const metrics = new Metrics(session.header?.codec ?? 'JPEG')
      session.metrics = metrics
      if (!output.hidden) output.textContent = '計測中…'
      let reading = false
      session.stats = setInterval(async () => {
        if (reading) return
        reading = true
        const text = await metrics.read(session.peer).catch(() => '未取得')
        reading = false
        if (session !== state.current || session.metrics !== metrics) return
        if (!output.hidden) output.textContent = text
        if (recording() && metrics.sample) {
          addSample({
            ...metrics.sample,
            width: video.width,
            height: video.height,
            targetFps: session.header?.fps,
          })
        }
      }, 1000)
    }
  }
  $('#full').onclick = async () => {
    try {
      if (document.fullscreenElement) await document.exitFullscreen()
      else await $('#stage').requestFullscreen()
    } catch {
      statusText('全画面表示に対応していません。')
    }
    video.focus()
  }
  document.addEventListener('visibilitychange', () => {
    if (!window.sandwichAndroid || !state.current) return
    if (state.current.login) {
      if (!document.hidden && state.current.challenge) {
        const challenge = state.current.challenge
        delete state.current.challenge
        state.current.ws.onmessage(challenge)
      }
      return
    }
    if (document.hidden && state.current.role === 'viewer') {
      transmit('reset')
      finish('バックグラウンドに移動したため切断しました。')
    }
  })
  window.addEventListener('pagehide', () => finish('接続を終了しました。', { pause: true }))
  fps.onchange = () => {
    transmit('rate', { fps: Number(fps.value) })
    video.focus({ preventScroll: true })
  }
  monitor.onchange = () => {
    const session = state.current
    if (!session?.enabled) return
    const screen = Number(monitor.value)
    video.parentElement.scrollTo(0, 0)
    transmit('reset')
    transmit('select', { screen })
    if (session !== state.current) return
    session.enabled = false
    updateStats(session)
    $('#size').textContent = ''
    monitor.disabled = true
    fps.disabled = true
    session.generation++
    session.screen = screen
    statusText('モニターを切り替えています…')
    session.timer = setTimeout(() => {
      if (session === state.current) finish('切り替えがタイムアウトしました。')
    }, 10000)
  }
  return { scale, updateStats }
}
