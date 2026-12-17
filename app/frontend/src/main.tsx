import { flushSync } from 'react-dom'
import { createRoot } from 'react-dom/client'
import { App } from './App'
import { startApp } from './session.js'

export function mount(endpoint: string, html: string, token = '') {
  if (window.top !== window || location.href !== endpoint) return
  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', () => mount(endpoint, html, token), {
      once: true,
    })
    return
  }
  if (document.body.textContent.trim() !== 'sandwich') return
  const page = new DOMParser().parseFromString(html, 'text/html')
  document.documentElement.replaceWith(page.documentElement)
  const main = document.querySelector('main')
  if (!main) return
  const root = createRoot(main)
  flushSync(() => root.render(<App />))
  startApp(token)
}
