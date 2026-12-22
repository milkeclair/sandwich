// @vitest-environment jsdom
import { act, cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, expect, it, vi } from 'vitest'
import { App } from './App'
import { recording } from './Diagnostics'
import { clearSamples, samples } from './samples'
import { bindControls } from './session/controls.js'

function controls() {
  vi.useFakeTimers()
  const { container } = render(<App />)
  const video = container.querySelector('canvas')
  if (!video) throw Error()
  const peer = { getStats: vi.fn(async () => new Map()) }
  const session = { enabled: true, header: { codec: 'VP9', fps: 60 }, peer }
  const state = { current: session }
  const { updateStats } = bindControls(state, {
    video,
    zoom: container.querySelector('#zoom'),
    monitor: container.querySelector('#monitor'),
    fps: container.querySelector('#fps'),
    transmit: vi.fn(),
    finish: vi.fn(),
  })
  return { peer, start: () => updateStats(session), stats: container.querySelector('#stats') }
}
afterEach(() => {
  if (recording()) fireEvent.click(screen.getByLabelText('この起動中に記録'))
  cleanup()
  clearSamples()
  vi.useRealTimers()
})
it('初期状態で性能を閉じている間は統計を要求しない', async () => {
  const view = controls()
  view.start()
  await vi.advanceTimersByTimeAsync(1000)
  expect(view.peer.getStats).not.toHaveBeenCalled()
})
it('表示を開かず記録した区間に映像サイズと目標FPSがある', async () => {
  const view = controls()
  fireEvent.click(screen.getByLabelText('この起動中に記録'))
  view.start()
  await act(async () => {
    await vi.advanceTimersByTimeAsync(1000)
  })
  expect(JSON.parse(samples())).toMatchObject({ targetFps: 60, width: 300, height: 150 })
})
it('性能の開閉を挟んでも記録の周期を変えない', async () => {
  const view = controls()
  fireEvent.click(screen.getByLabelText('この起動中に記録'))
  view.start()
  if (!view.stats) throw Error()
  await vi.advanceTimersByTimeAsync(300)
  fireEvent.click(view.stats)
  await vi.advanceTimersByTimeAsync(300)
  fireEvent.click(view.stats)
  await act(async () => {
    await vi.advanceTimersByTimeAsync(1400)
  })
  expect(samples().split('\n')).toHaveLength(2)
})
