// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { App } from './App'
import { startApp } from './session.js'

const device = {
  id: '123456789',
  key: 'AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA',
}
const self = {
  id: '987654321',
  key: 'BAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA',
}

async function incoming(known: boolean) {
  const operations: string[] = []
  function postMessage(raw: string) {
    if (raw.startsWith('sandwich:devices:')) {
      const { action, seq, device: target } = JSON.parse(raw.slice('sandwich:devices:'.length))
      if (action === 'revoke') operations.push('revoke ' + target.id + ' ' + target.key)
      window.deviceReply?.({
        seq,
        failed: false,
        self,
        devices: [],
        automatic: false,
        known,
        signature: '',
      })
    } else if (raw.startsWith('sandwich:signal:')) {
      const { ID, Action, Data } = JSON.parse(raw.slice('sandwich:signal:'.length))
      if (Action === 'connect') {
        queueMicrotask(() => {
          window.signalReply?.({ ID, Kind: 'open', Data: '' })
          window.signalReply?.({
            ID,
            Kind: 'message',
            Data: JSON.stringify({ type: 'ready' }),
          })
          window.signalReply?.({
            ID,
            Kind: 'message',
            Data: JSON.stringify({
              type: 'request',
              device,
              email: 'test@example.com',
              name: '試験端末',
              nonce: crypto.randomUUID(),
            }),
          })
        })
      }
      if (Action === 'close') operations.push('close')
      if (Action === 'send') operations.push(JSON.parse(Data).type)
    }
  }
  vi.stubGlobal('chrome', { webview: { postMessage } })
  const { container } = render(<App />)
  const viewport = container.querySelector('canvas')?.parentElement
  if (!viewport) throw Error('操作画面がありません')
  viewport.scrollTo = vi.fn()
  startApp('', 'windows')
  fireEvent.click(screen.getByRole('button', { name: '受信を開始' }))
  await screen.findByText('60秒以内に応答してください。')
  return operations
}

afterEach(() => {
  cleanup()
  delete window.signalReply
  delete window.deviceReply
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})
describe('接続要求の保留中', () => {
  it('登録済み端末の要求を閉じてからその鍵の登録を解除する', async () => {
    const operations = await incoming(true)
    fireEvent.click(screen.getByRole('button', { name: '要求を終了して登録解除' }))
    await screen.findByText('登録を解除しました。')
    expect(operations).toEqual(['close', 'revoke ' + device.id + ' ' + device.key])
  })
  it('未登録の相手には登録解除を表示しない', async () => {
    await incoming(false)
    expect(screen.queryByRole('button', { name: /登録解除/ })).toBeNull()
  })
  it('通常の拒否は端末登録を維持する', async () => {
    const operations = await incoming(true)
    fireEvent.click(screen.getByRole('button', { name: '拒否' }))
    expect(operations).toEqual(['reject'])
  })
})
