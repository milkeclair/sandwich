import { version } from '../../../../signaling/src/release'
import { comparisons } from './comparison'
import { $, statusText } from './status'

export function messages(
  state,
  { updates, platform, request, tray, finish, native, approve, prepare, prepareLinux, send },
) {
  const exchange = comparisons(state, { request, tray, finish, approve })
  async function verify(session, msg) {
    await request('verify', session.device, undefined, {
      type: msg.type,
      sdp: msg.sdp,
      signature: msg.signature,
      local: session.nonce,
      remote: session.remote,
    })
  }
  function listen(session, id) {
    const { ws, role, resume } = session
    ws.onmessage = async (e) => {
      if (state.current !== session) return
      // 再試行でも同じ session を使うため、署名待ちの間に通信が変わることがある。
      const nonce = session.nonce
      try {
        const msg = JSON.parse(e.data)
        if (msg.type === 'request' || msg.type === 'owner') {
          msg.device = { ...msg.device, binding: msg.binding }
        }
        if (resume && (msg.type === 'request' || msg.type === 'owner')) {
          if (
            msg.device.id !== resume.device.id ||
            msg.device.key !== resume.device.key ||
            msg.binding !== resume.device.binding
          )
            return finish('直前の端末と一致しないため再接続を中止しました。')
          clearTimeout(session.wait)
        }
        if (msg.type === 'challenge' || msg.type === 'ready') {
          updates.textContent =
            typeof msg.version === 'string' && msg.version !== version
              ? '仲介先とバージョンが異なります · 更新を確認'
              : version + ' · 更新を確認'
        }
        switch (msg.type) {
          case 'challenge': {
            if (msg.lease !== true) {
              state.listening = false
              return finish('端末登録の確認に対応した仲介サーバーに更新してください。', {
                pause: true,
                level: 'エラー',
              })
            }
            if (role !== 'viewer') throw Error()
            if (window.sandwichAndroid && session.login && document.hidden) {
              session.challenge = e
              return
            }
            session.login = false
            const signed = await request('sign', undefined, role + '/' + id + '/' + msg.nonce)
            if (state.current !== session || nonce !== session.nonce) return
            session.exchanging = true
            const { commitment } = await request('invite', undefined, id, undefined, {
              local: nonce,
            })
            if (state.current === session && nonce === session.nonce)
              ws.send(
                JSON.stringify({
                  type: 'proof',
                  lease: true,
                  viewerRevocation: false,
                  commitment,
                  nonce,
                  name: $('#nickname').value.trim(),
                  key: signed.self.key,
                  signature: signed.signature,
                }),
              )
            break
          }
          case 'owner':
            if (role !== 'viewer' || msg.device.id !== id) throw Error()
            session.owner = request('known', msg.device)
            session.owner.catch(() => {
              if (state.current === session) finish('登録済みの端末鍵が一致しません。')
            })
            session.remote = msg.nonce
            session.device = msg.device
            break
          case 'ready':
            if (role !== 'host' || typeof msg.nonce !== 'string' || !msg.nonce) throw Error()
            session.nonce = msg.nonce
            session.login = false
            tray(resume ? 'resuming' : 'listening')
            $('#waiting').hidden = false
            $('#number').textContent = id
            if (resume) {
              statusText('直前の端末からの再接続を待っています。')
              session.wait = setTimeout(() => {
                if (state.current === session) finish('再接続の待機時間を過ぎました。')
              }, 15000)
            } else {
              session.waiting = true
              $('#home').hidden = false
              $('#receive').hidden = true
              $('#saveEndpoint').disabled = true
              statusText('受付中 · まだ画面は送信していません')
              state.deferredCheck?.()
            }
            break
          case 'request':
            if (role !== 'host') throw Error()
            $('#outcome').textContent = ''
            session.waiting = false
            $('#home').hidden = true
            tray('request')
            session.pending = true
            session.exchanging = true
            session.remote = msg.nonce
            session.device = msg.device
            session.email = msg.email
            session.name = msg.name
            await exchange(session, msg)
            break
          case 'viewerKey':
            session.comparing = exchange(session, msg)
            await session.comparing
            break
          case 'checked':
            await session.comparing
            if (state.current === session) await exchange(session, msg)
            break
          case 'hostKey':
            if (!session.owner) throw Error()
            await session.owner
            if (state.current === session) await exchange(session, msg)
            break
          case 'offer':
            if (!session.owner || !session.matched) throw Error()
            await session.owner
            $('#comparison').hidden = true
            $('#digits').textContent = ''
            await verify(session, msg)
            if (state.current !== session) return
            if (platform === 'linux') {
              prepareLinux(session, msg.sdp)
              break
            }
            prepare(session)
            await session.peer.setRemoteDescription(msg)
            await send(session)
            break
          case 'answer':
            if (!session.token) throw Error()
            await verify(session, msg)
            if (state.current === session) native(session, 'answer', { sdp: msg.sdp })
            break
        }
      } catch {
        if (state.current === session && nonce === session.nonce) finish('接続処理に失敗しました。')
      }
    }
  }
  return listen
}
