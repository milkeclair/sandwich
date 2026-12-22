// @vitest-environment jsdom
import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, expect, it, vi } from 'vitest'
import { App } from './App'
import { messages } from './session/messages'
import { socket } from './session/socket'

const device = { id: 'ABCD-EFGH-JKMN', key: 'key', binding: 'a'.repeat(64) }

afterEach(() => {
  cleanup()
  delete window.signalReply
})

function viewer(resume = false) {
  render(<App />)
  const state = {}
  const request = vi.fn().mockResolvedValue({ signature: 'signed' })
  const finish = vi.fn()
  const tray = vi.fn()
  const listen = messages(state, {
    updates: document.querySelector('#updates'),
    platform: 'windows',
    request,
    tray,
    finish,
    approve: vi.fn(),
    prepare: vi.fn(),
    prepareLinux: vi.fn(),
    send: vi.fn(),
  })
  const sent: string[] = []
  let id = ''
  let expected: typeof device | undefined
  let local = ''
  const bridge = {
    postMessage(raw: string) {
      const data = JSON.parse(raw.slice('sandwich:signal:'.length))
      if (data.Action === 'connect') {
        id = data.ID
        expected = data.Expected
        local = data.Local
      } else if (data.Action === 'send') sent.push(JSON.parse(data.Data).type)
    },
  }
  const start = socket(state, { bridge, tray, retry: vi.fn(), finish, listen, waitOnline: vi.fn() })
  start('viewer', device.id, resume ? { device } : undefined)
  function decision(compare: boolean) {
    const data = { type: 'hostKey', device, nonce: 'remote', compare, code: '123 456 789' }
    window.signalReply?.({ ID: id, Kind: 'message', Data: JSON.stringify(data) })
  }
  return { request, decision, expected, sent, local }
}

it('初回はGoの照合結果を表示し、本人が確認するまで応答しない', () => {
  const { decision, sent } = viewer()
  decision(true)
  expect(screen.getByText('123 456 789')).toBeTruthy()
  expect(sent).toEqual([])
})

it('再接続では登録世代を含めてGoに照合を依頼する', () => {
  expect(viewer(true).expected).toEqual(device)
})

it('登録済み同士なら同じ発信の確認だけを送り、鍵は再送しない', async () => {
  const { decision, request, sent, local } = viewer(true)
  decision(false)
  await Promise.resolve()
  expect(request).toHaveBeenCalledWith('matched', device, undefined, undefined, { local })
  expect(sent).toEqual(['checked'])
})
