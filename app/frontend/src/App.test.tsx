// @vitest-environment jsdom
import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it } from 'vitest'
import { App } from './App'
import { startApp } from './session.js'

afterEach(cleanup)

describe('端末への接続', () => {
  it('端末IDの桁数が足りないときは入力方法を示す', async () => {
    const user = userEvent.setup()
    render(<App />)
    startApp('', 'linux')

    await user.type(screen.getByRole('textbox', { name: '相手のPCを操作する' }), '123 456')
    await user.click(screen.getByRole('button', { name: '接続を要求' }))

    expect(screen.getByRole('status').textContent).toBe('9桁の端末 ID を入力してください。')
  })

  it('着信前は操作を許可するボタンを表示しない', () => {
    render(<App />)

    expect(screen.queryByRole('button', { name: '許可して登録' })).toBeNull()
  })

  it('起動直後は診断ログの記録がオフになっている', async () => {
    const user = userEvent.setup()
    render(<App />)

    await user.click(screen.getByText('診断ログ'))

    expect(screen.getByRole('checkbox', { name: 'この起動中に記録' })).toHaveProperty(
      'checked',
      false,
    )
  })
})
