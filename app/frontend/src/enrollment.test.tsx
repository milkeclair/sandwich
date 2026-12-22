// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, expect, it, vi } from 'vitest'
import { App } from './App'
import { bindDevices } from './session/devices.js'

afterEach(() => {
  cleanup()
  delete window.signalReply
  delete window.deviceReply
  vi.unstubAllGlobals()
})

it('スクリプトが生成したクリックでは端末登録を依頼しない', async () => {
  const request = vi.fn()
  render(<App />)
  const home = document.querySelector('#home')
  bindDevices(
    { enrollment: 'host' },
    { home, request, bridge: null, connect: vi.fn(), finish: vi.fn() },
  )
  const button = screen.getByText('この端末を登録')
  button.hidden = false
  fireEvent.click(button)
  expect(request).not.toHaveBeenCalled()
})
const enrolled = async () => ({ self: { id: 'ABCD-EFGH-JKMN' } })

function setup(role: 'host' | 'viewer', request = enrolled) {
  render(<App />)
  const connect = vi.fn()
  const home = document.querySelector('#home')
  bindDevices({ enrollment: role }, { home, request, bridge: null, connect, finish: vi.fn() })
  const button = screen.getByText('この端末を登録')
  button.hidden = false
  return {
    connect,
    submit: () => button.onclick?.call(button, { isTrusted: true } as PointerEvent),
  }
}
it('受信の初回登録に成功したら受付を再開する', async () => {
  const { connect, submit } = setup('host')
  await submit()
  expect(connect).toHaveBeenCalledWith('host')
})
it('操作側の登録時は意図しない受信を始めない', async () => {
  const { connect, submit } = setup('viewer')
  await submit()
  expect(connect).not.toHaveBeenCalled()
})
it('登録に失敗した場合は受付開始を保留する', async () => {
  const { connect, submit } = setup('host', async () => {
    throw Error()
  })
  await submit()
  expect(connect).not.toHaveBeenCalled()
})

it('再登録した操作側では新しい端末IDを表示する', async () => {
  const { submit } = setup('viewer')
  await submit()
  expect(document.querySelector('#self')?.textContent).toBe('この端末 ABCD-EFGH-JKMN')
})

it('登録結果が不明なときは再接続前に同じ登録を再送できない', async () => {
  const request = vi.fn(async () => {
    throw Error()
  })
  const { submit } = setup('viewer', request)
  await submit()
  await submit()
  expect(request).toHaveBeenCalledTimes(1)
})

it('受信の登録では受信用の署名を依頼する', async () => {
  const request = vi.fn(enrolled)
  const { submit } = setup('host', request)
  await submit()
  expect(request).toHaveBeenCalledWith('enroll-host', undefined)
})

it('操作側の登録では受信用の署名を依頼しない', async () => {
  const request = vi.fn(enrolled)
  const { submit } = setup('viewer', request)
  await submit()
  expect(request).toHaveBeenCalledWith('enroll', undefined)
})

it('自分の端末では受信用に登録した端末を識別できる', async () => {
  render(<App />)
  const home = document.querySelector('#home')
  const self = { id: 'ABCD-EFGH-JKMN', key: 'key' }
  const request = async () => ({
    self,
    owned: [{ ...self, name: 'PC', seen: 0, receiver: true }],
  })
  bindDevices({}, { home, request, bridge: null, connect: vi.fn(), finish: vi.fn() })
  fireEvent.click(screen.getByText('自分の端末'))
  expect(await screen.findByText(/受信登録済み/)).toBeTruthy()
})
