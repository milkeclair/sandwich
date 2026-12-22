// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from 'vitest'
import { linuxViewer } from './viewer'

function connect() {
  const open = vi.fn()
  const post = vi.fn()
  const draw = vi.fn()
  const audio = vi.fn()
  const end = vi.fn()
  const viewer = linuxViewer('offer', {
    post,
    sign: vi.fn(),
    open,
    audio,
    draw,
    end,
  })
  function request() {
    const message = post.mock.lastCall?.[0]
    return JSON.parse(message.slice('sandwich:viewer:'.length))
  }
  return { viewer, request, draw, audio, end, open }
}

afterEach(() => {
  delete window.viewerReply
  vi.useRealTimers()
  vi.unstubAllGlobals()
})

describe('Linuxの接続終了', () => {
  it('相手が終了したときは共有開始前かどうかを判定できるようにする', () => {
    const { viewer, request, end } = connect()
    const value = '相手が切断しました。'
    window.viewerReply?.({ ...request(), kind: 'end', value })
    viewer.close()
    expect(end).toHaveBeenCalledWith(value, 'end')
  })

  it('通信断のときは再接続の対象として通知する', () => {
    const { viewer, request, end } = connect()
    window.viewerReply?.({ ...request(), kind: 'lost' })
    viewer.close()
    expect(end).toHaveBeenCalledWith('端末間の通信が途切れました。', 'lost')
  })

  it('登録の確認切れを映像エラーにせず共通の切断処理へ渡す', () => {
    const { viewer, request, open } = connect()
    window.viewerReply?.({ ...request(), kind: 'open' })
    const receive = vi.fn()
    open.mock.calls[0][0].onmessage = receive
    const value = '{"stop":true,"expired":true}'
    window.viewerReply?.({ ...request(), kind: 'header', value })
    viewer.close()
    expect(receive).toHaveBeenCalledWith({ data: value })
  })

  it('壊れた映像情報は受信エラーとして伝える', () => {
    const { viewer, request, end } = connect()
    window.viewerReply?.({ ...request(), kind: 'header', value: '{}' })
    viewer.close()
    expect(end).toHaveBeenCalledWith('Linuxの映像受信に失敗しました。')
  })
})

describe('Linuxの通信統計', () => {
  it('今回の要求に対応する応答を待つ', async () => {
    const { viewer, request } = connect()
    const report = viewer.getStats()
    const query = request()
    await Promise.resolve()
    window.viewerReply?.({ ...query, value: '{"pair":{"bytesReceived":100}}' })
    expect((await report).get('pair')).toEqual({ bytesReceived: 100 })
    viewer.close()
  })
  it('前の要求が遅れて到着しても最新の値を表示する', async () => {
    const { viewer, request } = connect()
    const first = viewer.getStats()
    const old = request()
    const second = viewer.getStats()
    const current = request()
    window.viewerReply?.({ ...old, value: '{"pair":{"bytesReceived":120}}' })
    window.viewerReply?.({ ...current, value: '{"pair":{"bytesReceived":180}}' })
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

it('Linuxの復号時間に次の描画までの待ち時間を含めない', () => {
  vi.useFakeTimers()
  vi.stubGlobal(
    'EncodedVideoChunk',
    class {
      readonly timestamp: number
      constructor({ timestamp }: EncodedVideoChunkInit) {
        this.timestamp = timestamp
      }
    },
  )
  vi.stubGlobal(
    'VideoDecoder',
    class {
      constructor(
        readonly callbacks: { output: (frame: Pick<VideoFrame, 'timestamp' | 'close'>) => void },
      ) {}
      configure() {}
      decode({ timestamp }: EncodedVideoChunk) {
        setTimeout(() => this.callbacks.output({ timestamp, close: vi.fn() }), 2)
      }
      close() {}
    },
  )
  const { viewer, request, draw } = connect()
  const msg = { id: request().id, screen: 0, codec: 'video/VP9' }
  const value = JSON.stringify({ video: 1, generation: 1, count: 1, screen: 0, codec: 'VP9' })
  window.viewerReply?.({ ...msg, kind: 'header', value })
  const frame = { ...msg, kind: 'frame', value: 'gkmDQgAn8BZwAA==' }
  window.viewerReply?.(frame)
  vi.advanceTimersByTime(3)
  window.viewerReply?.(frame)
  vi.advanceTimersToNextFrame()
  viewer.close()
  expect(draw.mock.calls[1]?.[3]).toBe(2)
})

describe('Linuxの再生音', () => {
  it('10msの音声を元のバイト列で再生側に渡す', () => {
    const { viewer, request, audio } = connect()
    const bytes = new Uint8Array(960)
    bytes[959] = 255
    window.viewerReply?.({
      ...request(),
      kind: 'audio',
      value: btoa(String.fromCharCode(...bytes)),
    })
    expect(audio).toHaveBeenCalledWith(bytes.buffer)
    viewer.close()
  })
  it('短い音声パケットは破棄する', () => {
    const { viewer, request, audio } = connect()
    window.viewerReply?.({ ...request(), kind: 'audio', value: 'AAAA' })
    expect(audio).not.toHaveBeenCalled()
    viewer.close()
  })
})

it('Linuxの経路と映像の統計を一緒に受け取る', async () => {
  const { viewer, request } = connect()
  const pending = viewer.getStats()
  const stats = {
    pair: { type: 'candidate-pair', bytesReceived: 3000 },
    video: { type: 'inbound-rtp', trackIdentifier: 'screen-1', packetsReceived: 2 },
  }
  window.viewerReply?.({ ...request(), kind: 'stats', value: JSON.stringify(stats) })
  expect(await pending).toEqual(new Map(Object.entries(stats)))
  viewer.close()
})
