import { strict as assert } from 'node:assert'
import { test } from 'node:test'
import { monitorIndex, playMonitor } from './monitor.mjs'

test('WebKitがトラックIDを置き換えても4番目の画面を識別する', () => {
  const track = { kind: 'video', id: 'dcbce99a-67ff-4e9f-b53a-aa9e74bbd77a' }
  assert.equal(monitorIndex({ track, streams: [{ id: 'desktop-3' }] }), 3)
})

const video = { kind: 'video', id: 'screen-0' }

test('先頭の画面は0として識別する', () => {
  assert.equal(monitorIndex({ track: video, streams: [{ id: 'desktop-0' }] }), 0)
})

test('ストリームがない場合にトラック名で推測しない', () => {
  assert.equal(monitorIndex({ track: video, streams: [] }), null)
})

test('複数の画面を指すトラックは拒否する', () => {
  assert.equal(
    monitorIndex({ track: video, streams: [{ id: 'desktop-0' }, { id: 'desktop-1' }] }),
    null,
  )
})

test('範囲外の画面は拒否する', () => {
  assert.equal(monitorIndex({ track: video, streams: [{ id: 'desktop-64' }] }), null)
})

test('選択した画面のヘッダーが来るまで再生しない', () => {
  const session = {
    screen: 1,
    generation: 2,
    header: { screen: 0, generation: 2 },
    players: new Map([[1, {}]]),
  }
  playMonitor(session, assert.fail)
  assert.equal(session.playing, undefined)
})

test('同じ画面でも前の切替世代のヘッダーでは再生しない', () => {
  const session = {
    screen: 0,
    generation: 3,
    header: { screen: 0, generation: 1 },
    players: new Map([[0, {}]]),
  }
  playMonitor(session, assert.fail)
  assert.equal(session.playing, undefined)
})
