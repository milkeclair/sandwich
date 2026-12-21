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
function setup(role: 'host' | 'viewer', request: () => Promise<void>) {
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
  const { connect, submit } = setup('host', async () => {})
  await submit()
  expect(connect).toHaveBeenCalledWith('host')
})
it('操作側の登録時は意図しない受信を始めない', async () => {
  const { connect, submit } = setup('viewer', async () => {})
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
