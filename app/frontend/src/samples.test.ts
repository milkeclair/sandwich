import { afterEach, expect, it, vi } from 'vitest'
import { addSample, clearSamples, samples } from './samples'

afterEach(() => {
  clearSamples()
  vi.restoreAllMocks()
})
it('900件を超えたら最も古い区間を除く', () => {
  for (let index = 0; index <= 900; index++) addSample({ drawn: index })
  const lines = samples().split('\n')
  expect(lines).toHaveLength(900)
  expect(JSON.parse(lines[0]).drawn).toBe(1)
})
it('中断後に記録を再開すると直近15分より前の区間を除く', () => {
  vi.spyOn(performance, 'now').mockReturnValueOnce(0).mockReturnValueOnce(900001)
  addSample({ fps: 10 })
  addSample({ fps: 30 })
  expect(samples().split('\n')).toHaveLength(1)
})
it('許可した計測項目以外と欠測値は保存しない', () => {
  addSample({ id: 123456, ip: 12, drawn: 0, rttMs: NaN, rxKbps: undefined })
  expect(JSON.parse(samples())).toEqual({ timeMs: expect.any(Number), drawn: 0 })
})
it('最大件数を保存上限内で出力できる', () => {
  const sample = {
    width: 3840,
    height: 2160,
    targetFps: 60,
    intervalMs: 1000.1,
    fps: 59.9999,
    drawn: 60,
    decoded: 60,
    drawLossPct: 0,
    decodeMs: 12,
    encodeMs: 5,
    rttMs: 10,
    rxKbps: 5000,
    txKbps: 100,
    jitterMs: 10,
    received: 1000,
    missing: 5,
    retransmitted: 3,
    packetLossPct: 0.5,
  }
  for (let i = 0; i < 900; i++) addSample(sample)
  expect(new TextEncoder().encode(samples()).length).toBeLessThan(1024 * 1024)
})
