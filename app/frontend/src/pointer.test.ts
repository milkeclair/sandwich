// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { cancelMove, queueMove, released } from './pointer.mjs'
import { bindInput } from './session/input.js'

beforeEach(() => {
  vi.useFakeTimers()
})
afterEach(() => {
  vi.useRealTimers()
})

describe('ポインターの移動', () => {
  it('最初の移動は描画を待たずに送る', async () => {
    const send = vi.fn()
    const move = new PointerEvent('pointermove')
    queueMove({ generation: 1 }, move, send)
    await Promise.resolve()
    expect(send).toHaveBeenCalledExactlyOnceWith(move)
  })

  it('初動の後は描画ごとに最新の座標だけを送り、停止後に再送しない', async () => {
    const session = { generation: 1 }
    const send = vi.fn()
    const move = (clientX: number) =>
      queueMove(session, new PointerEvent('pointermove', { clientX }), send)
    move(10)
    await Promise.resolve()
    move(20)
    await Promise.resolve()
    move(30)
    vi.advanceTimersToNextFrame()
    move(40)
    await Promise.resolve()
    move(50)
    vi.advanceTimersToNextFrame()
    vi.advanceTimersToNextFrame()
    expect(send.mock.calls.map(([event]) => event.clientX)).toEqual([10, 30, 50])
  })

  it('初動後にキャンセルすると保留中の移動を破棄する', async () => {
    const session = { generation: 1 }
    const send = vi.fn()
    queueMove(session, new PointerEvent('pointermove'), send)
    await Promise.resolve()
    queueMove(session, new PointerEvent('pointermove'), send)
    cancelMove(session)
    vi.advanceTimersToNextFrame()
    expect(send).toHaveBeenCalledTimes(1)
  })

  it('モニター切り替え直後の最初の移動は新しい画面にだけ送る', async () => {
    const session = { generation: 1 }
    const previous = vi.fn()
    const current = vi.fn()
    queueMove(session, new PointerEvent('pointermove'), previous)
    cancelMove(session)
    session.generation++
    const move = new PointerEvent('pointermove', { clientX: 80 })
    queueMove(session, move, current)
    await Promise.resolve()
    vi.advanceTimersToNextFrame()
    expect(previous).not.toHaveBeenCalled()
    expect(current).toHaveBeenCalledExactlyOnceWith(move)
  })

  it('同じ処理内で続けて届いた最後の座標だけを送る', async () => {
    const session = { generation: 1 }
    const send = vi.fn()
    queueMove(session, new PointerEvent('pointermove', { clientX: 10 }), send)
    const latest = new PointerEvent('pointermove', { clientX: 90 })
    queueMove(session, latest, send)
    await Promise.resolve()
    vi.advanceTimersToNextFrame()
    expect(send.mock.calls.map(([event]) => event.clientX)).toEqual([90])
  })
  it('中断した移動を送らない', async () => {
    const session = { generation: 1 }
    const send = vi.fn()
    queueMove(session, new PointerEvent('pointermove'), send)
    cancelMove(session)
    await Promise.resolve()
    vi.advanceTimersToNextFrame()
    expect(send).not.toHaveBeenCalled()
  })
  it('切り替え前のモニターの移動を破棄する', async () => {
    const session = { generation: 1 }
    const send = vi.fn()
    queueMove(session, new PointerEvent('pointermove'), send)
    session.generation++
    await Promise.resolve()
    vi.advanceTimersToNextFrame()
    expect(send).not.toHaveBeenCalled()
  })
})

describe('ドラッグの終了', () => {
  it('右ボタンが残っていても左ボタンの解放を検出する', () => {
    const drag = { id: 1, code: 'left' }
    expect(released(drag, { pointerId: 1, buttons: 2 })).toBe(true)
  })
  it('左ボタンが残っていても右ボタンの解放を検出する', () => {
    const drag = { id: 1, code: 'right' }
    expect(released(drag, { pointerId: 1, buttons: 1 })).toBe(true)
  })
  it('右ボタンを追加で押しても左ドラッグを継続する', () => {
    const drag = { id: 1, code: 'left' }
    expect(released(drag, { pointerId: 1, buttons: 3 })).toBe(false)
  })
  it('別の指を離してもドラッグを継続する', () => {
    const drag = { id: 1, code: 'left' }
    expect(released(drag, { pointerId: 2, buttons: 0 })).toBe(false)
  })
})

