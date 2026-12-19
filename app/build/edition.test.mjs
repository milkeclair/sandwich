import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { test } from 'node:test'
import { fileURLToPath } from 'node:url'

const script = fileURLToPath(new URL('edition.mjs', import.meta.url))
const config = {
  EDITION: 'private',
  DEFAULT_SIGNALING_URL: 'https://desk-1.example.org/',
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
  assert.equal(check({ DEFAULT_SIGNALING_URL: config.DEFAULT_SIGNALING_URL }), 1)
})

test('専用版の仲介先と配布先を受理', () => {
  assert.equal(check(config), 0)
})

test('専用版で仲介先が未設定なら拒否', () => {
  assert.equal(check({ ...config, DEFAULT_SIGNALING_URL: '' }), 1)
})

test('ルートだけのホスト名を拒否', () => {
  assert.equal(check({ ...config, DEFAULT_SIGNALING_URL: 'https://./' }), 1)
})

test('空のラベルを拒否', () => {
  assert.equal(check({ ...config, DEFAULT_SIGNALING_URL: 'https://desk..example.org/' }), 1)
})

test('ハイフンで終わるラベルを拒否', () => {
  assert.equal(check({ ...config, DEFAULT_SIGNALING_URL: 'https://desk-.example.org/' }), 1)
})

test('64文字のラベルを拒否', () => {
  assert.equal(
    check({ ...config, DEFAULT_SIGNALING_URL: 'https://' + 'a'.repeat(64) + '.example.org/' }),
    1,
  )
})

test('GitHub と異なるホストの配布先を拒否', () => {
  assert.equal(check({ ...config, RELEASES_URL: 'https://githubXcom/example/app/releases' }), 1)
})

test('無効なIPv4アドレスを拒否', () => {
  assert.equal(check({ ...config, DEFAULT_SIGNALING_URL: 'https://999.999.999.999/' }), 1)
})

test('ホスト名が別のIPアドレス表記に変換される指定を拒否', () => {
  assert.equal(check({ ...config, DEFAULT_SIGNALING_URL: 'https://127.1/' }), 1)
})

const updates = {
  UPDATE_URL: 'https://downloads.example.org/updates/',
  UPDATE_PUBLIC_KEY: 'ab'.repeat(32),
  UPDATE_BUILD: '2',
}

test('独自ビルドで仲介先と異なる更新先を使える', () => {
  assert.equal(check({ ...config, ...updates }), 0)
})

test('汎用版に更新設定を混ぜない', () => {
  assert.equal(check(updates), 1)
})

test('更新先の指定がなければ仲介先を流用しない', () => {
  assert.equal(check({ ...config, ...updates, UPDATE_URL: undefined }), 1)
})

test('更新用の公開鍵がなければ拒否する', () => {
  assert.equal(check({ ...config, ...updates, UPDATE_PUBLIC_KEY: undefined }), 1)
})

test('版番号がなければ拒否する', () => {
  assert.equal(check({ ...config, ...updates, UPDATE_BUILD: undefined }), 1)
})

test('更新用の公開鍵だけではビルドしない', () => {
  assert.equal(check({ ...config, UPDATE_PUBLIC_KEY: updates.UPDATE_PUBLIC_KEY }), 1)
})

test('暗号化されない更新先を拒否する', () => {
  assert.equal(check({ ...config, ...updates, UPDATE_URL: 'http://downloads.example.org/' }), 1)
})

test('認証情報入りの更新先を拒否する', () => {
  assert.equal(
    check({ ...config, ...updates, UPDATE_URL: 'https://a:b@downloads.example.org/' }),
    1,
  )
})

test('上位ディレクトリを参照する更新先を拒否する', () => {
  assert.equal(check({ ...config, ...updates, UPDATE_URL: 'https://downloads.example.org/../' }), 1)
})

test('ビルド引数へは指定した更新先だけを渡す', () => {
  const pkg = 'github.com/milkeclair/sandwich/app/internal/application/update'
  const expected = `-X ${pkg}.origin=${updates.UPDATE_URL} -X ${pkg}.publicKey=${updates.UPDATE_PUBLIC_KEY} -X ${pkg}.version=2`
  const result = spawnSync(
    'bash',
    [
      '-c',
      'source "$1" && [[ "$update_flags" == "$2" ]]',
      'bash',
      fileURLToPath(new URL('update.sh', import.meta.url)),
      expected,
    ],
    {
      env: { ...config, ...updates },
      encoding: 'utf8',
    },
  )
  if (result.error) throw result.error
  assert.equal(result.status, 0, result.stderr || '更新用のビルド引数が一致しません')
})

const protectedFeed = {
  ...config,
  ...updates,
  UPDATE_URL: config.DEFAULT_SIGNALING_URL + 'updates/',
  UPDATE_ACCESS: '1',
}

test('初期設定と同じホストの更新専用パスでAccessを有効にできる', () => {
  assert.equal(check(protectedFeed), 0)
})

test('別ホストではAccessを有効にできない', () => {
  assert.equal(check({ ...protectedFeed, UPDATE_URL: updates.UPDATE_URL }), 1)
})

test('同じホストでも別のパスにAccessを付けない', () => {
  assert.equal(check({ ...protectedFeed, UPDATE_URL: config.DEFAULT_SIGNALING_URL }), 1)
})

test('更新設定なしでAccessだけを指定できない', () => {
  assert.equal(check({ ...config, UPDATE_ACCESS: '1' }), 1)
})

test('Accessの指定ミスで認証なしの更新に戻らない', () => {
  assert.equal(check({ ...protectedFeed, UPDATE_ACCESS: 'true' }), 1)
})
