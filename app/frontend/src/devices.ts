type Device = { id: string; key: string; binding?: string }
type Video = { resolution: string; fps: number }
type Response = {
  video?: Video
  commitment?: string
  retry?: { attempt: number; limit: number; seconds: number }
  ready?: boolean
  seq: number
  failed: boolean
  owned?: (Device & { name: string; seen: number; generation?: string; receiver?: boolean })[]
  self: Device
  devices: (Device & { automatic: boolean; recovery?: boolean })[]
  automatic: boolean
  signature: string
  known: boolean
}
type Bridge = { postMessage: (raw: string) => void }
declare global {
  interface Window {
    deviceReply?: (reply: Response | null) => void
  }
}
export function devices(bridge: Bridge) {
  let writing: Promise<Response> | undefined
  let sequence = 0
  const pending = new Map<number, (reply: Response | null) => void>()
  window.deviceReply = (reply) => {
    if (reply) pending.get(reply.seq)?.(reply)
  }
  return (
    action:
      | 'recovery-list'
      | 'recovery-save'
      | 'enroll'
      | 'enroll-host'
      | 'enable-host'
      | 'disable-host'
      | 'owned'
      | 'disable'
      | 'matched'
      | 'invite'
      | 'consent'
      | 'discard'
      | 'seal'
      | 'verify'
      | 'list'
      | 'begin'
      | 'retry'
      | 'sign'
      | 'known'
      | 'register'
      | 'video'
      | 'revoke'
      | 'auto'
      | 'confirm',
    device?: Device | { self: Device; selected: Device[] },
    challenge?: string,
    description?: { type: string; local: string; remote: string; sdp: string; signature?: string },
    exchange?: {
      local: string
      reason?: string
    },
    video?: Video,
  ) => {
    const send = () =>
      new Promise<Response>((resolve, reject) => {
        const seq = ++sequence
        const expire = setTimeout(
          () => {
            pending.delete(seq)
            reject(Error())
          },
          action === 'list' || action === 'begin' ? 180000 : 20000,
        )
        pending.set(seq, (reply) => {
          clearTimeout(expire)
          pending.delete(seq)
          if (!reply || reply.failed) reject(Error())
          else resolve(reply)
        })
        bridge.postMessage(
          (action === 'recovery-list' || action === 'recovery-save'
            ? 'sandwich:recovery:'
            : action === 'owned' ||
                action === 'disable' ||
                action === 'enable-host' ||
                action === 'disable-host' ||
                action === 'enroll' ||
                action === 'enroll-host'
              ? 'sandwich:directory:'
              : 'sandwich:devices:') +
            JSON.stringify({ action, seq, device, challenge, description, exchange, video }),
        )
      })

    if (action === 'sign' || action === 'seal' || action === 'verify') return send()
    const result = writing ? writing.then(send, send) : send()
    if (action !== 'known' && action !== 'list') writing = result
    return result
  }
}
