import { desktop } from '../desktop'
import { cancelMove } from '../pointer.mjs'
import { enableInput } from './input'
import { login } from './login'
import { $, showPartner, statusText } from './status'

export function bindDesktop(state, { video, bridge, tray, finish, retry }) {
  return (msg) => {
    const session = state.current
    if (
      session?.role !== 'viewer' ||
      !session.matched ||
      !session.device ||
      !session.nonce ||
      msg.id !== session.nonce
    )
      return
    if (msg.kind === 'start' && !session.peer && !session.channel) {
      session.protocol = msg.protocol
      session.system = msg.protocol === 'vnc' ? 'WayVNC' : 'Windows'
      attach(session)
    } else if (
      msg.kind === 'login' &&
      session.desktop &&
      !session.active &&
      !session.closeLogin &&
      session.channel?.readyState === 'open'
    ) {
      session.closeLogin = login(session, msg, bridge)
    } else if (msg.kind === 'picture') {
      void session.desktop?.receive(msg.picture)
    } else if (msg.kind === 'end' && session.desktop) {
      if (session.channel?.readyState !== 'open') return
      if (msg.reason === 'handoff' && session.active && session.protocol === 'vnc')
        return retry(session)
      const message =
        msg.reason === 'certificate'
          ? session.system + 'の証明書を確認できません。'
          : msg.reason === 'login'
            ? session.system + 'の本人認証を完了できませんでした。'
            : session.system + 'の復旧接続が終了しました。'
      finish(message)
    }
  }

  function attach(session) {
    const id = session.nonce
    let seq = 0
    function post(event) {
      bridge.postMessage(`sandwich:desktop:${JSON.stringify({ ...event, id, seq: ++seq })}`)
    }

    const channel = {
      readyState: 'open',
      bufferedAmount: 0,
      send(raw) {
        const event = JSON.parse(raw)
        if (channel.readyState !== 'open' || event.kind === 'stop') return
        post(event)
      },
    }
    session.channel = channel
    session.desktop = desktop(video, {
      next() {
        if (session === state.current) post({ kind: 'next' })
      },
      shown(generation) {
        if (session !== state.current) return
        cancelMove(session)
        session.keys?.clear()
        session.drag = session.wheel = undefined
        session.generation = generation
        post({ kind: 'shown', generation })
        session.active = true
        enableInput(session)
        clearTimeout(session.timer)
        $('#monitor').parentElement.hidden = $('#stats').hidden = true
        $('#size').textContent = `${video.width} × ${video.height}`
        video.hidden = $('#tools').hidden = false
        showPartner(session)
        tray('viewing')
        statusText(session.system + 'を操作中')
        video.focus()
      },
      failed() {
        if (session === state.current) finish(session.system + 'の復旧画面を表示できません。')
      },
    })
    session.peer = {
      close() {
        if (channel.readyState === 'closed') return
        channel.readyState = 'closed'
        session.enabled = false
        session.closeLogin?.()
        session.desktop.close()
        cancelMove(session)
        $('#monitor').parentElement.hidden = $('#stats').hidden = false
        post({ kind: 'stop' })
      },
    }
  }
}
