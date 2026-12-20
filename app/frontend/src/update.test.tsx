// @vitest-environment jsdom
import { cleanup, fireEvent, screen } from '@testing-library/react'
import { afterEach, expect, it, vi } from 'vitest'
import { setup } from './startup'

declare global {
  interface Window {
    startListening?: () => void
    scheduleUpdate?: (restore: boolean, restarted?: boolean, access?: boolean) => void
    prepareUpdate?: () => void
    finishUpdate?: () => void
  }
}

afterEach(() => {
  cleanup()
  vi.useRealTimers()
  delete window.startListening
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

it('オフラインで起動したら回線の復帰まで受信を待つ', async () => {
  const { events } = setup()
  vi.spyOn(navigator, 'onLine', 'get').mockReturnValue(false)
  window.startListening?.()
  await Promise.resolve()
  expect(events).not.toContain('connect')
  window.dispatchEvent(new Event('online'))
  await screen.findByText(/受付中 · まだ画面/)
})

it('更新後の待機中に復帰を繰り返しても受信は一度だけ開始する', async () => {
  const { events } = setup()
  vi.spyOn(navigator, 'onLine', 'get').mockReturnValue(false)
  window.scheduleUpdate?.(true)
  expect(screen.getByText('ネットワークの接続を待っています。')).toBeTruthy()
  window.dispatchEvent(new Event('online'))
  await screen.findByText(/受付中 · まだ画面/)
  window.dispatchEvent(new Event('online'))
  expect(events.filter((event) => event === 'connect')).toHaveLength(1)
})

it('待機中に受信を停止したら回線の復帰後も停止を維持する', async () => {
  const { events } = setup('android')
  vi.spyOn(navigator, 'onLine', 'get').mockReturnValue(false)
  vi.useFakeTimers()
  window.startListening?.()
  fireEvent.click(screen.getByRole('button', { name: '受信を停止' }))
  window.dispatchEvent(new Event('online'))
  await vi.advanceTimersByTimeAsync(30000)
  expect(events).not.toContain('connect')
})

it('復帰通知がなくても30秒待ったら受信を試みる', async () => {
  const { events } = setup()
  vi.spyOn(navigator, 'onLine', 'get').mockReturnValue(false)
  vi.useFakeTimers()
  window.startListening?.()
  await vi.advanceTimersByTimeAsync(29999)
  expect(events).not.toContain('connect')
  await vi.advanceTimersByTimeAsync(1)
  expect(events).toContain('connect')
})
