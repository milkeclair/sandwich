// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, expect, it, vi } from 'vitest'
import { App } from './App'
import { startApp } from './session.js'

declare global {
  interface Window {
    startListening?: () => void
    scheduleUpdate?: (restore: boolean, restarted?: boolean, access?: boolean) => void
    prepareUpdate?: () => void
    finishUpdate?: () => void
  }
}

function setup(platform = 'windows') {
  const events: string[] = []
  let socket = ''
  const self = { id: 'PQRT-ABCD-EFGH', key: 'BAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA' }
  function postMessage(raw: string) {
    const message = raw.replace(platform === 'android' ? 'sandwich:' : 'sandwich:test:', '')
    if (message.startsWith('devices:')) {
      const { seq } = JSON.parse(message.slice('devices:'.length))
      window.deviceReply?.({
        seq,
        failed: false,
        self,
        devices: [],
        known: false,
        automatic: false,
        signature: '',
      })
    } else if (message.startsWith('signal:')) {
      const { ID, Action } = JSON.parse(message.slice('signal:'.length))
      events.push(Action)
      if (Action === 'connect') {
        socket = ID
        queueMicrotask(() =>
          window.signalReply?.({ ID, Kind: 'message', Data: '{"type":"ready"}' }),
        )
      }
    } else events.push(message)
  }
  if (platform === 'android') vi.stubGlobal('sandwichAndroid', { postMessage })
  else vi.stubGlobal('chrome', { webview: { postMessage } })
  vi.spyOn(window, 'setInterval').mockReturnValue(1)
  const { container } = render(<App />)
  const viewport = container.querySelector('canvas')?.parentElement
  if (!viewport) throw Error('操作画面がありません')
  viewport.scrollTo = vi.fn()
  startApp(platform === 'android' ? '' : 'test', platform)
  return {
    events,
    request() {
      const device = { id: 'ABCD-EFGH-JKMN', key: 'AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA' }
      window.signalReply?.({
        ID: socket,
        Kind: 'message',
        Data: JSON.stringify({ type: 'request', device, nonce: crypto.randomUUID() }),
      })
    },
  }
}

afterEach(() => {
  cleanup()
  delete window.signalReply
  delete window.deviceReply
  delete window.scheduleUpdate
  delete window.prepareUpdate
  delete window.finishUpdate
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

it('アプリの準備完了をWailsの初期化通知の後に送る', () => {
  const { events } = setup()
  expect(events.filter((e) => e === 'wails:runtime:ready' || e === 'ready')).toEqual([
    'wails:runtime:ready',
    'ready',
  ])
})

it('待受停止中は更新後も受信しない', () => {
  const { events } = setup()
  window.scheduleUpdate?.(false)
  window.prepareUpdate?.()
  expect(events.at(-1)).toBe('apply')
})

it('取得中に受けた承認待ちの要求を更新より優先する', async () => {
  const { events, request } = setup()
  window.scheduleUpdate?.(false)
  fireEvent.click(screen.getByRole('button', { name: '受信を開始' }))
  await screen.findByText('受付中 · まだ画面は送信していません')
  request()
  window.prepareUpdate?.()
  expect(events.at(-1)).toBe('later')
})

it('待受中に更新するときは受付を閉じて新版に引き渡す', async () => {
  const { events } = setup()
  window.scheduleUpdate?.(false)
  fireEvent.click(screen.getByRole('button', { name: '受信を開始' }))
  await screen.findByText('受付中 · まだ画面は送信していません')
  window.prepareUpdate?.()
  expect(events.slice(-2)).toEqual(['close', 'resume'])
})

it('更新に失敗したら旧版で待受を再開する', async () => {
  const { events } = setup()
  window.scheduleUpdate?.(false)
  fireEvent.click(screen.getByRole('button', { name: '受信を開始' }))
  await screen.findByText('受付中 · まだ画面は送信していません')
  window.prepareUpdate?.()
  window.finishUpdate?.()
  await screen.findByText('受付中 · まだ画面は送信していません')
  expect(events.filter((event) => event === 'connect')).toHaveLength(2)
})

it('新版が待受を引き継ぐときは直後に再更新しない', async () => {
  const { events } = setup()
  window.scheduleUpdate?.(true)
  await screen.findByText('受付中 · まだ画面は送信していません')
  expect(events).not.toContain('check')
})

it('Androidは待受中のインストールを見送る', async () => {
  const { events } = setup('android')
  window.scheduleUpdate?.(false)
  fireEvent.click(screen.getByRole('button', { name: '受信を開始' }))
  await screen.findByText('受付中 · まだ画面は送信していません')
  window.prepareUpdate?.()
  expect(events.at(-1)).toBe('later')
})

it('認証付きの更新確認だけで起動時に鍵を開かない', () => {
  const { events } = setup()
  window.scheduleUpdate?.(false, false, true)
  expect(events).not.toContain('check')
})

it('登録済み端末の読み込み後に初回の更新を確認する', async () => {
  const { events } = setup()
  window.scheduleUpdate?.(false, false, true)
  fireEvent.click(screen.getByRole('button', { name: '登録済み端末' }))
  await screen.findByText('登録情報を読み込みました。')
  expect(events.at(-1)).toBe('check')
})

it('受信開始によって鍵を読み込んだら受付中に更新を確認する', async () => {
  const { events } = setup()
  window.scheduleUpdate?.(false, false, true)
  fireEvent.click(screen.getByRole('button', { name: '受信を開始' }))
  await screen.findByText('受付中 · まだ画面は送信していません')
  expect(events.at(-1)).toBe('check')
})

it('Androidの認証付き更新は待受停止まで待つ', async () => {
  const { events } = setup('android')
  window.scheduleUpdate?.(false, false, true)
  fireEvent.click(screen.getByRole('button', { name: '受信を開始' }))
  await screen.findByText('受付中 · まだ画面は送信していません')
  fireEvent.click(screen.getByRole('button', { name: '受信を停止' }))
  expect(events.at(-1)).toBe('check')
})

it('Androidの待受中に延期した定期確認は停止時に一度だけ実行する', async () => {
  const { events } = setup('android')
  window.scheduleUpdate?.(false, true)
  const timer = vi.mocked(window.setInterval).mock.calls.find(([, ms]) => ms === 21600000)?.[0]
  if (typeof timer !== 'function') throw Error('更新タイマーがありません')
  fireEvent.click(screen.getByRole('button', { name: '受信を開始' }))
  await screen.findByText('受付中 · まだ画面は送信していません')
  timer()
  timer()
  expect(events).not.toContain('check')
  fireEvent.click(screen.getByRole('button', { name: '受信を停止' }))
  expect(events.filter((event) => event === 'check')).toHaveLength(1)
})

it('起動通知で受信を開始し、待機中も接続先を入力できる', async () => {
  setup()
  window.startListening?.()
  await screen.findByText(/受付中 · まだ画面/)
  expect(screen.getByRole('button', { name: '接続を要求' })).toBeTruthy()
})

it('要求を切断すると、次の接続を受け付ける', async () => {
  const { events, request } = setup()
  window.startListening?.()
  await screen.findByText(/受付中 · まだ画面/)
  request()
  fireEvent.click(screen.getByRole('button', { name: '切断' }))
  await screen.findByText(/受付中 · まだ画面/)
  expect(events.filter((e) => e === 'connect')).toHaveLength(2)
})
