import { $, statusText } from './status'

export function bindUpdates(state, { token, home, bridge, finish, connect }) {
  if (token || window.sandwichAndroid) {
    let checking = false
    let applying = false
    let resume = false
    function available() {
      if (state.opening || state.pendingRetry || home.inert) return false
      if (!state.current) return true
      // Android のインストーラーは更新後に Activity の再起動を保証しない。
      if (window.sandwichAndroid) return false
      return (
        state.current.role === 'host' &&
        !state.current.resume &&
        !state.current.pending &&
        !state.current.device &&
        !state.current.token &&
        !$('#waiting').hidden
      )
    }
    function check() {
      if (checking) return
      if (!available()) {
        state.deferredCheck = check
        return
      }
      state.deferredCheck = undefined
      checking = true
      bridge.postMessage('sandwich:check')
    }
    window.scheduleUpdate = (restore, restarted = false, access = false) => {
      if (restore) window.startListening()
      // 起動時に端末鍵を開くと、更新確認のためだけにOSの許可画面が出る。
      else if (access && !restarted) state.deferredCheck = check
      else if (!restarted) check()
      setInterval(check, 6 * 60 * 60 * 1000)
    }
    window.prepareUpdate = () => {
      if (!checking || applying) return
      // 取得中に承認待ちへ進んだ場合にも、接続要求を優先する。
      if (!available()) return bridge.postMessage('sandwich:later')
      applying = true
      resume = !!state.current
      if (resume) finish('更新しています…', { pause: true })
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
