// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from 'vitest'
import { linuxViewer } from './viewer'

function connect() {
  const post = vi.fn()
  const viewer = linuxViewer('offer', {
    post,
    sign: vi.fn(),
    open: vi.fn(),
    draw: vi.fn(),
    end: vi.fn(),
  })
  function request() {
    const message = post.mock.lastCall?.[0]
    return JSON.parse(message.slice('sandwich:viewer:'.length))
  }
  return { viewer, request }
}

afterEach(() => {
  delete window.viewerReply
  vi.useRealTimers()
})

describe('Linuxの通信統計', () => {
  it('今回の要求に対応する応答を待つ', async () => {
    const { viewer, request } = connect()
    const report = viewer.getStats()
    const query = request()
    await Promise.resolve()
    window.viewerReply?.({ ...query, value: '{"bytesReceived":100}' })
    expect((await report).get('pair')).toEqual({ bytesReceived: 100 })
    viewer.close()
  })
  it('前の要求が遅れて到着しても最新の値を表示する', async () => {
    const { viewer, request } = connect()
    const first = viewer.getStats()
    const old = request()
    const second = viewer.getStats()
    const current = request()
    window.viewerReply?.({ ...old, value: '{"bytesReceived":120}' })
    window.viewerReply?.({ ...current, value: '{"bytesReceived":180}' })
    await first
    expect((await second).get('pair')).toEqual({ bytesReceived: 180 })
    viewer.close()
  })
  it('応答がないときは次の計測までに未取得とする', async () => {
    vi.useFakeTimers()
    const { viewer } = connect()
    const report = viewer.getStats()
    vi.advanceTimersByTime(1000)
    expect((await report).size).toBe(0)
    viewer.close()
  })
  it('切断時には未完了の要求を空の報告で終える', async () => {
    const { viewer } = connect()
    const report = viewer.getStats()
    viewer.close()
    expect((await report).size).toBe(0)
  })
  it('切断後は新たな計測を要求しない', async () => {
    const { viewer, request } = connect()
    viewer.close()
    await viewer.getStats()
    expect(request().kind).toBe('stop')
  })
})
