import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { test } from 'node:test'
import { fileURLToPath } from 'node:url'

const script = fileURLToPath(new URL('edition.mjs', import.meta.url))
const config = {
  EDITION: 'private',
  SIGNALING_URL: 'https://desk-1.example.org/',
  RELEASES_URL: 'https://github.com/example/desk-app/releases',
}

function check(env) {
  const result = spawnSync(process.execPath, [script], { env, encoding: 'utf8' })
  if (result.error) throw result.error
  return result.status
}

test('汎用版は設定不要', () => {
  assert.equal(check({}), 0)
})

test('汎用版への仲介先の混入を拒否', () => {
  assert.equal(check({ SIGNALING_URL: config.SIGNALING_URL }), 1)
})

test('専用版の仲介先と配布先を受理', () => {
  assert.equal(check(config), 0)
})

test('専用版で仲介先が未設定なら拒否', () => {
  assert.equal(check({ ...config, SIGNALING_URL: '' }), 1)
})

test('ルートだけのホスト名を拒否', () => {
  assert.equal(check({ ...config, SIGNALING_URL: 'https://./' }), 1)
})

test('空のラベルを拒否', () => {
  assert.equal(check({ ...config, SIGNALING_URL: 'https://desk..example.org/' }), 1)
})

test('ハイフンで終わるラベルを拒否', () => {
  assert.equal(check({ ...config, SIGNALING_URL: 'https://desk-.example.org/' }), 1)
})

test('64文字のラベルを拒否', () => {
  assert.equal(check({ ...config, SIGNALING_URL: 'https://' + 'a'.repeat(64) + '.example.org/' }), 1)
})

test('GitHub と異なるホストの配布先を拒否', () => {
  assert.equal(check({ ...config, RELEASES_URL: 'https://githubXcom/example/app/releases' }), 1)
})

test('無効なIPv4アドレスを拒否', () => {
  assert.equal(check({ ...config, SIGNALING_URL: 'https://999.999.999.999/' }), 1)
})

test('ホスト名が別のIPアドレス表記に変換される指定を拒否', () => {
  assert.equal(check({ ...config, SIGNALING_URL: 'https://127.1/' }), 1)
})

test('更新の公開鍵だけではビルドしない', () => {
  assert.equal(check({...config, UPDATE_KEY:'ab'.repeat(32)}), 1)
})
test('専用版で更新用の鍵と版番号を受理', () => {
  assert.equal(check({...config, UPDATE_KEY:'ab'.repeat(32), UPDATE_BUILD:'2'}), 0)
})
test('接続先を変更できる汎用版に専用の更新元を混ぜない', () => {
  assert.equal(check({UPDATE_KEY:'ab'.repeat(32), UPDATE_BUILD:'2'}), 1)
})
