// @vitest-environment jsdom
import { fireEvent, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { device, listening } from './listener'
import { setup } from './startup'

describe('デスクトップのトレイ', () => {
  it('受信の開始をトレイに伝える', async () => {
    const { modes } = await listening('windows', 'test')
    expect(modes.at(-1)).toBe('listening')
  })

  it('非表示になっても受付を続ける', async () => {
    const { sent } = await listening('darwin', 'test')
    vi.spyOn(document, 'hidden', 'get').mockReturnValue(true)
    document.dispatchEvent(new Event('visibilitychange'))
    expect(sent).toEqual(['first'])
  })

  it('トレイから受付を止めると通信を閉じる', async () => {
    const { sent } = await listening('windows', 'test')
    window.stopSession?.()
    expect(sent).toEqual(['first', 'close'])
  })
})

async function reconnect() {
  const host = await listening()
  host.event('retry', '1')
  host.challenge()
  host.event('retry', '2')
  host.challenge()
  return host
}

describe('受付の再接続', () => {
  it('前回の署名が遅れて届いても最新の署名だけを送る', async () => {
    const { sent, pending, reply } = await reconnect()
    reply(pending[1], false, 'stale')
    reply(pending[2], false, 'latest')
    await Promise.resolve()
    expect(sent).toEqual(['first', 'latest'])
  })

  it('前回の署名に失敗しても新しい接続を切断しない', async () => {
    const { sent, pending, reply } = await reconnect()
    reply(pending[1], true, '')
    reply(pending[2], false, 'latest')
    await Promise.resolve()
    expect(sent).toEqual(['first', 'latest'])
  })

  it('現在の署名に失敗した場合は接続を終了する', async () => {
    const { sent, pending, reply } = await reconnect()
    reply(pending[2], true, '')
    await Promise.resolve()
    expect(sent).toEqual(['first', 'close'])
  })

  it('Androidで本人確認から戻ったときに切断済みの署名依頼を再開しない', async () => {
    const { event, challenge, pending } = await listening('android')
    const hidden = vi.spyOn(document, 'hidden', 'get').mockReturnValue(true)
    event('retry', '1')
    event('login')
    challenge()
    event('retry', '2')
    hidden.mockReturnValue(false)
    document.dispatchEvent(new Event('visibilitychange'))
    expect(pending).toHaveLength(1)
  })
})
async function resumedHost() {
  const host = await listening('windows', 'test', true)
  const request = () =>
    host.event('message', JSON.stringify({ type: 'request', device, nonce: crypto.randomUUID() }))
  request()
  await screen.findByText('端末間の通信を確立しています…')
  host.native('active')
  vi.useFakeTimers()
  host.native('lost')
  await vi.advanceTimersByTimeAsync(1000)
  host.challenge()
  host.reply(host.pending[1], false, 'second')
  await Promise.resolve()
  host.event('message', '{"type":"ready"}')
  host.event('retry', '1')
  await vi.advanceTimersByTimeAsync(1000)
  host.challenge()
  host.reply(host.pending[2], false, 'third')
  await Promise.resolve()
  host.event('message', '{"type":"ready"}')
  return { host, request }
}

it('再接続待ちの仲介通信が復旧したら古い待機期限で共有を切らない', async () => {
  const { host, request } = await resumedHost()
  request()
  await vi.advanceTimersByTimeAsync(0)
  host.native('active')
  await vi.advanceTimersByTimeAsync(15000)
  expect(host.modes.at(-1)).toBe('sharing')
})

it('直前の相手が15秒戻らない場合は通常の受付に戻る', async () => {
  const { host } = await resumedHost()
  await vi.advanceTimersByTimeAsync(15000)
  host.challenge()
  host.reply(host.pending[3], false, 'fresh')
  await Promise.resolve()
  host.event('message', '{"type":"ready"}')
  expect(screen.getByText(/受付中 · まだ画面/)).toBeTruthy()
})

it('再接続の取り消し後は相手を限定せず通常の受信に戻る', async () => {
  const host = await listening('windows', 'test', true)
  host.event('message', JSON.stringify({ type: 'request', device, nonce: crypto.randomUUID() }))
  await screen.findByText('端末間の通信を確立しています…')
  host.native('active')
  host.native('lost')
  window.stopSession?.()
  await screen.findByText('接続中…')
  host.challenge()
  host.reply(host.pending[1], false, 'fresh')
  await Promise.resolve()
  host.event('message', '{"type":"ready"}')
  expect(screen.getByText(/受付中 · まだ画面/)).toBeTruthy()
})

it('受付の再試行待ちに回線が戻ると同じ通信に一度だけ通知する', async () => {
  const host = await listening()
  host.event('retry', '60')
  window.dispatchEvent(new Event('online'))
  window.dispatchEvent(new Event('online'))
  expect(host.sent).toEqual(['first', 'online'])
})

it('受付を停止した後の回線復帰は通知しない', async () => {
  const host = await listening('windows', 'test')
  host.event('retry', '60')
  window.stopSession?.()
  window.dispatchEvent(new Event('online'))
  expect(host.sent).toEqual(['first', 'close'])
})

it('直前の相手への再接続中に仲介通信が途切れた場合は再接続の取消と表示する', async () => {
  const host = await listening('windows', 'test', true)
  host.event('message', JSON.stringify({ type: 'request', device, nonce: crypto.randomUUID() }))
  await screen.findByText('端末間の通信を確立しています…')
  host.native('active')
  vi.useFakeTimers()
  host.native('lost')
  await vi.advanceTimersByTimeAsync(1000)
  host.event('retry', '8')
  expect(document.querySelector('#end')?.textContent).toBe('再接続を取り消す')
})

describe('受信設定', () => {
  it('Android起動時はGoに受付の可否を問い合わせる', () => {
    const { events } = setup('android')
    expect(events.at(-1)).toBe('startup')
  })

  it('受信停止を通信終了より先に通知する', async () => {
    const { events } = setup()
    window.startListening?.()
    await screen.findByText('受付中 · まだ画面は送信していません')
    fireEvent.click(screen.getByRole('button', { name: '受信を停止' }))
    expect(events.filter((event) => ['stopListening', 'close'].includes(event))).toEqual([
      'stopListening',
      'close',
    ])
  })

  it('手動開始では停止設定の解除をGoに依頼する', () => {
    const { events } = setup()
    const button = screen.getByRole('button', { name: '受信を開始' })
    button.onclick?.call(button, { isTrusted: true } as PointerEvent)
    expect(events.at(-1)).toBe('enableListening')
  })
})

it('受付の開始時点から受信停止と表示する', () => {
  setup()
  window.startListening?.()
  expect(document.querySelector('#end')?.textContent).toBe('受信を停止')
})

it('受付の再試行中はトレイにも受信停止の状態を伝える', async () => {
  const host = await listening('windows', 'test')
  host.event('retry', '8')
  expect(host.modes.at(-1)).toBe('starting')
})

it('直前の相手を待つ間はトレイに再接続中と伝える', async () => {
  const { host } = await resumedHost()
  expect(host.modes.at(-1)).toBe('resuming')
})
