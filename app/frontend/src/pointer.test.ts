// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { cancelMove, queueMove } from './pointer.mjs'

beforeEach(() => {
  vi.useFakeTimers()
})
afterEach(() => {
  vi.useRealTimers()
})

describe('ポインターの移動', () => {
  it('同じ描画周期に届いた最後の座標だけを送る', () => {
    const session = { generation: 1 }
    const send = vi.fn()
    queueMove(session, new PointerEvent('pointermove', { clientX: 10 }), send)
    const latest = new PointerEvent('pointermove', { clientX: 90 })
    queueMove(session, latest, send)
    vi.advanceTimersToNextFrame()
    expect(send.mock.calls.map(([event]) => event.clientX)).toEqual([90])
  })
  it('中断した移動を送らない', () => {
    const session = { generation: 1 }
    const send = vi.fn()
    queueMove(session, new PointerEvent('pointermove'), send)
    cancelMove(session)
    vi.advanceTimersToNextFrame()
    expect(send).not.toHaveBeenCalled()
  })
  it('切り替え前のモニターの移動を破棄する', () => {
    const session = { generation: 1 }
    const send = vi.fn()
    queueMove(session, new PointerEvent('pointermove'), send)
    session.generation++
    vi.advanceTimersToNextFrame()
    expect(send).not.toHaveBeenCalled()
  })
})
