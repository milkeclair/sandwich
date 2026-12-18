import { strict as assert } from 'node:assert'
import { test } from 'node:test'
import { keyCode } from './keyboard.mjs'

test('WebView2で物理コードが空のaを送る', () => {
  assert.equal(keyCode({ code: '', key: 'a' }), 'KeyA')
})

test('大文字も同じキーに対応する', () => {
  assert.equal(keyCode({ code: '', key: 'A' }), 'KeyA')
})

test('物理コードが空の数字を送る', () => {
  assert.equal(keyCode({ code: '', key: '5' }), 'Digit5')
})

test('文字と物理配置が異なるときは物理コードを使う', () => {
  assert.equal(keyCode({ code: 'KeyQ', key: 'a' }), 'KeyQ')
})

test('変換中の文字からキーを推定しない', () => {
  assert.equal(keyCode({ code: '', key: 'a', isComposing: true }), '')
})

test('IME処理中のProcessを変換しない', () => {
  assert.equal(keyCode({ code: '', key: 'Process' }), '')
})

test('記号を変換しない', () => {
  assert.equal(keyCode({ code: '', key: '!' }), '')
})

test('全角文字を変換しない', () => {
  assert.equal(keyCode({ code: '', key: '５' }), '')
})
