// @vitest-environment jsdom
import { afterEach, expect, it, vi } from 'vitest'
import { channel } from './session/channel'

afterEach(() => {
  vi.useRealTimers()
})

function incoming(resume: boolean) {
  vi.useFakeTimers()
  const device = { id: 'ABCD-EFGH-JKMN' }
  const current = { device, resume: resume ? { device } : undefined }
  const finish = vi.fn()
  const retry = vi.fn()
  const receive = channel(
    { current },
    {
      platform: 'windows',
      token: '',
      video: {},
      fps: {},
      activate: vi.fn(),
      play: vi.fn(),
      retry,
      finish,
    },
  )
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
  expect(finish).toHaveBeenCalledOnce()
  expect(retry).not.toHaveBeenCalled()
})
