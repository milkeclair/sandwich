// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { App } from './App'
import { bindDevices } from './session/devices.js'
import { bindHost } from './session/host.js'
import { startApp } from './session.js'

const device = {
  id: 'ABCD-EFGH-JKMN',
  key: 'AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA',
}
const self = {
  id: 'PQRT-ABCD-EFGH',
  key: 'BAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA',
}

async function incoming(known: boolean, hold?: (seq: number) => void) {
  const operations: string[] = []
  function postMessage(raw: string) {
    if (raw.startsWith('sandwich:devices:')) {
      const { action, seq, device: target } = JSON.parse(raw.slice('sandwich:devices:'.length))
      if (action === 'revoke') operations.push('revoke ' + target.id + ' ' + target.key)
      if (action === 'revoke' && hold) return hold(seq)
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
            Data: JSON.stringify({ type: 'ready', nonce: crypto.randomUUID() }),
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
          window.signalReply?.({
            ID,
            Kind: 'message',
            Data: JSON.stringify({
              type: 'viewerKey',
              known,
              automatic: false,
              compare: !known,
              code: '123 456 789',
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
  window.startListening?.()
  await screen.findByText('60秒以内に応答してください。')
  return operations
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
describe('接続要求の保留中', () => {
  it('登録済み端末の要求を閉じてからその鍵の登録を解除する', async () => {
    const operations = await incoming(true)
    fireEvent.click(screen.getByRole('button', { name: '要求を終了して登録解除' }))
    await screen.findByText('登録を解除しました。')
    expect(operations).toEqual(['close', 'revoke ' + device.id + ' ' + device.key])
  })
  it('解除の結果が届くまで新たな受信を開始しない', async () => {
    let seq = 0
    await incoming(true, (id) => {
      seq = id
    })
    fireEvent.click(screen.getByRole('button', { name: '要求を終了して登録解除' }))
    const receive = screen.getByRole('button', { name: '受信を開始' })
    window.startListening?.()
    const hidden = receive.closest<HTMLElement>('#home')?.hidden
    await waitFor(() => expect(seq).toBeGreaterThan(0))
    window.deviceReply?.({
      seq,
      failed: true,
      self,
      devices: [],
      known: true,
      automatic: false,
      signature: '',
    })
    expect(hidden).toBe(false)
    await screen.findByText('登録を解除できません。')
    window.startListening?.()
    await screen.findByText('60秒以内に応答してください。')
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

it('初回は相手と見比べる9桁を3桁ずつ表示する', async () => {
  await incoming(false)
  expect(screen.getByText('123 456 789').closest('article')?.hidden).toBe(false)
})
it('登録済み同士の手動承認で照合を繰り返さない', async () => {
  await incoming(true)
  expect(screen.getByRole('button', { name: '接続を許可' })).toBeTruthy()
})

it('登録済み端末ごとに現在の許可設定を表示する', async () => {
  render(<App />)
  const request = async () => ({
    self,
    devices: [{ ...device, binding: 'a'.repeat(64), automatic: true }],
  })
  bindDevices({}, { request, home: document.body, bridge: null, connect: vi.fn(), finish: vi.fn() })
  fireEvent.click(screen.getByRole('button', { name: '登録済み端末' }))
  const mode = await screen.findByRole('listbox', { name: `${device.id} からの遠隔操作` })
  expect(mode).toHaveProperty('value', 'auto')
})

it('自分の端末では他の端末だけに失効操作を表示する', async () => {
  render(<App />)
  const home = document.querySelector('#home')
  const request = vi.fn().mockResolvedValue({
    self,
    owned: [
      { ...device, name: 'PC', seen: 0 },
      { ...self, name: 'Mac', seen: 0 },
    ],
  })
  bindDevices({}, { home, request, bridge: null, connect: vi.fn(), finish: vi.fn() })
  fireEvent.click(screen.getByText('自分の端末'))
  fireEvent.click(await screen.findByText('失効'))
  expect(screen.getByText(device.id + ' を失効')).toBeTruthy()
  fireEvent.click(screen.getByText('取り消す'))
  expect(request).toHaveBeenCalledTimes(1)
})

it('Androidの画面共有許可には承認を受けた接続と同じIDを使う', () => {
  vi.stubGlobal('sandwichAndroid', {})
  render(<App />)
  const nonce = crypto.randomUUID()
  const session = { role: 'host', device, nonce, consent: true, matched: true }
  const bridge = { postMessage: vi.fn() }
  const request = vi.fn().mockResolvedValue({})
  const { approve } = bindHost(
    { current: session },
    { bridge, request, tray: vi.fn(), finish: vi.fn(), retry: vi.fn() },
  )
  approve(session)
  expect(request).not.toHaveBeenCalled()
  expect(bridge.postMessage).toHaveBeenCalledWith(
    'sandwich:' + JSON.stringify({ kind: 'allow', id: nonce }),
  )
})

it('旧版の登録は再照合するまで自動許可を選べない', async () => {
  render(<App />)
  const request = async () => ({ self, devices: [{ ...device, automatic: false }] })
  bindDevices({}, { request, home: document.body, bridge: null, connect: vi.fn(), finish: vi.fn() })
  fireEvent.click(screen.getByRole('button', { name: '登録済み端末' }))
  const mode = await screen.findByRole('listbox', { name: `${device.id} からの遠隔操作` })
  expect(mode).toHaveProperty('disabled', true)
})
