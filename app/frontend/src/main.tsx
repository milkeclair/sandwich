import { flushSync } from 'react-dom'
import { createRoot } from 'react-dom/client'
import { App } from './App'
import { startApp } from './session.js'

export function local(token = '', platform = '') {
  if (window.top !== window) return
  const main = document.querySelector('main')
  if (!main) return
  const root = createRoot(main)
  flushSync(() => root.render(<App />))
  const listen = startApp(token, platform)
  if ('sandwichAndroid' in window) listen()
}
