import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, vi } from 'vitest'
import { App } from './App'
import { startApp } from './session.js'

export const device = {
  id: 'ABCD-EFGH-JKMN',
  key: 'AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA',
}
const self = {
  id: 'PQRT-ABCD-EFGH',
  key: 'BAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA',
}
afterEach(() => {
  cleanup()
  vi.useRealTimers()
  delete window.sandwichReply
  delete window.stopSession
  delete window.signalReply
  delete window.deviceReply
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})
export async function listening(platform = 'windows', token = '', automatic = false) {
  let session = ''
  const modes: string[] = []
  const sent: string[] = []
  const pending: number[] = []
  const connections: string[] = []
  let ID = ''
  function reply(seq: number, failed: boolean, signature: string, ready = false, retry = false) {
    window.deviceReply?.({
      retry: retry ? { attempt: 1, seconds: 1, limit: 3 } : undefined,
      ready,
      seq,
      failed,
      self,
      devices: [],
      known: automatic,
      compare: !automatic,
      code: '123 456 789',
      automatic,
      signature,
    })
  }
  function postMessage(raw: string) {
    if (token) raw = raw.replace(`sandwich:${token}:`, 'sandwich:')
    if (raw.startsWith('sandwich:{')) {
      const { kind, id } = JSON.parse(raw.slice('sandwich:'.length))
      if (kind === 'allow') session = id
    }
    if (raw.startsWith('sandwich:tray:')) modes.push(raw.slice('sandwich:tray:'.length))
    if (raw.startsWith('sandwich:devices:')) {
      const { action, seq } = JSON.parse(raw.slice('sandwich:devices:'.length))
      if (action === 'sign') pending.push(seq)
      else reply(seq, false, '', automatic && action === 'checked', action === 'retry')
    }
    if (raw.startsWith('sandwich:signal:')) {
      const command = JSON.parse(raw.slice('sandwich:signal:'.length))
      if (command.Action === 'connect') {
        ID = command.ID
        connections.push(ID)
      }
      if (command.Action === 'send') {
        const message = JSON.parse(command.Data)
        if (message.type === 'hostKey') {
          queueMicrotask(() => {
            event('message', '{"type":"viewerKey"}')
            if (automatic) event('message', '{"type":"checked"}')
          })
        } else sent.push(message.signature)
      }
      if (command.Action === 'online') sent.push('online')
      if (command.Action === 'close') sent.push('close')
    }
  }
  if (platform === 'android') vi.stubGlobal('sandwichAndroid', { postMessage })
  else vi.stubGlobal('chrome', { webview: { postMessage } })
  const { container } = render(<App />)
  const viewport = container.querySelector('canvas')?.parentElement
  if (!viewport) throw Error('操作画面がありません')
  viewport.scrollTo = vi.fn()
  startApp(token, platform)
  window.startListening?.()
  await screen.findByText('接続中…')
  const event = (Kind: string, Data = '') => window.signalReply?.({ ID, Kind, Data })
  function challenge() {
    event('open')
    event('message', JSON.stringify({ type: 'challenge', lease: true, nonce: crypto.randomUUID() }))
  }
  challenge()
  reply(pending[0], false, 'first')
  await Promise.resolve()
  event('message', '{"type":"ready"}')
  function native(kind: string) {
    window.sandwichReply?.({ id: session, kind })
  }
  return { connections, sent, pending, reply, event, challenge, modes, native }
}

declare global {
  interface Window {
    sandwichReply?: (reply: { id: string; kind: string }) => void
    stopSession?: () => void
  }
}
