function mount(endpoint, html) {
  if (window.top !== window || location.href !== endpoint) return
  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', () => mount(endpoint, html), {once:true})
    return
  }
  if (document.body.textContent.trim() !== 'sandwich') return
  const page = new DOMParser().parseFromString(html, 'text/html')
  document.documentElement.replaceWith(page.documentElement)
  startApp()
}

function startApp() {
  const $ = s => document.querySelector(s)
  const video = $('video')
  const bridge = window.chrome?.webview
  // 外部URLではWailsのフロントエンドランタイムが読み込まれず、通知しないとGoからの応答が保留される。
  bridge?.postMessage('wails:runtime:ready')
  $('#receive').hidden = !bridge
  let current
  function statusText(text) { $('#status').textContent = text }
  function finish(text) {
    const session = current
    current = null
    if (session) {
      revoke(session)
      clearTimeout(session.timer)
      session.stream?.getTracks().forEach(track => track.stop())
      session.peer?.close()
      session.ws.close()
    }
    video.srcObject = null
    video.hidden = $('#end').hidden = $('#waiting').hidden = $('#prompt').hidden = $('#tools').hidden = true
    $('#home').hidden = false
    $('#copy').textContent = 'コピー'
    $('#number').textContent = ''
    $('#size').textContent = ''
    statusText(text)
  }
  function start(role, id) {
    if (current) return
    const ws = new WebSocket(location.origin.replace(/^http/,'ws') + '/' + role + '/' + id)
    const session = {ws, role}
    current = session
    $('#home').hidden = true
    $('#end').hidden = false
    statusText('接続中…')
    ws.onopen = () => {
      if (current === session && role === 'viewer') statusText('承認を待っています…')
    }
    ws.onclose = e => {
      if (current !== session) return
      const reasons = {timeout:'承認の期限が切れました。', rejected:'接続が拒否されました。',ended:'相手が切断しました。'}
      finish(reasons[e.reason] || '接続できません。IDと受信状態を確認し、再読み込みしてください。')
    }
    ws.onmessage = async e => {
      if (current !== session) return
      try {
        const msg = JSON.parse(e.data)
        switch (msg.type) {
          case 'ready':
            $('#waiting').hidden = false
            $('#number').textContent = id.match(/.../g).join(' ')
            statusText('受付中 · まだ画面は送信していません')
            break
          case 'request':
            $('#waiting').hidden = true
            $('#prompt').hidden = false
            statusText('60秒以内に応答してください。')
            break
          case 'offer':
            prepare(session)
            await session.peer.setRemoteDescription(msg)
            await send(session)
            break
          case 'answer':
            await session.peer.setRemoteDescription(msg)
            break
        }
      } catch { if (current === session) finish('接続処理に失敗しました。') }
    }
  }
  function prepare(session) {
    statusText('端末間の通信を確立しています…')
    const peer = new RTCPeerConnection({iceServers:[{urls:'stun:stun.cloudflare.com:3478'}]})
    session.peer = peer
    if(session.role==='viewer') {
      peer.ondatachannel=e=>{
        if(e.channel.label==='input' && !session.channel) setupControl(session,e.channel)
        else e.channel.close()
      }
    }
    session.timer = setTimeout(() => {
      if (current === session) finish('操作を開始できません。両端末のアプリと通信状態を確認してください。')
    }, 25000)
    peer.ontrack = e => {
      if (session === current && session.role === 'viewer') video.srcObject = new MediaStream([e.track])
    }
    peer.onconnectionstatechange = () => {
      if (session !== current) return
      if (peer.connectionState === 'connected') {
        if (!session.enabled) statusText('操作の準備中…')
      }
      if (['failed','disconnected','closed'].includes(peer.connectionState)) finish('通信が途切れたため終了しました。')
    }
  }
  async function send(session) {
    const peer = session.peer
    await peer.setLocalDescription()
    if (peer.iceGatheringState !== 'complete') await new Promise(resolve => {
      const timer = setTimeout(resolve,5000)
      peer.onicegatheringstatechange = () => {
        if (peer.iceGatheringState === 'complete') {clearTimeout(timer); resolve()}
      }
    })
    if (session === current) session.ws.send(JSON.stringify(peer.localDescription))
  }
  $('#host').onclick = () => {
    if (!navigator.mediaDevices?.getDisplayMedia) return statusText('このブラウザでの画面共有は利用できません。')
    const random = crypto.getRandomValues(new Uint32Array(1))[0]
    start('host',String(100000000 + random % 900000000))
  }
  $('#join').onclick = () => {
    const id = $('#code').value.replace(/\s/g,'')
    if (!/^\d{9}$/.test(id)) return statusText('9桁の端末 ID を入力してください。')
    start('viewer', id)
  }
  $('#copy').onclick = async () => {
    try {await navigator.clipboard.writeText($('#number').textContent); $('#copy').textContent = 'コピー済み'}
    catch {statusText('表示された番号を手動でコピーしてください。')}
  }
  $('#share').onclick = async () => {
    const session = current
    $('#prompt').hidden = true
    try {
      const stream = await navigator.mediaDevices.getDisplayMedia({video:true,audio:false})
      if (session !== current) {stream.getTracks().forEach(t => t.stop());return}
      session.stream = stream
      const track = stream.getVideoTracks()[0]
      track.onended = () => {if (current === session) finish('画面共有を停止しました。')}
      video.srcObject = stream
      prepare(session)
      session.peer.addTrack(track,stream)
      if (!bridge) return finish('Windowsアプリが必要です。')
      if (track.getSettings().displaySurface !== 'monitor') {
        return finish('画面全体を選択してください。')
      }
      const channel=session.peer.createDataChannel('input')
      setupControl(session,channel)
      channel.onopen=()=>{if(current===session) allowInput(session)}
      await send(session)
    } catch { if (session === current) finish('共有を開始できませんでした。画面の選択とOSの権限を確認してください。') }
  }
  $('#reject').onclick = () => current.ws.send('{"type":"reject"}')
  $('#end').onclick = () => finish('切断しました。')
  $('#full').onclick = () => video.requestFullscreen().then(()=>video.focus()).catch(() => statusText('全画面表示に対応していません。'))
  video.onresize = () => {if(video.srcObject) $('#size').textContent = video.videoWidth + ' × ' + video.videoHeight}
  window.addEventListener('pagehide', () => finish('接続を終了しました。'))
  function native(session, kind, props={}) {
    bridge.postMessage('sandwich:' + JSON.stringify({...props,kind,id:session.token,seq:++session.seq}))
  }
  function revoke(session) {
    clearInterval(session.pulse)
    if (session.token) native(session,'stop')
    session.token = null
    session.enabled = false
  }
  function connected(session) {
    clearTimeout(session.timer)
    session.enabled = true
    video.hidden = $('#tools').hidden = false
    if (session.role === 'viewer') video.focus()
  }
  function allowInput(session) {
    session.token = crypto.randomUUID()
    session.seq = -1
    native(session,'allow')
  }
  window.sandwichReply = reply => {
    const session = current
    if (!session?.token || session.token !== reply.id) return
    if (!reply.enabled || session.channel.readyState !== 'open') {
      return finish('操作を終了しました。単一画面の通常デスクトップで接続してください。')
    }
    connected(session)
    statusText('遠隔操作中 · F12 で切断')
    session.channel.send('enabled')
    session.pulse = setInterval(() => {
      if (session !== current || !session.enabled) return
      if (session.channel.readyState !== 'open' ||
          session.peer.connectionState !== 'connected' ||
          session.stream.getVideoTracks()[0].readyState !== 'live') {
        finish('操作を終了しました。')
        return
      }
      native(session,'alive')
    }, 900)
  }
  function setupControl(session, channel) {
    session.channel = channel
    channel.onclose = () => {
      if (current===session) finish('操作経路が切断されました。')
    }
    channel.onmessage = event => {
      if (current!==session || typeof event.data!=='string') return
      if (session.role==='viewer') {
        if (event.data !== 'enabled') return finish('操作を終了しました。')
        connected(session)
        statusText('操作中')
        return
      }
      if (!session.enabled || event.data.length>300) return
      try {
        const {kind,code,x,y,down} = JSON.parse(event.data)
        if (['move','button','wheel','key','reset'].includes(kind)) {
          native(session,kind,{code,x,y,down})
        }
      } catch { finish('入力形式が不正です。') }
    }
  }
  function transmit(kind,props={}) {
    if (!current?.enabled || current.role!=='viewer' || current.channel.readyState!=='open') return
    if (current.channel.bufferedAmount > 65536) return finish('操作が遅延したため切断しました。')
    current.channel.send(JSON.stringify({kind,...props}))
  }
  function controlling() {
    return current?.enabled && current.role==='viewer' && document.activeElement===video
  }
  video.onblur=()=>transmit('reset')
  window.addEventListener('blur',()=>transmit('reset'))
  window.addEventListener('focus',()=>{
    if (current?.enabled && current.role==='viewer') video.focus()
  })
  video.onkeydown=video.onkeyup=e=>{
    if(!controlling()) return
    e.preventDefault()
    if(e.metaKey || e.altKey) return
    transmit('key',{code:e.code,down:e.type==='keydown'})
  }
  function move(e) {
    const rect=video.getBoundingClientRect()
    const scale=Math.min(rect.width/video.videoWidth,rect.height/video.videoHeight)
    if (!Number.isFinite(scale)||!scale) return false
    const width=video.videoWidth*scale, height=video.videoHeight*scale
    const x=(e.clientX-rect.left-(rect.width-width)/2)/width
    const y=(e.clientY-rect.top-(rect.height-height)/2)/height
    if (x<0 || x>1 || y<0 || y>1) return false
    transmit('move',{x:Math.round(x*65535),y:Math.round(y*65535)})
    return true
  }
  video.onpointermove=e=>{
    if(!controlling() || current.frame) return
    const session=current
    session.frame=requestAnimationFrame(()=>{
      session.frame=0
      if (current===session && controlling()) move(e)
    })
  }
  video.onpointerdown=e=>{
    if (!current?.enabled || current.role!=='viewer' || ![0,2].includes(e.button)) return
    e.preventDefault()
    video.focus()
    cancelAnimationFrame(current.frame)
    current.frame=0
    if (!move(e)) return
    video.setPointerCapture(e.pointerId)
    transmit('button',{code:e.button===2?'right':'left',down:true})
  }
  video.onpointerup=e=>{
    if (controlling() && [0,2].includes(e.button)) transmit('button',{code:e.button===2?'right':'left',down:false})
  }
  video.onpointercancel=()=>transmit('reset')
  video.oncontextmenu=e=>{if(controlling()) e.preventDefault()}
  video.onwheel=e=>{
    if (!controlling()) return
    e.preventDefault()
    transmit('wheel',{y:e.deltaY>0?-120:120})
  }
}
