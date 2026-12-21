import { playback } from './audio.mjs'
import { devices } from './devices'
import { cancelMove } from './pointer.mjs'
import { channel } from './session/channel'
import { bindControls } from './session/controls'
import { bindDevices } from './session/devices'
import { display } from './session/display'
import { bindHome, bindTray } from './session/home'
import { bindHost } from './session/host'
import { bindInput } from './session/input'
import { messages } from './session/messages'
import { peer } from './session/peer'
import { socket } from './session/socket'
import { $, closeMessage, statusText } from './session/status'
import { bindUpdates } from './session/updates'

export { closeMessage, parseID } from './session/status'
export function startApp(token, platform) {
  const video = $('canvas')
  const monitor = $('#monitor')
  const fps = $('#fps')
  const zoom = $('#zoom')
  const handler =
    window.sandwichAndroid ?? window.chrome?.webview ?? window.webkit?.messageHandlers?.external
  const bridge = handler && {
    postMessage(raw) {
      const message =
        token && raw.startsWith('sandwich:') ? `sandwich:${token}:${raw.slice(9)}` : raw
      handler.postMessage(message)
    },
  }
  const tray = bindTray(token ? bridge : undefined)
  const updates = $('#updates')
  const request = devices(bridge)
  const home = $('#home')
  const state = {
    current: null,
    opening: undefined,
    cancelled: undefined,
    pendingRetry: undefined,
    sound: undefined,
    deferredCheck: undefined,
  }
  const view = { video, monitor, fps, zoom }
  const transmit = bindInput(state, { video, finish })
  const { scale, updateStats } = bindControls(state, { ...view, transmit, finish })
  const output = display(state, { ...view, tray, request, finish, updateStats })
  const receive = channel(state, { token, platform, video, fps, ...output, retry, finish })
  const viewer = peer(state, { video, bridge, ...output, receive, retry, finish, describe })
  const host = bindHost(state, { bridge, tray, request, finish, retry, describe })
  const listen = messages(state, { updates, platform, request, tray, finish, ...host, ...viewer })
  const actions = bindHome(state, { token, bridge, updates, transmit, tray, connect, finish })
  const start = socket(state, { bridge, tray, retry, finish, listen, ...actions })
  bindDevices(state, { bridge, home, request, connect, finish })
  window.startListening = actions.startListening
  bindUpdates(state, { token, home, bridge, finish, connect })
  if (window.sandwichAndroid) bridge?.postMessage('sandwich:startup')

  async function connect(role, target, resume) {
    if (role === 'viewer' && state.current?.waiting && !home.inert)
      finish('発信に切り替えます。', { pause: true })
    if (state.current || state.opening || home.inert) return
    if (role === 'host') state.listening = true
    if (role === 'viewer') $('#outcome').textContent = ''
    const previous = state.cancelled
    if (role === 'viewer') state.cancelled = undefined
    const attempt = { role, resume }
    state.opening = attempt
    tray(resume ? 'resuming' : role === 'host' ? 'starting' : 'connecting')
    if (role === 'viewer' && !resume) state.sound = playback($('#sound'))
    $('#home').hidden = true
    $('#end').hidden = false
    statusText('端末鍵を確認中です。')
    try {
      const { self, devices } = await request('list')
      if (state.opening !== attempt) return
      if (target === self.id) return finish('この端末自身には接続できません。')
      if (resume) {
        const { known } = await request('known', resume.device)
        if (state.opening !== attempt) return
        if (!known) return finish('登録が解除されたため再接続を中止しました。')
      }
      // 取り消した要求は再送しない。利用者が同じ登録先を選び直したときだけ受付再開を待つ。
      const restarting = previous && previous.id === target && performance.now() < previous.until
      const saved =
        restarting && devices.find((item) => item.id === target && item.key === previous.key)
      start(role, target ?? self.id, saved ? { device: saved, attempt: 0 } : resume)
    } catch {
      if (state.opening === attempt) finish('OSの鍵保管と登録情報を確認してください。')
    } finally {
      if (state.opening === attempt) state.opening = undefined
    }
  }
  function retry(session) {
    if (state.current !== session) return
    const { role, device } = session
    const attempt = session.active ? 0 : session.resume?.attempt
    if ((!device && !session.resume) || attempt === undefined || attempt >= 3)
      return finish(closeMessage(session, '通信が途切れたため終了しました。'))
    const remote = session.resume?.device ?? device
    const seconds = 2 ** attempt
    finish(`通信が途切れました。${seconds}秒後に再接続します（${attempt + 1}/3）。`, {
      reconnecting: true,
    })
    $('#home').hidden = true
    $('#end').hidden = false
    state.pendingRetry = setTimeout(() => {
      state.pendingRetry = undefined
      connect(role, role === 'viewer' ? remote.id : undefined, {
        device: remote,
        attempt: attempt + 1,
      })
    }, seconds * 1000)
  }
  function finish(text, { reconnecting = false, pause = false, level } = {}) {
    const interrupted = !!state.pendingRetry
    clearTimeout(state.pendingRetry)
    state.pendingRetry = undefined
    tray(reconnecting ? 'resuming' : 'idle')
    if (reconnecting) state.sound?.detach()
    else {
      state.sound?.close()
      state.sound = undefined
    }
    const opening = state.opening
    opening?.cancel?.()
    state.opening = undefined
    $('#remote').textContent = ''
    $('#partner').hidden = true
    const session = state.current
    state.current = null
    $('#comparison').hidden = true
    $('#digits').textContent = ''
    $('#match').hidden = true
    if (session?.nonce && session.exchanging)
      request('discard', undefined, undefined, undefined, { local: session.nonce }).catch(() => {})
    if (session) {
      cancelMove(session)
      clearInterval(session.pulse)
      delete window.sandwichPulse
      clearInterval(session.stats)
      $('#metrics').hidden = true
      $('#metrics').textContent = ''
      if (document.fullscreenElement) document.exitFullscreen().catch(() => {})
      if (session.token) host.native(session, 'stop')
      clearTimeout(session.lease)
      clearTimeout(session.timer)
      clearTimeout(session.wait)
      if (!reconnecting && session.channel?.readyState === 'open') {
        try {
          session.channel.send(session.stop ?? '{"kind":"stop"}')
        } catch {}
      }
      for (const reader of session.readers?.values() ?? []) reader.cancel().catch(() => {})
      for (const player of session.players?.values() ?? []) {
        player.pause()
        player.srcObject = null
      }
      session.peer?.close()
      session.ws.close()
    }
    $('#rate').hidden = true
    fps.value = '30'
    zoom.value = '100'
    scale()
    video.width = 0
    monitor.replaceChildren()
    video.hidden =
      $('#end').hidden =
      $('#waiting').hidden =
      $('#prompt').hidden =
      $('#tools').hidden =
        true
    actions.resetHome()
    statusText(text, level)
    if (reconnecting || pause) return
    if (session) state.deferredCheck?.()
    if (
      state.listening &&
      (interrupted ||
        session?.device ||
        (session ?? opening)?.resume ||
        (session ?? opening)?.role === 'viewer')
    ) {
      $('#outcome').textContent = text
      connect('host')
    }
  }
  async function describe(session, type, sdp) {
    const { signature } = await request('seal', session.device, undefined, {
      type,
      sdp,
      local: session.nonce,
      remote: session.remote,
    })
    if (state.current === session) session.ws.send(JSON.stringify({ type, sdp, signature }))
  }
}