describe('映像のスクロール', () => {
  function viewer() {
    const video = document.createElement('canvas')
    video.tabIndex = 0
    video.width = video.height = 100
    video.getBoundingClientRect = () => new DOMRect(0, 0, 200, 100)
    document.body.append(video)
    video.focus()
    const events: unknown[] = []
    const send = (raw: string) => events.push(JSON.parse(raw))
    const channel = { readyState: 'open', bufferedAmount: 0, send }
    const current = { enabled: true, role: 'viewer', generation: 1, channel }
    bindInput({ current }, { video, finish: vi.fn() })
    return { video, events, current }
  }
  afterEach(() => document.body.replaceChildren())

  it('横方向だけの操作を上スクロールに変換しない', () => {
    const { video, events } = viewer()
    video.dispatchEvent(new WheelEvent('wheel', { clientX: 100, deltaX: 4 }))
    expect(events).toEqual([])
  })
  it('映像の左右の余白からは送らない', () => {
    const { video, events } = viewer()
    video.dispatchEvent(new WheelEvent('wheel', { clientX: 20, deltaY: 1 }))
    expect(events).toEqual([])
  })
  it('移動の描画待ち中でもホイールの位置で操作し、古い位置に戻さない', async () => {
    const { video, events } = viewer()
    video.dispatchEvent(new PointerEvent('pointermove', { clientX: 60 }))
    video.dispatchEvent(new WheelEvent('wheel', { clientX: 100, deltaY: 1 }))
    await Promise.resolve()
    vi.advanceTimersToNextFrame()
    expect(events).toEqual([
      { kind: 'move', generation: 1, x: 32768, y: 0 },
      { kind: 'wheel', generation: 1, y: -120 },
    ])
  })
  it('画面切替直後は同じ座標でも移動を先に送り、連続スクロール中は繰り返さない', () => {
    const { video, events, current } = viewer()
    const wheel = () => video.dispatchEvent(new WheelEvent('wheel', { clientX: 50, deltaY: -1 }))
    wheel()
    current.generation++
    events.length = 0
    wheel()
    wheel()
    expect(events).toEqual([
      { kind: 'move', generation: 2, x: 0, y: 0 },
      { kind: 'wheel', generation: 2, y: 120 },
      { kind: 'wheel', generation: 2, y: 120 },
    ])
  })
})

it('ドラッグの解放位置を送り、保留した古い位置へ戻さない', async () => {
  const video = document.createElement('canvas')
  video.tabIndex = 0
  video.width = video.height = 100
  video.getBoundingClientRect = () => new DOMRect(0, 0, 100, 100)
  video.setPointerCapture = vi.fn()
  document.body.append(video)
  const send = vi.fn()
  const channel = { readyState: 'open', bufferedAmount: 0, send }
  const current = { enabled: true, role: 'viewer', generation: 1, channel }
  bindInput({ current }, { video, finish: vi.fn() })
  function pointer(type: string, clientX: number, buttons: number) {
    video.dispatchEvent(new PointerEvent(type, { clientX, buttons, pointerId: 1 }))
  }
  try {
    pointer('pointerdown', 0, 1)
    pointer('pointermove', 25, 1)
    await Promise.resolve()
    send.mockClear()
    pointer('pointermove', 50, 1)
    pointer('pointerup', 100, 0)
    await Promise.resolve()
    vi.advanceTimersToNextFrame()
    expect(send.mock.calls.map(([value]) => JSON.parse(value))).toEqual([
      { kind: 'move', generation: 1, x: 65535, y: 0 },
      { kind: 'button', generation: 1, x: 65535, y: 0, code: 'left', down: false },
    ])
  } finally {
    video.remove()
  }
})
