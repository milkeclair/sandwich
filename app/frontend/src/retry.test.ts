// @vitest-environment jsdom
import { afterEach, expect, it, vi } from 'vitest'
import { channel } from './session/channel'

afterEach(() => {
  vi.useRealTimers()
})

function incoming(resume: boolean) {
  vi.useFakeTimers()
  const device = { id: 'ABCD-EFGH-JKMN' }
  const current = { role: 'viewer', device, resume: resume ? { device } : undefined }
  const state: { current: typeof current | null } = { current }
  const finish = vi.fn(() => {
    state.current = null
  })
  const retry = vi.fn()
  const receive = channel(state, {
    platform: 'windows',
    token: '',
    video: {},
    fps: {},
    activate: vi.fn(),
    adapt: vi.fn(),
    play: vi.fn(),
    retry,
    finish,
  })
  const wire = { onclose: () => {}, onmessage: (_event: MessageEvent) => {} }
  receive(current, wire)
  return { wire, retry, finish }
}

it('再接続の最初の映像が届く前に操作経路が切れても再試行の可否を問い合わせる', () => {
  const { wire, retry } = incoming(true)
  wire.onclose()
  expect(retry).toHaveBeenCalledOnce()
})

it('初回の映像が届く前に操作経路が切れた場合は自動で再送しない', () => {
  const { wire, retry } = incoming(false)
  wire.onclose()
  expect(retry).not.toHaveBeenCalled()
})

it('相手の切断通知で再接続を続けない', () => {
  const { wire, retry, finish } = incoming(true)
  wire.onmessage(new MessageEvent('message', { data: '{"stop":true}' }))
  wire.onclose()
  expect(finish).toHaveBeenCalledOnce()
  expect(retry).not.toHaveBeenCalled()
})

it('再接続で画面表示前に終了を通知されたら接続先の確認を案内する', () => {
  const { wire, finish } = incoming(true)
  wire.onmessage(new MessageEvent('message', { data: '{"stop":true}' }))
  expect(finish).toHaveBeenCalledWith(
    '画面が表示される前に接続が終了しました。接続先で画面共有の権限とロック状態を確認してください。',
  )
})
