import assert from 'node:assert/strict'
import { execFileSync } from 'node:child_process'
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { test } from 'node:test'
import { fileURLToPath } from 'node:url'

const app = fileURLToPath(new URL('../', import.meta.url))

test('AndroidだけがFreeRDPを利用する場合も共通の通知に原文を一度だけ含める', (t) => {
  const dir = mkdtempSync(join(tmpdir(), 'sandwich-notices-'))
  t.after(() => rmSync(dir, { recursive: true, force: true }))
  // go list だけでネイティブ依存を検出できることを、配布用ライブラリの導入前にも検査する。
  const source = join(dir, 'rdp.go')
  writeFileSync(source, 'package main\n// #cgo pkg-config: freerdp3\nimport "C"\n')
  const overlay = join(dir, 'overlay.json')
  writeFileSync(overlay, JSON.stringify({ Replace: { [join(app, 'notice_android.go')]: source } }))
  const path = join(dir, 'notices.txt')
  execFileSync(process.execPath, ['build/notices.mjs', path], {
    cwd: app,
    // macOSでは一時フォルダの別名がPWDに残ると、Goが実パスのoverlayを見落とす。
    env: { ...process.env, PWD: app, GOFLAGS: `"-overlay=${overlay}"` },
  })
  const output = readFileSync(path, 'utf8')
  const notice = readFileSync(join(app, 'build/licenses/rdp.txt'), 'utf8')
  const apache = readFileSync(join(app, 'build/licenses/Apache-2.0.txt'), 'utf8')
  assert.equal(output.split(`${notice}\n${apache}`).length - 1, 1)
})

test('Macの復旧用タグで実際のGo依存に含まれるFreeRDPを通知する', (t) => {
  const dir = mkdtempSync(join(tmpdir(), 'sandwich-mac-'))
  t.after(() => rmSync(dir, { recursive: true, force: true }))
  const path = join(dir, 'notices.txt')
  execFileSync(process.execPath, ['build/notices.mjs', path, '--mac-rdp'], { cwd: app })
  const text = readFileSync(path, 'utf8')
  const notice = readFileSync(join(app, 'build/licenses/rdp.txt'), 'utf8')
  assert.equal(text.split(notice).length - 1, 1)
})
