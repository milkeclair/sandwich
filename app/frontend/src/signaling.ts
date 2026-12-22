type Event = { ID: string; Kind: string; Data: string }
type Bridge = { postMessage: (raw: string) => void }
declare global {
  interface Window {
    signalReply?: (event: Event) => void
  }
}
export function identifier() {
  const bytes = crypto.getRandomValues(new Uint8Array(16))
  bytes[6] = (bytes[6] & 15) | 64
  bytes[8] = (bytes[8] & 63) | 128
  return Array.from(
    bytes,
    (b, i) => ([4, 6, 8, 10].includes(i) ? '-' : '') + b.toString(16).padStart(2, '0'),
  ).join('')
}
export function connect(
  bridge: Bridge,
  path: string,
  login: () => void,
  verify = false,
  name = '',
  expected?: { id: string; key: string; binding?: string },
  local?: string,
  desktopOnly = false,
) {
  const ID = identifier()
  const post = (Action: string, Data = '') =>
    bridge.postMessage(
      'sandwich:signal:' +
        JSON.stringify({
          ID,
          Action,
          Path: path,
          Data,
          Local: Action === 'connect' ? local : undefined,
          DesktopOnly: Action === 'connect' && desktopOnly ? true : undefined,
          Expected: Action === 'connect' ? expected : undefined,
          Name: Action === 'connect' ? name : undefined,
        }),
    )
  function online() {
    if (window.signalReply === receive) post('online')
  }
  const socket = {
    onstarting: undefined as ((local: string) => void) | undefined,
    onhost: undefined as ((data: string) => void) | undefined,
    onretry: undefined as ((seconds: number) => void) | undefined,
    onopen: undefined as (() => void) | undefined,
    onmessage: undefined as ((message: { data: string }) => void) | undefined,
    onclose: undefined as ((event: { reason: string }) => void) | undefined,
    send: (data: string) => post('send', data),
    close() {
      window.removeEventListener('online', online)
      if (window.signalReply === receive) delete window.signalReply
      post('close')
    },
  }
  function receive(event: Event) {
    if (event.ID !== ID) return
    window.removeEventListener('online', online)
    switch (event.Kind) {
      case 'login':
        login()
        break
      case 'retry':
        window.addEventListener('online', online, { once: true })
        socket.onretry?.(Number(event.Data))
        break
      case 'open':
        socket.onopen?.()
        break
      case 'starting':
        socket.onstarting?.(event.Data)
        break
      case 'host':
        socket.onhost?.(event.Data)
        break
      case 'message':
        socket.onmessage?.({ data: event.Data })
        break
      case 'close':
        socket.onclose?.({ reason: event.Data })
        break
    }
  }
  window.signalReply = receive
  post('connect', verify ? 'verify' : '')
  return socket
}
