// @vitest-environment jsdom
import { act, cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { App } from './App'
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
    fireEvent.click(receive)
    const hidden = receive.closest<HTMLElement>('#home')?.hidden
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
    fireEvent.click(receive)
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

async function listening(platform = 'windows', token = '', automatic = false) {
  let session = ''
  const modes: string[] = []
  const sent: string[] = []
  const pending: number[] = []
  let ID = ''
  function reply(seq: number, failed: boolean, signature: string) {
    window.deviceReply?.({
      seq,
      failed,
      self,
      devices: [],
      known: automatic,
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
      else reply(seq, false, '')
    }
    if (raw.startsWith('sandwich:signal:')) {
      const command = JSON.parse(raw.slice('sandwich:signal:'.length))
      if (command.Action === 'connect') ID = command.ID
      if (command.Action === 'send') sent.push(JSON.parse(command.Data).signature)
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
  fireEvent.click(screen.getByRole('button', { name: '受信を開始' }))
  await screen.findByText('接続中…')
  const event = (Kind: string, Data = '') => window.signalReply?.({ ID, Kind, Data })
  function challenge() {
    event('open')
    event('message', JSON.stringify({ type: 'challenge', nonce: crypto.randomUUID() }))
  }
  challenge()
  reply(pending[0], false, 'first')
  await Promise.resolve()
  event('message', '{"type":"ready"}')
  function native(kind: string) {
    window.sandwichReply?.({ id: session, kind })
  }
  return { sent, pending, reply, event, challenge, modes, native }
}

declare global {
  interface Window {
    sandwichReply?: (reply: { id: string; kind: string }) => void
    stopSession?: () => void
  }
}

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

describe('仲介先からの切断通知', () => {
  it('承認期限切れを診断ログのエラーに表示する', async () => {
    const host = await listening()
    fireEvent.click(screen.getByText('診断ログ'))
    const recording = screen.getByLabelText('この起動中に記録')
    fireEvent.click(recording)
    host.event('message', JSON.stringify({ type: 'request', device, nonce: crypto.randomUUID() }))
    await screen.findByText('60秒以内に応答してください。')
    act(() => host.event('close', 'timeout'))
    fireEvent.click(recording)
    fireEvent.change(screen.getByLabelText('レベル'), { target: { value: 'エラー' } })
    expect(screen.getByText(/^エラー .* 承認の期限が切れました。$/)).toBeTruthy()
  })
  it('共有中の終了通知だけで停止方法の案内を消さない', async () => {
    const host = await listening('windows', 'test', true)
    host.event('message', JSON.stringify({ type: 'request', device, nonce: crypto.randomUUID() }))
    await screen.findByText('端末間の通信を確立しています…')
    host.native('active')
    host.event('close', 'ended')
    expect(screen.getByText('遠隔操作中 · F12 で切断')).toBeTruthy()
  })

  it('共有中の仲介終了を診断ログに情報として残す', async () => {
    const host = await listening('windows', 'test', true)
    host.event('message', JSON.stringify({ type: 'request', device, nonce: crypto.randomUUID() }))
    await screen.findByText('端末間の通信を確立しています…')
    host.native('active')
    fireEvent.click(screen.getByText('診断ログ'))
    const recording = screen.getByLabelText('この起動中に記録')
    fireEvent.click(recording)
    act(() => host.event('close', 'ended'))
    fireEvent.click(recording)
    expect(screen.getByText(/情報 .* 仲介用の通信が終了しました。/)).toBeTruthy()
  })

  it('操作開始前の終了通知では待機を終了する', async () => {
    const host = await listening()
    host.event('close', 'ended')
    expect(screen.getByText('相手が切断しました。')).toBeTruthy()
  })

  it('承認待ちで操作側が取り消すと受信を再開する', async () => {
    const host = await listening()
    host.event('message', JSON.stringify({ type: 'request', device, nonce: crypto.randomUUID() }))
    await screen.findByText('60秒以内に応答してください。')
    host.event('close', 'ended')
    host.challenge()
    host.reply(host.pending[1], false, 'fresh')
    await Promise.resolve()
    host.event('message', '{"type":"ready"}')
    expect(screen.getByText(/受付中 · まだ画面は送信していません/)).toBeTruthy()
  })

  it('承認期限を過ぎた要求を破棄して受付を再開する', async () => {
    const host = await listening()
    host.event('message', JSON.stringify({ type: 'request', device, nonce: crypto.randomUUID() }))
    await screen.findByText('60秒以内に応答してください。')
    host.event('close', 'timeout')
    expect(screen.queryByRole('button', { name: '許可して登録' })).toBeNull()
    expect(screen.getByText('接続中…')).toBeTruthy()
  })

  it('受付中の経路が見つからない場合は受信側の案内を表示する', async () => {
    const host = await listening()
    host.event('close', 'unavailable')
    expect(screen.getByText(/受信を開始できません。仲介サーバー/)).toBeTruthy()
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

it('再受付後に相手が戻らない場合は15秒で待機を終了する', async () => {
  await resumedHost()
  await vi.advanceTimersByTimeAsync(15000)
  expect(screen.getByText('再接続の待機時間を過ぎました。')).toBeTruthy()
})
