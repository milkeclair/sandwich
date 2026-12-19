import { version } from '../../../signaling/src/release'
import { playback } from './audio.mjs'
import { clipboard, copyText } from './clipboard'
import { logExport, record } from './Diagnostics'
import { devices } from './devices'
import { keyCode } from './keyboard.mjs'
import { monitorIndex, playMonitor, readFrames } from './monitor.mjs'
import { Metrics } from './performance'
import { cancelMove, queueMove, released } from './pointer.mjs'
import { identifier, connect as signal } from './signaling'
import { linuxViewer } from './viewer'
export function parseID(value) {
  const text = value.trim().toUpperCase()
  const match = /^([ABCDEFGHJKMNPQRT]{4})-?([ABCDEFGHJKMNPQRT]{4})-?([ABCDEFGHJKMNPQRT]{4})$/.exec(
    text,
  )
  return match ? match.slice(1).join('-') : null
}

export function closeMessage(session, message) {
  if (session.role === 'host' && session.blockReason) return session.blockReason
  if (session.role === 'viewer' && session.channel && !session.active)
    return '画面が表示される前に接続が終了しました。接続先で画面共有の権限とロック状態を確認してください。'
  return message
}

export function startApp(token, platform) {
  const $ = (s) => document.querySelector(s)
  const video = $('canvas')
  const monitor = $('#monitor')
  const fps = $('#fps')
  const zoom = $('#zoom')
  function scale() {
    const fit = zoom.value === '100'
    video.style.setProperty('--zoom', fit ? '' : zoom.value + '%')
    video.style.setProperty('--limit', fit ? '' : 'none')
    video.parentElement.scrollTo(0, 0)
  }
  zoom.onchange = () => {
    transmit('reset')
    scale()
    video.focus({ preventScroll: true })
  }
  const handler =
    window.sandwichAndroid ?? window.chrome?.webview ?? window.webkit?.messageHandlers?.external
  const bridge = handler && {
    postMessage(raw) {
      const message =
        token && raw.startsWith('sandwich:') ? `sandwich:${token}:${raw.slice(9)}` : raw
      handler.postMessage(message)
    },
  }
  function tray(mode) {
    if (token) bridge?.postMessage('sandwich:tray:' + mode)
  }
  clipboard(token ? bridge : undefined)
  const updates = $('#updates')
  updates.textContent = version + ' · 更新を確認'
  updates.onclick = () => bridge.postMessage('sandwich:releases')
  $('#minimise').hidden = !bridge
  $('#minimise').onclick = (e) => {
    if (!e.isTrusted) return
    transmit('reset')
    bridge.postMessage('sandwich:minimise')
  }
  // 同梱HTMLではランタイムの準備完了を通知しないとGoからの応答が保留される。
  bridge?.postMessage('wails:runtime:ready')
  $('#receive').hidden = !bridge
  const request = devices(bridge)
  let current
  // Android は保存先を選ぶために別画面へ移ると、操作側の接続が切れる。
  logExport(token || window.sandwichAndroid ? bridge : undefined, () =>
    Boolean(window.sandwichAndroid && current?.role === 'viewer'),
  )
  let deferredCheck
  const home = $('#home')
  async function change(action, device) {
    home.inert = true
    try {
      await request(action, device)
    } finally {
      home.inert = false
    }
  }
  let revision = 0
  async function list() {
    const requested = revision
    const { self, devices } = await request('list')
    if (current || requested !== revision) return
    $('#self').textContent = 'この端末 ' + self.id
    const peers = $('#peers')
    peers.replaceChildren()
    if (!devices.length) peers.textContent = '登録済みの端末はありません。'
    for (const device of devices) {
      const row = document.createElement('article')
      const join = document.createElement('button')
      join.textContent = device.id
      join.onclick = () => connect('viewer', device.id)
      const label = document.createElement('small')
      label.textContent = device.key
      const remove = document.createElement('button')
      remove.textContent = '登録解除'
      remove.onclick = async () => {
        if (current) return
        try {
          await change('revoke', device)
          await list()
        } catch {
          statusText('登録を解除できません。')
        }
      }
      const mode = document.createElement('select')
      mode.size = 2
      mode.setAttribute('aria-label', device.id + ' からの遠隔操作')
      mode.add(new Option('毎回確認', 'confirm'))
      mode.add(new Option('受信中は自動許可', 'auto'))
      mode.value = device.automatic ? 'auto' : 'confirm'
      mode.onchange = async (e) => {
        if (!e.isTrusted || current) return
        mode.disabled = true
        try {
          await change(mode.value, device)
          device.automatic = mode.value === 'auto'
          statusText(
            device.automatic
              ? '受信中、この端末は確認なしで画面を表示・操作できます。'
              : '次回から毎回確認します。',
          )
        } catch {
          mode.value = device.automatic ? 'auto' : 'confirm'
          statusText('承認設定を変更できません。')
        } finally {
          mode.disabled = false
        }
      }
      row.append(join, label, mode, remove)
      peers.append(row)
    }
  }
  $('#devices').onclick = async () => {
    try {
      await list()
      deferredCheck?.()
      if (!current && !opening) statusText('登録情報を読み込みました。')
    } catch {
      if (!current && !opening) statusText('端末鍵か登録情報を読み込めません。')
    }
  }
  $('#logout').onclick = (event) => {
    if (!event.isTrusted || current || opening) return
    bridge.postMessage('sandwich:logout')
  }
  window.logoutReply = (ok) => {
    if (current || opening) return
    statusText(
      ok
        ? 'このアプリの認証情報を削除しました。ブラウザのログイン状態は維持されます。'
        : '認証情報を削除できません。',
    )
  }
  let sound
  let opening
  let cancelled
  const settings = $('#settings')
  const endpoint = $('#endpoint')
  let saving = false
  settings.ontoggle = () => {
    if (settings.open && !saving) bridge?.postMessage('sandwich:endpoint')
  }
  $('#saveEndpoint').onclick = (event) => {
    if (!event.isTrusted || current || opening || pendingRetry || home.inert || !bridge) return
    saving = true
    home.inert = true
    bridge.postMessage('sandwich:endpoint:' + endpoint.value.trim())
  }
  window.endpointReply = (url, saved) => {
    if (saved === null) {
      if (!saving) endpoint.value = url
      return
    }
    if (!saving) return
    saving = false
    home.inert = false
    if (!saved)
      return statusText('保存できません。通信を終了し、HTTPSのホスト名を確認してください。')
    revision++
    cancelled = undefined
    endpoint.value = url
    $('#code').value = ''
    $('#self').textContent = ''
    $('#peers').replaceChildren()
    statusText('仲介先を保存しました。')
  }
  async function connect(role, target, resume) {
    if (current || opening || home.inert) return
    const previous = cancelled
    cancelled = undefined
    const attempt = Symbol()
    opening = attempt
    tray('connecting')
    if (role === 'viewer' && !resume) sound = playback($('#sound'))
    $('#home').hidden = true
    $('#end').hidden = false
    statusText('端末鍵を確認中です。OSの許可画面が表示された場合は確認してください。')
    try {
      const { self, devices } = await request('list')
      if (opening !== attempt) return
      if (target === self.id) return finish('この端末自身には接続できません。')
      if (resume) {
        const { known } = await request('known', resume.device)
        if (opening !== attempt) return
        if (!known) return finish('登録が解除されたため再接続を中止しました。')
      }
      // 取り消した要求は再送しない。利用者が同じ登録先を選び直したときだけ受付再開を待つ。
      const restarting = previous && previous.id === target && performance.now() < previous.until
      const saved =
        restarting && devices.find((item) => item.id === target && item.key === previous.key)
      start(role, target ?? self.id, saved ? { device: saved, attempt: 0 } : resume)
    } catch {
      if (opening === attempt) finish('OSの鍵保管と登録情報を確認してください。')
    } finally {
      if (opening === attempt) opening = undefined
    }
  }
  function statusText(text, level) {
    record(text, level)
    $('#status').textContent = text
  }
  function showPartner(session) {
    $('#remote').textContent = [session.email, session.device.id, '画面共有・遠隔操作']
      .filter(Boolean)
      .join(' · ')
    $('#partner').hidden = false
  }
  $('#revoke').onclick = revoke
  $('#forget').onclick = revoke
  async function revoke() {
    const device = current?.device
    if (!device) return
    finish('登録を解除中です。')
    try {
      await change('revoke', device)
      if (!current) statusText('登録を解除しました。')
    } catch {
      if (!current) statusText('登録を解除できません。')
    }
  }
  let pendingRetry
  function retry(session) {
    if (current !== session) return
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
    pendingRetry = setTimeout(() => {
      pendingRetry = undefined
      connect(role, role === 'viewer' ? remote.id : undefined, {
        device: remote,
        attempt: attempt + 1,
      })
    }, seconds * 1000)
  }
  function finish(text, { reconnecting = false, level } = {}) {
    clearTimeout(pendingRetry)
    pendingRetry = undefined
    tray(reconnecting ? 'connecting' : 'idle')
    if (!reconnecting) {
      sound?.close()
      sound = undefined
    }
    opening = undefined
    $('#remote').textContent = ''
    $('#partner').hidden = true
    const session = current
    current = null
    if (session) {
      cancelMove(session)
      clearInterval(session.pulse)
      delete window.sandwichPulse
      clearInterval(session.stats)
      $('#metrics').hidden = true
      $('#metrics').textContent = ''
      if (document.fullscreenElement) document.exitFullscreen().catch(() => {})
      if (session.token) native(session, 'stop')
      clearTimeout(session.timer)
      clearTimeout(session.wait)
      if (!reconnecting && session.channel?.readyState === 'open') {
        try {
          session.channel.send('{"kind":"stop"}')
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
    $('#home').hidden = false
    $('#copy').textContent = 'コピー'
    $('#number').textContent = ''
    $('#identity').textContent = ''
    $('#peers').replaceChildren()
    $('#size').textContent = ''
    statusText(text, level)
    if (session && !reconnecting) deferredCheck?.()
  }
  async function describe(session, type, sdp) {
    const { signature } = await request('seal', session.device, undefined, {
      type,
      sdp,
      local: session.nonce,
      remote: session.remote,
    })
    if (current === session) session.ws.send(JSON.stringify({ type, sdp, signature }))
  }
  async function verify(session, msg) {
    await request('verify', session.device, undefined, {
      type: msg.type,
      sdp: msg.sdp,
      signature: msg.signature,
      local: session.nonce,
      remote: session.remote,
    })
  }
  function start(role, id, resume) {
    if (current) return
    const ws = signal(bridge, '/v2/' + role + '/' + id, () => {
      session.login = true
      statusText('標準ブラウザで本人確認を完了してください。')
    })
    const session = { ws, role, resume, nonce: identifier() }
    current = session
    tray('connecting')
    $('#home').hidden = true
    $('#end').hidden = false
    statusText('接続中…')
    ws.onretry = (seconds) => {
      if (current !== session) return
      // 次の受付で待機期限を設定し直すため、以前の期限で共有中の相手を切断しない。
      clearTimeout(session.wait)
      session.nonce = identifier()
      delete session.challenge
      tray('connecting')
      $('#waiting').hidden = true
      statusText('受信を一時停止しました。' + seconds + '秒後に再試行します。')
    }
    ws.onopen = () => {
      if (!document.hidden) session.login = false
      if (current === session && role === 'viewer') statusText('承認を待っています…')
    }
    ws.onclose = (e) => {
      if (current !== session) return
      // 手動切断でも仲介側の終了通知が先に届くため、操作の終了は端末間の通信で判断する。
      if (session.active && e.reason === 'ended') {
        record('仲介用の通信が終了しました。', '情報')
        return
      }
      if (session.active && ['failed', 'unavailable'].includes(e.reason)) {
        statusText('仲介サーバーとの通信が途切れました。端末間の接続は継続中です。')
        return
      }
      if (resume && !session.device && ['unavailable', 'failed', 'busy'].includes(e.reason))
        return retry(session)
      const reasons = {
        storage: '端末の認証情報を読み書きできません。鍵保管と保存先を確認してください。',
        busy: '接続先は現在使用中です。',
        unavailable:
          role === 'host'
            ? '受信を開始できません。仲介サーバーとアプリのバージョンを確認してください。'
            : '接続先を確認できません。相手の端末IDと「受付中」の表示を確認してください。',
        limited: '接続回数の上限に達しました。しばらく待ってから再試行してください。',
        denied: '仲介先へのアクセスが拒否されました。接続先とアクセス設定を確認してください。',
        login: '本人確認を完了できませんでした。もう一度お試しください。',
        timeout: '承認の期限が切れました。',
        rejected: '接続が拒否されました。',
        ended: closeMessage(session, '相手が切断しました。'),
      }
      if (
        role === 'host' &&
        session.pending &&
        !session.token &&
        ['ended', 'timeout'].includes(e.reason)
      ) {
        // 仲介先は承認待ちの取り消しでも両端のWebSocketを閉じる。古い許可要求は引き継がない。
        if (e.reason === 'timeout') record(reasons.timeout, 'エラー')
        finish('受付を再開しています…')
        start('host', id, resume)
        return
      }
      finish(
        reasons[e.reason] || '接続できません。IDと受信状態を確認し、再読み込みしてください。',
        {
          level: e.reason === 'ended' ? undefined : 'エラー',
        },
      )
    }
    ws.onmessage = async (e) => {
      if (current !== session) return
      // 再試行でも同じ session を使うため、署名待ちの間に通信が変わることがある。
      const nonce = session.nonce
      try {
        const msg = JSON.parse(e.data)
        if (resume && (msg.type === 'request' || msg.type === 'owner')) {
          if (msg.device.id !== resume.device.id || msg.device.key !== resume.device.key)
            return finish('直前の端末と一致しないため再接続を中止しました。')
          clearTimeout(session.wait)
        }
        switch (msg.type) {
          case 'challenge': {
            updates.textContent =
              typeof msg.version === 'string' && msg.version !== version
                ? '仲介先とバージョンが異なります · 更新を確認'
                : version + ' · 更新を確認'
            if (window.sandwichAndroid && session.login && document.hidden) {
              session.challenge = e
              return
            }
            session.login = false
            const signed = await request('sign', undefined, role + '/' + id + '/' + msg.nonce)
            if (current === session && nonce === session.nonce)
              ws.send(
                JSON.stringify({
                  type: 'proof',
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
              if (current === session) finish('登録済みの端末鍵が一致しません。')
            })
            session.remote = msg.nonce
            session.device = msg.device
            break
          case 'ready':
            tray('listening')
            $('#waiting').hidden = false
            $('#number').textContent = id
            if (resume) {
              statusText('直前の端末からの再接続を待っています。')
              session.wait = setTimeout(() => {
                if (current === session) finish('再接続の待機時間を過ぎました。')
              }, 15000)
            } else {
              statusText('受付中 · まだ画面は送信していません')
              deferredCheck?.()
            }
            break
          case 'request': {
            if (role !== 'host') throw Error()
            session.pending = true
            const { known, automatic } = await request('known', msg.device)
            if (current !== session) return
            session.remote = msg.nonce
            session.device = msg.device
            session.email = msg.email
            $('#identity').textContent = [
              msg.email,
              msg.name ? '申告名 ' + msg.name : '',
              msg.device.id,
              msg.device.key,
            ]
              .filter(Boolean)
              .join(' · ')
            $('#forget').hidden = !known
            $('#share').textContent = known ? '接続を許可' : '許可して登録'
            $('#waiting').hidden = true
            if (known && automatic) {
              approve(session)
              break
            }
            tray('request')
            $('#prompt').hidden = false
            statusText('60秒以内に応答してください。')
            break
          }
          case 'offer':
            if (!session.owner) throw Error()
            await session.owner
            await verify(session, msg)
            if (current !== session) return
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
            if (current === session) native(session, 'answer', { sdp: msg.sdp })
            break
        }
      } catch {
        if (current === session && nonce === session.nonce) finish('接続処理に失敗しました。')
      }
    }
  }
  function activate(session, screen, count) {
    if (session.enabled) return
    if (!monitor.options.length) {
      for (let i = 0; i < count; i++) monitor.add(new Option(String(i + 1), String(i)))
    }
    monitor.value = String(screen)
    monitor.disabled = false
    fps.disabled = false
    if (!session.registered) {
      session.registered = true
      showPartner(session)
      request('register', session.device).catch(() => {
        if (session === current) finish('端末を登録できません。')
      })
    }
    session.active = true
    session.enabled = true
    tray('viewing')
    if (!$('#metrics').hidden) updateStats(session)
    clearTimeout(session.timer)
    video.hidden = $('#tools').hidden = false
    $('#size').textContent = video.width + ' × ' + video.height
    statusText('操作中')
    video.focus()
  }
  function watch(session, event) {
    const index = monitorIndex(event)
    if (index === null || session.players.has(index) || session.readers.has(index))
      return finish('映像トラックを確認できません。')
    const { track } = event
    let previous
    const paint = (image, width, height, meta) => {
      if (session !== current || !width || !height) return
      const header = session.header
      if (
        !header ||
        session.screen !== index ||
        header.screen !== index ||
        header.generation !== session.generation
      )
        return
      if (video.width !== width || video.height !== height) {
        video.width = width
        video.height = height
      }
      video.getContext('2d').drawImage(image, 0, 0)
      if (session.metrics) {
        const m = session.metrics
        m.frames++
        m.track = track.id
        m.encode = header.encode < 0 ? undefined : header.encode / 1000
        if (meta) {
          m.received += previous === undefined ? 1 : Math.max(1, meta.presentedFrames - previous)
          if (Number.isFinite(meta.processingDuration)) {
            m.decoded++
            m.decode += meta.processingDuration * 1000
          }
          previous = meta.presentedFrames
        }
      }
      activate(session, index, header.count)
    }
    if (typeof window.MediaStreamTrackProcessor === 'function') {
      const failed = () => {
        if (current === session) finish('映像の読み取りが終了しました。')
      }
      try {
        const stream = new window.MediaStreamTrackProcessor({ track, maxBufferSize: 1 })
        const reader = stream.readable.getReader()
        session.readers.set(index, reader)
        readFrames(reader, (frame) => paint(frame, frame.displayWidth, frame.displayHeight)).then(
          failed,
          failed,
        )
      } catch {
        failed()
      }
      return
    }
    const player = document.createElement('video')
    player.playsInline = true
    player.muted = true
    player.srcObject = new MediaStream([track])
    session.players.set(index, player)
    const draw = (_, meta) => {
      if (session !== current) return
      player.requestVideoFrameCallback(draw)
      paint(player, player.videoWidth, player.videoHeight, meta)
    }
    player.requestVideoFrameCallback(draw)
    play(session)
  }
  function play(session) {
    playMonitor(session, () => {
      if (current === session) finish('映像を再生できません。')
    })
  }
  function prepareLinux(session, sdp) {
    statusText('端末間の通信を確立しています…')
    session.timer = setTimeout(() => {
      if (current === session)
        finish('Linuxで映像を開始できません。通信とGStreamerの構成を確認してください。')
    }, 25000)
    session.peer = linuxViewer(sdp, {
      post: (raw) => bridge.postMessage(raw),
      sign: (answer) => describe(session, 'answer', answer),
      audio: (packet) => {
        if (session === current) sound?.play(packet)
      },
      open: (channel) => receive(session, channel),
      end: (message, kind) => {
        if (current !== session) return
        if (kind === 'lost') retry(session)
        else if (kind === 'end') finish(closeMessage(session, message))
        else finish(message)
      },
      draw(frame, index, generation, elapsed, received) {
        if (
          session !== current ||
          session.generation !== generation ||
          session.screen !== index ||
          session.header?.generation !== generation
        )
          return
        if (video.width !== frame.displayWidth || video.height !== frame.displayHeight) {
          video.width = frame.displayWidth
          video.height = frame.displayHeight
        }
        // WebKitGTK の仮想画面では既定の描画経路で復号後の待ちが増える。
        video.getContext('2d', { willReadFrequently: true }).drawImage(frame, 0, 0)
        if (session.metrics) {
          session.metrics.frames++
          session.metrics.received += received
          session.metrics.decoded++
          session.metrics.decode += elapsed
          session.metrics.encode =
            session.header.encode < 0 ? undefined : session.header.encode / 1000
        }
        activate(session, index, session.header.count)
      },
    })
  }
  function prepare(session) {
    statusText('端末間の通信を確立しています…')
    const peer = new RTCPeerConnection({ iceServers: [{ urls: 'stun:stun.cloudflare.com:3478' }] })
    session.peer = peer
    session.players = new Map()
    session.readers = new Map()
    peer.ontrack = (e) => {
      if (session === current) watch(session, e)
    }
    peer.ondatachannel = (e) => {
      if (e.channel.label === 'desktop' && !session.channel) receive(session, e.channel)
      else if (e.channel.label === 'audio' && !session.audio && session === current) {
        session.audio = e.channel
        e.channel.binaryType = 'arraybuffer'
        e.channel.onmessage = ({ data }) => {
          if (session === current) sound?.play(data)
        }
      } else e.channel.close()
    }
    session.timer = setTimeout(() => {
      if (current === session)
        finish('操作を開始できません。両端末のアプリと通信状態を確認してください。')
    }, 25000)
    peer.onconnectionstatechange = () => {
      if (session !== current) return
      if (peer.connectionState === 'connected') {
        if (!session.enabled) statusText('操作の準備中…')
      }
      if (session.active && ['failed', 'disconnected'].includes(peer.connectionState))
        return retry(session)
      if (['failed', 'disconnected', 'closed'].includes(peer.connectionState))
        finish(
          session.active
            ? '通信が途切れたため終了しました。'
            : closeMessage(session, '端末間の直接通信を確立できません。'),
        )
    }
  }
  async function send(session) {
    const peer = session.peer
    await peer.setLocalDescription()
    if (peer.iceGatheringState !== 'complete')
      await new Promise((resolve) => {
        const timer = setTimeout(resolve, 5000)
        peer.onicegatheringstatechange = () => {
          if (peer.iceGatheringState === 'complete') {
            clearTimeout(timer)
            resolve()
          }
        }
      })
    if (session === current) await describe(session, 'answer', peer.localDescription.sdp)
  }
  $('#host').onclick = () => {
    connect('host')
  }
  $('#join').onclick = () => {
    const id = parseID($('#code').value)
    if (!id) return statusText('端末 ID を ABCD-EFGH-JKMN の形式で入力してください。')
    connect('viewer', id)
  }
  $('#copy').onclick = async () => {
    try {
      await copyText($('#number').textContent)
      $('#copy').textContent = 'コピー済み'
    } catch {
      statusText('表示された端末IDを手動でコピーしてください。')
    }
  }
  $('#share').onclick = (e) => {
    if (!e.isTrusted || !bridge || current?.role !== 'host' || current.token || !current.device)
      return
    approve(current)
  }
  function approve(session) {
    if (session !== current || session.role !== 'host' || session.token || !session.device) return
    $('#prompt').hidden = true
    session.token = identifier()
    tray('connecting')
    native(session, 'allow')

    statusText('端末間の通信を確立しています…')
  }
  $('#reject').onclick = () => {
    current.pending = false
    current.ws.send('{"type":"reject"}')
  }
  function stopSession() {
    if (!current && !opening && !pendingRetry) return
    if (current?.role === 'viewer' && current.device && !current.peer) {
      cancelled = { ...current.device, until: performance.now() + 15000 }
    }
    finish('切断しました。')
  }
  $('#end').onclick = stopSession
  $('#leave').onclick = stopSession
  if (token) window.stopSession = stopSession
  $('#stats').onclick = () => {
    const session = current
    if (!session?.enabled) return
    const output = $('#metrics')
    output.hidden = !output.hidden
    updateStats(session)
    video.focus()
  }
  function updateStats(session) {
    clearInterval(session.stats)
    const output = $('#metrics')
    output.textContent = ''
    session.metrics = undefined
    if (session.enabled && !output.hidden) {
      const metrics = new Metrics(session.header?.codec ?? 'JPEG')
      session.metrics = metrics
      output.textContent = '計測中…'
      let reading = false
      session.stats = setInterval(async () => {
        if (reading) return
        reading = true
        const text = await metrics.read(session.peer).catch(() => '未取得')
        reading = false
        if (session === current && session.metrics === metrics) output.textContent = text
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
    if (!window.sandwichAndroid || !current) return
    if (current.login) {
      if (!document.hidden && current.challenge) {
        const challenge = current.challenge
        delete current.challenge
        current.ws.onmessage(challenge)
      }
      return
    }
    if (document.hidden && current.role === 'viewer') {
      transmit('reset')
      finish('バックグラウンドに移動したため切断しました。')
    }
  })
  window.addEventListener('pagehide', () => finish('接続を終了しました。'))
  function native(session, kind, props = {}) {
    bridge.postMessage('sandwich:' + JSON.stringify({ ...props, kind, id: session.token }))
  }
  window.sandwichReply = (reply) => {
    const session = current
    if (!session?.token || session.token !== reply.id) return
    switch (reply.kind) {
      case 'blocked':
        session.blockReason = reply.value
        break
      case 'offer':
        describe(session, 'offer', reply.value).catch(() => {
          if (current === session) finish('接続情報に署名できません。')
        })
        break
      case 'active':
        tray('sharing')
        session.active = true
        request('register', session.device).catch(() => {
          if (session === current) finish('端末を登録できません。')
        })
        showPartner(session)
        statusText(
          window.sandwichAndroid ? '遠隔操作中 · 「切断」で共有停止' : '遠隔操作中 · F12 で切断',
        )
        $('#identity').textContent = ''
        break
      case 'lost':
        retry(session)
        break
      case 'end':
        finish(reply.value)
        break
    }
  }
  fps.onchange = () => {
    transmit('rate', { fps: Number(fps.value) })
    video.focus({ preventScroll: true })
  }
  monitor.onchange = () => {
    const session = current
    if (!session?.enabled) return
    const screen = Number(monitor.value)
    video.parentElement.scrollTo(0, 0)
    transmit('reset')
    transmit('select', { screen })
    if (session !== current) return
    session.enabled = false
    updateStats(session)
    $('#size').textContent = ''
    monitor.disabled = true
    fps.disabled = true
    session.generation++
    session.screen = screen
    statusText('モニターを切り替えています…')
    session.timer = setTimeout(() => {
      if (session === current) finish('切り替えがタイムアウトしました。')
    }, 10000)
  }
  function receive(session, channel) {
    if (!session.device) return finish('接続相手を確認できません。')

    session.channel = channel
    function pulse() {
      if (current === session && channel.readyState === 'open') channel.send('{"kind":"alive"}')
    }
    if (platform === 'darwin' && token) window.sandwichPulse = pulse
    session.pulse = setInterval(pulse, 900)
    session.generation = 1
    session.screen = 0
    channel.binaryType = 'arraybuffer'
    channel.onclose = () => {
      if (current !== session) return
      if (session.active) retry(session)
      else finish(closeMessage(session, '操作経路が切断されました。'))
    }
    let header,
      data,
      offset,
      serial = 0,
      painted = 0
    channel.onmessage = async (e) => {
      if (current !== session) return
      try {
        if (typeof e.data === 'string') {
          header = JSON.parse(e.data)
          if (header.stop === true) return finish(closeMessage(session, '相手が切断しました。'))
          if (header.lost === true) return retry(session)
          if (header.video === 1) {
            if (
              !Number.isInteger(header.count) ||
              header.count < 1 ||
              header.count > 64 ||
              !Number.isFinite(header.encode)
            )
              throw Error()
            if (
              header.generation === session.generation &&
              (header.fps === 30 || header.fps === 60)
            ) {
              fps.value = String(header.fps)
              $('#rate').hidden = false
            }
            // 最小化中はタイマーが遅れるため、ホストが約1秒ごとに送る映像情報にも応答する。
            pulse()
            session.header = header
            play(session)
            return
          }
          if (
            !Number.isInteger(header.size) ||
            header.size < 1 ||
            header.size > 16777216 ||
            !Number.isInteger(header.count) ||
            header.count < 1 ||
            header.count > 64
          )
            throw Error()
          data = new Uint8Array(header.size)
          offset = 0
          return
        }
        data.set(new Uint8Array(e.data), offset)
        offset += e.data.byteLength
        if (offset !== data.length) return
        const { generation, screen, count } = header
        if (session.generation !== generation || session.screen !== screen) return
        const number = ++serial
        const started = performance.now()
        const encoding = header.encode
        const bitmap = await createImageBitmap(new Blob([data], { type: 'image/jpeg' }))
        try {
          if (current !== session || session.generation !== generation || number <= painted) return
          if (session.metrics) {
            const metrics = session.metrics
            metrics.received += number - painted
            metrics.frames++
            metrics.decoded++
            metrics.decode += performance.now() - started
            if (Number.isFinite(encoding)) metrics.encode = encoding / 1000
          }
          painted = number
          if (video.width !== bitmap.width || video.height !== bitmap.height) {
            video.width = bitmap.width
            video.height = bitmap.height
          }
          video.getContext('2d').drawImage(bitmap, 0, 0)
          activate(session, screen, count)
        } finally {
          bitmap.close()
        }
      } catch {
        if (current === session) finish('画面の受信に失敗しました。')
      }
    }
  }
  function transmit(kind, props = {}) {
    if (kind === 'reset' && current) {
      cancelMove(current)
      current.drag = undefined
    }
    if (!current?.enabled || current.role !== 'viewer' || current.channel.readyState !== 'open')
      return
    if (current.channel.bufferedAmount > 65536) return finish('操作が遅延したため切断しました。')
    current.channel.send(JSON.stringify({ kind, generation: current.generation, ...props }))
  }
  function controlling() {
    return current?.enabled && current.role === 'viewer' && document.activeElement === video
  }
  video.onblur = () => transmit('reset')
  window.addEventListener('blur', () => transmit('reset'))
  window.addEventListener('focus', () => {
    if (current?.enabled && current.role === 'viewer') video.focus()
  })
  document.addEventListener('keydown', keyboard)
  document.addEventListener('keyup', keyboard)
  function keyboard(e) {
    if (!document.hasFocus() || document.hidden) return
    if (e.target === document.body && current?.enabled && current.role === 'viewer') video.focus()
    if (!controlling()) return
    e.preventDefault()
    const code = keyCode(e)
    if (code) transmit('key', { code, down: e.type === 'keydown' })
  }
  function move(e) {
    const rect = video.getBoundingClientRect()
    const scale = Math.min(rect.width / video.width, rect.height / video.height)
    if (!Number.isFinite(scale) || !scale) return false
    const width = video.width * scale,
      height = video.height * scale
    const x = (e.clientX - rect.left - (rect.width - width) / 2) / width
    const y = (e.clientY - rect.top - (rect.height - height) / 2) / height
    if (x < 0 || x > 1 || y < 0 || y > 1) return false
    current.position = { x: Math.round(x * 65535), y: Math.round(y * 65535) }
    transmit('move', current.position)
    return true
  }
  video.onpointermove = (e) => {
    if (!controlling()) return
    const session = current
    if (session.drag && session.drag.id !== e.pointerId) return
    if (released(session.drag, e)) return endDrag(e)
    queueMove(session, e, (latest) => {
      if (current === session && controlling()) move(latest)
    })
  }
  video.onpointerdown = (e) => {
    if (
      !current?.enabled ||
      current.role !== 'viewer' ||
      current.drag ||
      ![0, 2].includes(e.button)
    )
      return
    e.preventDefault()
    video.focus()
    cancelMove(current)
    if (!move(e) || !controlling()) return
    video.setPointerCapture(e.pointerId)
    const code = e.button === 2 ? 'right' : 'left'
    current.drag = { id: e.pointerId, code }
    transmit('button', { ...current.position, code, down: true })
  }
  function endDrag(e) {
    if (!controlling() || current.drag?.id !== e.pointerId) return
    const { code } = current.drag
    current.drag = undefined
    // 短いスワイプは描画予約より先に終わるため、指を離した位置をここで確定する。
    cancelMove(current)
    move(e)
    if (!controlling()) return
    transmit('button', {
      ...current.position,
      code,
      down: false,
    })
  }
  video.onpointerup = endDrag
  video.onlostpointercapture = (e) => {
    if (current?.drag?.id === e.pointerId) transmit('reset')
  }
  video.onpointercancel = () => transmit('reset')
  video.oncontextmenu = (e) => {
    if (controlling()) e.preventDefault()
  }
  video.onwheel = (e) => {
    if (!controlling()) return
    e.preventDefault()
    transmit('wheel', { y: e.deltaY > 0 ? -120 : 120 })
  }
  if (token || window.sandwichAndroid) {
    let checking = false
    let applying = false
    let resume = false
    function available() {
      if (opening || pendingRetry || home.inert) return false
      if (!current) return true
      // Android のインストーラーは更新後に Activity の再起動を保証しない。
      if (window.sandwichAndroid) return false
      return (
        current.role === 'host' &&
        !current.resume &&
        !current.pending &&
        !current.device &&
        !current.token &&
        !$('#waiting').hidden
      )
    }
    function check() {
      if (checking) return
      if (!available()) {
        deferredCheck = check
        return
      }
      deferredCheck = undefined
      checking = true
      bridge.postMessage('sandwich:check')
    }
    window.scheduleUpdate = (restore, restarted = false, access = false) => {
      if (restore) connect('host')
      // 起動時に端末鍵を開くと、更新確認のためだけにOSの許可画面が出る。
      else if (access && !restarted) deferredCheck = check
      else if (!restarted) check()
      setInterval(check, 6 * 60 * 60 * 1000)
    }
    window.prepareUpdate = () => {
      if (!checking || applying) return
      // 取得中に承認待ちへ進んだ場合にも、接続要求を優先する。
      if (!available()) return bridge.postMessage('sandwich:later')
      applying = true
      resume = !!current
      if (resume) finish('更新しています…')
      home.inert = true
      bridge.postMessage(resume ? 'sandwich:resume' : 'sandwich:apply')
    }
    window.finishUpdate = () => {
      checking = false
      if (!applying) return
      applying = false
      home.inert = false
      statusText('更新を見送りました。')
      if (resume) connect('host')
    }
    bridge?.postMessage('sandwich:ready')
  }
}
