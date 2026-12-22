// @vitest-environment jsdom
import { cleanup, render } from '@testing-library/react'
import { afterEach, expect, it, vi } from 'vitest'
import { App } from './App'
import { display } from './session/display.js'
import { bindInput } from './session/input.js'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

function viewer() {
  const { container } = render(<App />)
  const video = container.querySelector('canvas')
  if (!video) throw Error('表示先がありません')
  const events: string[] = []
  const session = {
    role: 'viewer',
    generation: 2,
    screen: 1,
    header: { generation: 2, screen: 1, count: 2 },
    channel: { readyState: 'open', send: (raw: string) => events.push(raw) },
    registered: true,
    device: { id: 'ABCD-EFGH-JKMN' },
    players: new Map(),
    readers: new Map(),
  }
  const restore = vi.fn()
  const request = vi.fn()
  const finish = vi.fn()
  const state = { current: session }
  const screen = display(state, {
    video,
    monitor: container.querySelector('#monitor'),
    fps: container.querySelector('#fps'),
    tray: vi.fn(),
    request,
    finish,
    updateStats: vi.fn(),
    restore,
  })
  let paint: () => void
  vi.stubGlobal('MediaStream', class {})
  vi.spyOn(HTMLMediaElement.prototype, 'play').mockResolvedValue()
  vi.spyOn(HTMLVideoElement.prototype, 'videoWidth', 'get').mockReturnValue(320)
  vi.spyOn(HTMLVideoElement.prototype, 'videoHeight', 'get').mockReturnValue(240)
  Object.defineProperty(video, 'getContext', {
    value: () => ({ drawImage: () => events.push('draw') }),
  })
  const create = document.createElement.bind(document)
  vi.spyOn(document, 'createElement').mockImplementation((tag) => {
    const el = create(tag)
    if (el instanceof HTMLVideoElement) {
      el.requestVideoFrameCallback = (callback) => {
        paint = () =>
          callback(0, {
            presentedFrames: 1,
            width: 320,
            height: 240,
            mediaTime: 0,
            presentationTime: 0,
            expectedDisplayTime: 0,
          })
        return 1
      }
    }
    return el
  })
  screen.watch(session, { track: { kind: 'video' }, streams: [{ id: 'desktop-1' }] })
  return { video, events, session, request, restore, finish, state, draw: () => paint() }
}

it('切り替え後に描いた最初の映像だけモニターと世代を通知する', () => {
  const { draw, events } = viewer()
  draw()
  draw()
  expect(events).toEqual(['draw', '{"kind":"shown","screen":1,"generation":2}', 'draw'])
})

it('前の世代の映像は通知しない', () => {
  const { session, events, draw } = viewer()
  session.header.generation = 1
  draw()
  expect(events).toEqual([])
})

it('登録待ちに映像が続いても登録は一度だけで、成功後に描画を通知する', async () => {
  const { session, request, draw, events } = viewer()
  session.registered = false
  request.mockResolvedValue({})
  draw()
  draw()
  expect(request).toHaveBeenCalledTimes(1)
  expect(events).toEqual(['draw', 'draw'])
  await Promise.resolve()
  expect(events.at(-1)).toBe('{"kind":"shown","screen":1,"generation":2}')
})

it('登録を解除されていたら描画を通知せず接続を終了する', async () => {
  const { session, request, draw, events, finish } = viewer()
  session.registered = false
  request.mockRejectedValue(Error())
  draw()
  await vi.waitFor(() => expect(finish).toHaveBeenCalledOnce())
  expect(events).toEqual(['draw'])
})

it('別の接続に変わった後で登録が完了しても操作を開始しない', async () => {
  const { session, request, draw, events, state } = viewer()
  session.registered = false
  request.mockResolvedValue({})
  draw()
  state.current = { ...session }
  await Promise.resolve()
  expect(events).toEqual(['draw'])
})

it('登録待ちに画面が切り替わったら新しい世代の描画まで通知を待つ', async () => {
  const { session, request, draw, events } = viewer()
  session.registered = false
  request.mockResolvedValue({})
  draw()
  session.generation++
  await Promise.resolve()
  expect(events).toEqual(['draw'])
  session.header.generation++
  draw()
  expect(events.at(-1)).toBe('{"kind":"shown","screen":1,"generation":3}')
})

it('解像度の変更前に届いた寸法の違う映像では入力を再開しない', () => {
  const { session, events, draw } = viewer()
  Object.assign(session.header, { width: 640, height: 480 })
  draw()
  expect(events).toEqual([])
})

it('再接続時に最初の描画でだけ保存済みの設定を復元する', async () => {
  const { session, request, restore, draw } = viewer()
  session.registered = false
  const video = { resolution: '720', fps: 60 }
  request.mockResolvedValue({ video })
  draw()
  await Promise.resolve()
  Object.assign(session, { enabled: false })
  draw()
  expect(restore.mock.calls).toEqual([[session, video]])
})

it('通常画面の初回表示より前に発生したキーを新しい接続に渡さない', () => {
  vi.useFakeTimers()
  try {
    const { video, events, state, finish, draw } = viewer()
    bindInput(state, { video, finish })
    const pending = new KeyboardEvent('keydown', { code: 'KeyA', bubbles: true })
    vi.advanceTimersByTime(50)
    draw()
    events.length = 0
    video.dispatchEvent(pending)
    expect(events).toEqual([])
  } finally {
    vi.useRealTimers()
  }
})
