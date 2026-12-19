// @vitest-environment jsdom
import { act, cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { clipboard } from './clipboard'
import { Diagnostics, record } from './Diagnostics'

function log() {
  return document.querySelector('pre')?.textContent
}

beforeEach(() => {
  render(<Diagnostics className="test" />)
  fireEvent.click(screen.getByText('診断ログ'))
  fireEvent.click(screen.getByRole('checkbox'))
})
afterEach(() => {
  fireEvent.click(screen.getByRole('button', { name: 'クリア' }))
  fireEvent.click(screen.getByRole('checkbox'))
  clipboard()
  cleanup()
  vi.useRealTimers()
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

describe('診断ログ', () => {
  it('レベルと検索条件の両方に一致する内容を表示する', () => {
    act(() => {
      record('接続を開始')
      record('接続に失敗')
      record('権限がありません')
    })
    fireEvent.change(screen.getByRole('combobox'), { target: { value: 'エラー' } })
    fireEvent.change(screen.getByPlaceholderText('ログを検索'), { target: { value: '接続' } })
    expect(log()).toMatch(/^エラー .* 接続に失敗$/)
  })
  it('201件目が届くと最も古い1件を破棄する', () => {
    act(() => {
      record('先頭')
      for (let i = 0; i < 200; i++) record('操作中')
    })
    expect(
      log()
        ?.split('\n')
        .filter((line) => line.endsWith('操作中')).length,
    ).toBe(200)
    expect(log()).not.toContain('先頭')
  })
  it('検索欄で隠れた内容もクリアする', () => {
    act(() => record('受付中'))
    const input = screen.getByPlaceholderText('ログを検索')
    fireEvent.change(input, { target: { value: '失敗' } })
    fireEvent.click(screen.getByRole('button', { name: 'クリア' }))
    fireEvent.change(input, { target: { value: '' } })
    expect(log()).toBe('')
  })
  it('クリップボードがない環境でコピーできないことを表示する', () => {
    vi.stubGlobal('navigator', {})
    act(() => record('接続中'))
    fireEvent.click(screen.getByRole('button', { name: 'コピー' }))
    expect(screen.getByText('コピーできません')).toBeDefined()
  })
  it('表示中の内容だけをコピーする', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined)
    vi.stubGlobal('navigator', { clipboard: { writeText } })
    act(() => {
      record('受付中')
      record('接続失敗')
    })
    fireEvent.change(screen.getByRole('combobox'), { target: { value: '情報' } })
    fireEvent.click(screen.getByRole('button', { name: 'コピー' }))
    await screen.findByText('コピーしました')
    expect(writeText).toHaveBeenCalledWith(log())
  })
  it('デスクトップでは絞り込んだログをOSに渡して成功を待つ', async () => {
    const postMessage = vi.fn()
    clipboard({ postMessage })
    act(() => {
      record('受付中')
      record('接続失敗')
    })
    fireEvent.change(screen.getByRole('combobox'), { target: { value: 'エラー' } })
    fireEvent.click(screen.getByRole('button', { name: 'コピー' }))
    const request = JSON.parse(postMessage.mock.calls[0][0].slice('sandwich:copy:'.length))
    expect(request.text).toBe(log())
    expect(screen.queryByText('コピーしました')).toBeNull()
    window.copyReply?.(request.seq, true)
    await screen.findByText('コピーしました')
  })
  it('OSが書き込みを拒否した場合は失敗を表示する', async () => {
    clipboard({
      postMessage(message) {
        const request = JSON.parse(message.slice('sandwich:copy:'.length))
        window.copyReply?.(request.seq, false)
      },
    })
    act(() => record('受付中'))
    fireEvent.click(screen.getByRole('button', { name: 'コピー' }))
    await screen.findByText('コピーできません')
  })
  it('保存ボタンを押すと表示内容だけをファイルにする', async () => {
    vi.useFakeTimers()
    const create = vi.fn().mockReturnValue('blob:test')
    vi.stubGlobal('URL', { createObjectURL: create, revokeObjectURL: vi.fn() })
    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})
    act(() => {
      record('受付中')
      record('接続失敗')
    })
    fireEvent.change(screen.getByRole('combobox'), { target: { value: 'エラー' } })
    fireEvent.click(screen.getByRole('button', { name: '保存' }))
    vi.runAllTimers()
    expect(await create.mock.calls[0][0].text()).toBe(log())
  })
})
