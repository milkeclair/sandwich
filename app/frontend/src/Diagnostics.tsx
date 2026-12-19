import { useState, useSyncExternalStore } from 'react'

import { copyText } from './clipboard'

type Entry = { level: '情報' | 'エラー'; text: string }
let enabled = false
let entries: Entry[] = []
const observers = new Set<() => void>()
function subscribe(fn: () => void) {
  observers.add(fn)
  return () => {
    observers.delete(fn)
  }
}
function update(next: Entry[]) {
  entries = next
  for (const fn of observers) fn()
}
export function record(message: string, severity?: Entry['level']) {
  if (!enabled) return
  const level =
    severity ?? (/失敗|できません|タイムアウト|権限|途切れ|拒否/.test(message) ? 'エラー' : '情報')
  const text = new Date().toLocaleTimeString() + ' ' + message.slice(0, 160)
  update([...entries.slice(-199), { level, text }])
}
export function Diagnostics({ className }: { className: string }) {
  const items = useSyncExternalStore(subscribe, () => entries)
  const [level, filter] = useState('')
  const [query, search] = useState('')
  const [notice, report] = useState('')
  const text = items
    .filter((row) => (!level || row.level === level) && row.text.includes(query))
    .map((row) => row.level + ' ' + row.text)
    .join('\n')
  async function copy() {
    try {
      await copyText(text)
      report('コピーしました')
    } catch {
      report('コピーできません')
    }
  }
  function save() {
    const link = document.createElement('a')
    link.href = URL.createObjectURL(new Blob([text], { type: 'text/plain' }))
    link.download = 'sandwich.log'
    link.click()
    setTimeout(() => URL.revokeObjectURL(link.href), 1000)
  }
  return (
    <details className={className}>
      <summary>診断ログ</summary>
      <section>
        <label>
          <input
            type="checkbox"
            onChange={(e) => {
              enabled = e.target.checked
            }}
          />
          この起動中に記録
        </label>
        <select aria-label="レベル" onChange={(e) => filter(e.target.value)}>
          <option value="">すべて</option>
          <option>エラー</option>
          <option>情報</option>
        </select>
        <input placeholder="ログを検索" onChange={(e) => search(e.target.value)} />
        <button type="button" disabled={!text} onClick={copy}>
          コピー
        </button>
        <button type="button" disabled={!text} onClick={save}>
          保存
        </button>
        <button
          type="button"
          onClick={() => {
            update([])
            report('')
          }}
        >
          クリア
        </button>
        <small>{notice}</small>
      </section>
      <pre>{text}</pre>
    </details>
  )
}
