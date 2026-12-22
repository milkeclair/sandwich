// @vitest-environment jsdom
import { cleanup, fireEvent, render } from '@testing-library/react'
import { afterEach, expect, it, vi } from 'vitest'
import { App } from './App'
import { bindControls } from './session/controls.js'

function viewer() {
  vi.useFakeTimers()
  const { container } = render(<App />)
  const video = container.querySelector('canvas')
  const resolution = container.querySelector<HTMLSelectElement>('#resolution')
  if (!video || !resolution) throw Error('操作欄がありません')
  const session = {
    enabled: true,
    generation: 1,
    screen: 1,
    header: { limit: 0, fps: 60 },
  }
  const transmit = vi.fn()
  const { adapt } = bindControls(
    { current: session },
    {
      video,
      monitor: container.querySelector('#monitor'),
      fps: container.querySelector('#fps'),
      zoom: container.querySelector('#zoom'),
      transmit,
      finish: vi.fn(),
    },
  )
  return { session, resolution, transmit, adapt }
}
afterEach(() => {
  cleanup()
  vi.useRealTimers()
})

it('720pを選ぶと同じモニターに解像度だけを要求する', () => {
  const { resolution, transmit } = viewer()
  fireEvent.change(resolution, { target: { value: '720' } })
  expect(transmit.mock.calls).toEqual([['reset'], ['select', { screen: 1, limit: 720 }]])
})
it('自動ではホストの提案を採用し新しい画面まで入力を止める', () => {
  const { session, adapt } = viewer()
  adapt(session, { limit: 0, suggested: 900 })
  expect(session).toMatchObject({ generation: 2, enabled: false })
})
it('原寸の指定を自動調整で上書きしない', () => {
  const { session, resolution, adapt, transmit } = viewer()
  fireEvent.change(resolution, { target: { value: '0' } })
  adapt(session, { limit: 0, suggested: 720 })
  expect(transmit).not.toHaveBeenCalled()
})
it('ドラッグ操作中は自動変更を見送る', () => {
  const { session, adapt, transmit } = viewer()
  Object.assign(session, { drag: { id: 1 } })
  adapt(session, { limit: 0, suggested: 720 })
  expect(transmit).not.toHaveBeenCalled()
})
