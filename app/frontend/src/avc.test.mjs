import assert from 'node:assert/strict'
import test from 'node:test'
import { inspect } from './avc.mjs'

test('IDRのSPSとPPSを復号器に渡す', () => {
  const frame = Uint8Array.of(0, 0, 0, 4, 103, 66, 0, 31, 0, 0, 0, 2, 104, 7, 0, 0, 0, 1, 101)
  assert.deepEqual(inspect(frame), {
    key: true,
    description: Uint8Array.of(1, 66, 0, 31, 255, 225, 0, 4, 103, 66, 0, 31, 1, 0, 2, 104, 7),
  })
})

test('差分画像の内部にある5をIDRにしない', () => {
  assert.equal(inspect(Uint8Array.of(0, 0, 0, 2, 65, 5)).key, false)
})

test('末尾を越えるNALを拒否する', () => {
  assert.throws(() => inspect(Uint8Array.of(0, 0, 0, 2, 103)))
})
