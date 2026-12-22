import { $, showPartner, statusText } from './status'

export function bindHost(state, { bridge, tray, request, finish, retry, describe }) {
  $('#share').onclick = (e) => {
    if (
      !e.isTrusted ||
      !bridge ||
      state.current?.role !== 'host' ||
      state.current.token ||
      !state.current.device
    )
      return
    const session = state.current
    if ($('#prompt').hidden) return
    $('#prompt').hidden = true
    statusText('相手の確認を待っています…')
    consent(session).catch(() => {
      if (state.current === session) finish('許可を確認できません。')
    })
  }
  async function consent(session) {
    const { ready } = await request('consent', session.device, undefined, undefined, {
      local: session.nonce,
    })
    if (ready) await approve(session)
  }
  async function approve(session) {
    if (session !== state.current || session.role !== 'host' || session.token || !session.device)
      return
    $('#prompt').hidden = true
    const local = session.nonce
    await request('authorize', session.device, undefined, undefined, { local })
    if (session !== state.current || session.nonce !== local) return
    $('#comparison').hidden = true
    $('#digits').textContent = ''
    session.token = local
    tray('connecting')
    native(session, 'allow')

    statusText('端末間の通信を確立しています…')
  }
  $('#reject').onclick = () => {
    state.current.pending = false
    state.current.ws.send('{"type":"reject"}')
  }
  function native(session, kind, props = {}) {
    bridge.postMessage('sandwich:' + JSON.stringify({ ...props, kind, id: session.token }))
  }
  window.sandwichReply = (reply) => {
    const session = state.current
    if (!session?.token || session.token !== reply.id) return
    switch (reply.kind) {
      case 'blocked':
        session.blockReason = reply.value
        break
      case 'offer':
        describe(session, 'offer', reply.value).catch(() => {
          if (state.current === session) finish('接続情報に署名できません。')
        })
        break
      case 'active':
        tray('sharing')
        session.active = true
        request('register', session.device, undefined, undefined, { local: session.nonce }).catch(
          () => {
            if (session === state.current) finish('端末を登録できません。')
          },
        )
        showPartner(session)
        statusText(
          window.sandwichAndroid ? '遠隔操作中 · 「切断」で共有停止' : '遠隔操作中 · F12 で切断',
        )
        $('#identity').textContent = ''
        break
      case 'viewer_revoked':
        session.viewerRevoked()
        break
      case 'revoked':
      case 'expired':
        session.halt(reply.kind)
        break
      case 'lost':
        retry(session)
        break
      case 'end':
        finish(reply.value)
        break
    }
  }
  return { approve, native }
}
