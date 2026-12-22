// @vitest-environment jsdom
import { cleanup, render } from '@testing-library/react'
import { afterEach, expect, it, vi } from 'vitest'
import { App } from './App'
import { display } from './session/display.js'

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
    generation: 2,
    screen: 1,
    header: { generation: 2, screen: 1, count: 2 },
    channel: { readyState: 'open', send: (raw: string) => events.push(raw) },
    registered: true,
    players: new Map(),
    readers: new Map(),
  }
  const screen = display(
    { current: session },
    {
      video,
      monitor: container.querySelector('#monitor'),
      fps: container.querySelector('#fps'),
      tray: vi.fn(),
      request: vi.fn(),
      finish: vi.fn(),
      updateStats: vi.fn(),
    },
  )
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
  return { events, session, draw: () => paint() }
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
