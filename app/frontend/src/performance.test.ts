import { afterEach, describe, expect, it, vi } from 'vitest'
import { Metrics } from './performance'

function peer(...entries: Record<string, unknown>[]) {
  const reports = new Map(entries.map((entry) => [String(entry.id), entry]))
  return { getStats: async () => reports }
}

const route = { type: 'transport', id: 'T01', selectedCandidatePairId: 'active' }
const pair = {
  type: 'candidate-pair',
  id: 'active',
  state: 'succeeded',
  currentRoundTripTime: 0.012,
  bytesReceived: 128,
  bytesSent: 32,
}

afterEach(() => {
  vi.restoreAllMocks()
})

describe('通信統計', () => {
  it('選択した候補の統計が届くまで旧経路の値を表示しない', async () => {
    const metrics = new Metrics('VP9')
    const old = { ...pair, id: 'old', nominated: true }
    expect(await metrics.read(peer(route, old))).toContain('RTT 未取得')
  })

  it('同じ経路で増えた受信量を経過時間で割る', async () => {
    const metrics = new Metrics('VP9')
    vi.spyOn(performance, 'now').mockReturnValueOnce(1000).mockReturnValueOnce(3000)
    await metrics.read(peer(route, pair))
    const next = { ...pair, bytesReceived: pair.bytesReceived + 10000 }
    expect(await metrics.read(peer(route, next))).toContain('受信 40.0 kbps')
  })

  it('通信に使っている経路のRTTを表示する', async () => {
    const metrics = new Metrics('VP9')
    const previous = { ...pair, id: 'old', nominated: true, currentRoundTripTime: 0.075 }
    expect(await metrics.read(peer(previous, route, pair))).toContain('RTT 12.0 ms')
  })

  it('Pionが通知する経路のRTTがゼロでも表示する', async () => {
    const metrics = new Metrics('VP9')
    expect(
      await metrics.read(peer({ ...pair, nominated: true, currentRoundTripTime: 0 })),
    ).toContain('RTT 0.0 ms')
  })

  it('経路変更前の受信量を差し引かない', async () => {
    const metrics = new Metrics('VP9')
    await metrics.read(peer({ ...pair, id: 'old', nominated: true, bytesReceived: 5000 }))
    expect(await metrics.read(peer({ ...pair, nominated: true }))).toContain('受信 未取得')
  })

  it('転送量が未提供なら未取得を表示する', async () => {
    const metrics = new Metrics('VP9')
    const source = peer({ ...pair, nominated: true, bytesSent: undefined })
    await metrics.read(source)
    expect(await metrics.read(source)).toContain('送信 未取得')
  })

  it('転送量のカウンターが戻った直後は速度を表示しない', async () => {
    const metrics = new Metrics('VP9')
    await metrics.read(peer({ ...pair, nominated: true, bytesReceived: 5000 }))
    expect(await metrics.read(peer({ ...pair, nominated: true }))).toContain('受信 未取得')
  })

  it('送信量が変わっていない場合はゼロを表示する', async () => {
    const metrics = new Metrics('VP9')
    vi.spyOn(performance, 'now').mockReturnValueOnce(1000).mockReturnValueOnce(2000)
    const source = peer({ ...pair, nominated: true })
    await metrics.read(source)
    expect(await metrics.read(source)).toContain('送信 0.0 kbps')
  })
})

describe('直接描画の統計', () => {
  const video = {
    type: 'inbound-rtp',
    id: 'R01',
    trackIdentifier: 'video',
    framesDecoded: 60,
    totalDecodeTime: 0.12,
  }

  it('最初の取得時は計測前の復号時間を表示しない', async () => {
    const metrics = new Metrics('VP9')
    metrics.track = 'video'
    expect(await metrics.read(peer(video))).toContain('復号 未取得')
  })

  it('直近の復号時間を同じ期間に復号した枚数で割る', async () => {
    const metrics = new Metrics('VP9')
    metrics.track = 'video'
    await metrics.read(peer(video))
    const next = { ...video, framesDecoded: 90, totalDecodeTime: 0.21 }
    expect(await metrics.read(peer(next))).toContain('復号 3.0 ms')
  })

  it('復号後に描画できなかった枚数の割合を表示する', async () => {
    const metrics = new Metrics('VP9')
    metrics.track = 'video'
    await metrics.read(peer(video))
    metrics.frames = 27
    expect(await metrics.read(peer({ ...video, framesDecoded: 90 }))).toContain('描画落ち 10.0%')
  })

  it('切り替え前のモニターの値を差し引かない', async () => {
    const metrics = new Metrics('VP9')
    metrics.track = 'video'
    await metrics.read(peer(video))
    metrics.track = 'second'
    const next = { ...video, id: 'R02', trackIdentifier: 'second', framesDecoded: 90 }
    expect(await metrics.read(peer(next))).toContain('描画落ち 未取得')
  })
})
