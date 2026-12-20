import { $, statusText } from './status'

export function comparisons(state, { request, finish, tray, approve }) {
  function show(code, viewer) {
    if (!/^[0-9]{3} [0-9]{3} [0-9]{3}$/.test(code)) throw Error()
    $('#digits').textContent = code
    $('#comparison').hidden = false
    $('#match').hidden = !viewer
  }
  async function matched(session) {
    if (session.sent) return
    session.sent = true
    const { signature } = await request('matched', session.device, undefined, undefined, {
      local: session.nonce,
    })
    if (state.current !== session) return
    session.ws.send(JSON.stringify({ type: 'checked', signature }))
    session.matched = true
    $('#match').hidden = true
    statusText('相手の許可を待っています…')
  }
  $('#match').onclick = (event) => {
    const session = state.current
    if (!event.isTrusted || session?.role !== 'viewer' || $('#match').hidden) return
    matched(session).catch(() => {
      if (state.current === session) finish('確認を送信できません。')
    })
  }
  async function exchange(session, msg) {
    const { device, role, ws } = session
    const data = { local: session.nonce, remote: session.remote, proof: msg }
    if (msg.type === 'request') {
      const { proof } = await request('accept', device, undefined, undefined, {
        ...data,
        commitment: msg.commitment,
      })
      if (state.current === session) ws.send(JSON.stringify({ type: 'hostKey', ...proof }))
    } else if (msg.type === 'hostKey' && role === 'viewer') {
      const result = await request('reveal', device, undefined, undefined, data)
      if (state.current !== session) return
      ws.send(JSON.stringify({ type: 'viewerKey', ...result.proof }))
      if (result.compare) {
        show(result.code, true)
        statusText('相手の画面と確認コードを見比べてください。')
      } else await matched(session)
    } else if (msg.type === 'viewerKey' && role === 'host') {
      const { known, automatic, compare, code } = await request(
        'compare',
        device,
        undefined,
        undefined,
        data,
      )
      if (state.current !== session) return
      $('#waiting').hidden = true
      if (!compare && known && automatic) {
        session.consent = true
        return
      }
      $('#identity').textContent = [
        session.email,
        session.name ? '申告名 ' + session.name : '',
        device.id,
        device.key,
      ]
        .filter(Boolean)
        .join(' · ')
      $('#forget').hidden = !known
      $('#share').textContent = compare ? '一致して許可' : '接続を許可'
      if (compare) show(code, false)
      tray('request')
      $('#prompt').hidden = false
      statusText('60秒以内に応答してください。')
    } else if (msg.type === 'checked' && role === 'host') {
      await request('checked', device, undefined, undefined, data)
      if (state.current !== session) return
      session.matched = true
      if (session.consent) await approve(session)
    } else throw Error()
  }
  return exchange
}
