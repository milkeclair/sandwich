import { strict as assert } from 'node:assert'
import { test } from 'node:test'
import { join, playback, schedule } from './audio.mjs'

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

test('起動直後に10msずつ積み上げた55ms目を再生する', () => {
  const next = 0.015 + 0.01 + 0.01 + 0.01 + 0.01
  assert.equal(schedule(next, 0), next)
})

test('再生が進んでも55ms目を再生する', () => {
  const next = 16.015 + 0.01 + 0.01 + 0.01 + 0.01
  assert.equal(schedule(next, 16), next)
})

test('上限を1サンプル超えたら再生を見送る', () => {
  assert.equal(schedule(16.055 + 1 / 48000, 16), undefined)
})

test('残りがちょうどフェード時間なら再開時刻を取り直す', () => {
  assert.equal(schedule(1.002, 1), 1.005)
})

test('フェード開始まで1サンプル残っていれば連続して再生する', () => {
  const next = 1.002 + 1 / 48000
  assert.equal(schedule(next, 1), next)
})

test('音声断片を送信元と同じ48 kHzでつなぐ', (t) => {
  let rate
  class Context {
    constructor(options) {
      rate = options.sampleRate
    }
    createGain() {
      return { connect() {}, disconnect() {} }
    }
    async resume() {}
    async close() {}
  }
  const previous = globalThis.AudioContext
  t.after(() => {
    if (previous) globalThis.AudioContext = previous
    else delete globalThis.AudioContext
  })
  globalThis.AudioContext = Context
  const player = playback({})
  player.close()
  assert.equal(rate, 48000)
})

test('届かなかった音声の前後で波形が飛ぶときは直前の値からつなぐ', () => {
  const samples = new Float32Array(480).fill(-0.25)
  join(samples, 0.25, 0, false)
  assert.equal(samples[0], 0.25)
  assert.equal(samples[96], -0.25)
})

test('音楽の連続した上り坂は加工しない', () => {
  const samples = Float32Array.from({ length: 480 }, (_, i) => Math.min(i * 0.125, 1))
  const original = samples.slice()
  join(samples, -0.125, 0.125, false)
  assert.deepEqual(samples, original)
})

function setup(t) {
  const players = []
  class Player {
    constructor() {
      players.push(this)
    }
    async play() {
      this.playing = true
    }
    pause() {
      this.playing = false
    }
  }
  class Context {
    state = 'running'
    createGain() {
      return { gain: { value: 1 }, connect() {}, disconnect() {} }
    }
    createMediaStreamSource(stream) {
      return {
        connect() {
          stream.connected = true
        },
        disconnect() {
          stream.connected = false
        },
      }
    }
    async resume() {}
    async close() {}
  }
  const original = Object.getOwnPropertyDescriptors(globalThis)
  function install(name, value) {
    Object.defineProperty(globalThis, name, { configurable: true, value })
    t.after(() => {
      if (original[name]) Object.defineProperty(globalThis, name, original[name])
      else Reflect.deleteProperty(globalThis, name)
    })
  }
  install('AudioContext', Context)
  install('Audio', Player)
  install('MediaStream', class {})
  const button = {}
  const sound = playback(button)
  t.after(() => sound.close())
  return { sound, players, button }
}

test('Chromiumの音声要素は消音してWeb Audioからだけ音を出す', (t) => {
  const { sound, players } = setup(t)
  sound.attach({})
  assert.equal(players[0].playing && players[0].muted, true)
})

test('切断時に古い音声トラックを出力から外す', (t) => {
  const { sound, players } = setup(t)
  sound.attach({})
  const stream = players[0].srcObject
  sound.detach()
  assert.equal(stream.connected, false)
  assert.equal(players[0].srcObject, null)
})

test('再接続前のトラックが遅れて終了しても現在の音を止めない', (t) => {
  const { sound, players } = setup(t)
  const previous = {}
  sound.attach(previous)
  sound.attach({})
  previous.onended()
  assert.equal(players[1].srcObject.connected, true)
})
