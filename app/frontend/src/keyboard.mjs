// WindowsのWebView2では、英数字を押しても物理キーのcodeが空になることがある。
export function keyCode({ code, key, isComposing }) {
  if (code !== '' || isComposing) return code
  if (/^[a-zA-Z]$/.test(key)) return `Key${key.toUpperCase()}`
  if (/^[0-9]$/.test(key)) return `Digit${key}`
  return ''
}
