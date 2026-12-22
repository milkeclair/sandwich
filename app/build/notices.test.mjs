import assert from 'node:assert/strict'
import { execFileSync } from 'node:child_process'
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { test } from 'node:test'
import { fileURLToPath } from 'node:url'

const app = fileURLToPath(new URL('../', import.meta.url))

function generate(t, target, tag) {
  const dir = mkdtempSync(join(tmpdir(), 'sandwich-notices-'))
  t.after(() => rmSync(dir, { recursive: true, force: true }))
  // 別のOSの依存で通ってしまわないよう、検査対象のビルドだけに依存を残す。
  const source = join(dir, 'rdp.go')
  writeFileSync(source, `//go:build ${tag}\n\npackage main\n// #cgo pkg-config: freerdp3\nimport "C"\n`)
  const overlay = join(dir, 'overlay.json')
  const replace = {
    [join(app, 'internal/transport/rdp/client.go')]: '',
    [join(app, `notice_${target}.go`)]: source,
  }
  writeFileSync(overlay, JSON.stringify({ Replace: replace }))
  const path = join(dir, 'notices.txt')
  execFileSync(process.execPath, ['build/notices.mjs', path], {
    cwd: app,
    // macOSでは一時フォルダの別名がPWDに残ると、Goが実パスのoverlayを見落とす。
    env: { ...process.env, PWD: app, GOFLAGS: `"-overlay=${overlay}"` },
  })
  return readFileSync(path, 'utf8')
}

test('AndroidだけがFreeRDPを利用する場合も共通の通知に原文を一度だけ含める', (t) => {
  const output = generate(t, 'android', 'production && freerdp')
  const notice = readFileSync(join(app, 'build/licenses/rdp.txt'), 'utf8')
  const apache = readFileSync(join(app, 'build/licenses/Apache-2.0.txt'), 'utf8')
  assert.equal(output.split(`${notice}\n${apache}`).length - 1, 1)
})

test('Macだけが復旧接続を使う構成でもFreeRDPの通知を含める', (t) => {
  const text = generate(t, 'darwin', 'production && freerdp')
  const notice = readFileSync(join(app, 'build/licenses/rdp.txt'), 'utf8')
  assert.equal(text.split(notice).length - 1, 1)
})

test('Linuxだけが復旧接続を使う構成でもFreeRDPの通知を含める', (t) => {
  const text = generate(t, 'linux', '!android && production && freerdp')
  const notice = readFileSync(join(app, 'build/licenses/rdp.txt'), 'utf8')
  assert.equal(text.split(notice).length - 1, 1)
})

test('Windowsだけが復旧接続を使う構成でもFreeRDPの通知を含める', (t) => {
  const text = generate(t, 'windows', 'production && freerdp')
  const notice = readFileSync(join(app, 'build/licenses/rdp.txt'), 'utf8')
  assert.equal(text.split(notice).length - 1, 1)
})

test('通常ビルドで複数のOSが使うFreeRDPの通知を一度だけ含める', (t) => {
  const dir = mkdtempSync(join(tmpdir(), 'sandwich-mac-'))
  t.after(() => rmSync(dir, { recursive: true, force: true }))
  const path = join(dir, 'notices.txt')
  execFileSync(process.execPath, ['build/notices.mjs', path], { cwd: app })
  const text = readFileSync(path, 'utf8')
  const notice = readFileSync(join(app, 'build/licenses/rdp.txt'), 'utf8')
  assert.equal(text.split(notice).length - 1, 1)
})
