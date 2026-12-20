import { strict as assert } from 'node:assert'
import { test } from 'node:test'
import { schedule } from './audio.mjs'

test('最初の音は15ms後から再生する', () => {
  assert.equal(schedule(0, 1), 1.015)
})

test('音声が間に合えば直前の末尾から連続して再生する', () => {
  assert.equal(schedule(1.015, 1.01), 1.015)
})

test('45msの遅れを取り戻した直後のパケットを捨てない', () => {
  const restart = schedule(1.015, 1.045)
  const last = restart + 0.04
  assert.equal(schedule(last, 1.045), last)
})

test('再生待ちが55msを超えたら音声を追加しない', () => {
  assert.equal(schedule(1.056, 1), undefined)
})
