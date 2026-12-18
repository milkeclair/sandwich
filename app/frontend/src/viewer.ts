import { Frames } from './frames.mjs'
import { identifier } from './signaling'

type Reply = {
  id: string
  kind: string
  screen: number
  codec: string
  value: string
}
type Receiver = {
  post: (message: string) => void
  sign: (sdp: string) => Promise<void>
  open: (channel: Channel) => void
  draw: (
    frame: VideoFrame,
    screen: number,
    generation: number,
    elapsed: number,
    received: number,
  ) => void
  end: (message: string) => void
}
type Channel = {
  readyState: string
  bufferedAmount: number
  send: (raw: string) => void
  onmessage?: (event: { data: string }) => void
}
declare global {
  interface Window {
    viewerReply?: (reply: Reply) => void
  }
}

function keyframe(data: Uint8Array, codec: string) {
  if (codec === 'video/VP8') return (data[0] & 1) === 0
  for (let i = 2; i + 1 < data.length; i++) {
    if (data[i] === 1 && data[i - 1] === 0 && data[i - 2] === 0 && (data[i + 1] & 31) === 5)
      return true
  }
  return false
}

export function linuxViewer(sdp: string, receiver: Receiver) {
  const id = identifier()
  let closed = false
  function post(kind: string, value = '') {
    if (!closed) receiver.post('sandwich:viewer:' + JSON.stringify({ id, kind, value }))
  }
  const channel: Channel = {
    readyState: 'connecting',
    bufferedAmount: 0,
    send: (raw) => post('input', raw),
  }
  let decoder: VideoDecoder | undefined
  let frames = new Frames()
  let generation = 0
  let stats: Map<string, unknown> = new Map()
  let screen = 0
  let mime = ''
  let pending = 0
  let latest: VideoFrame | undefined
  let animation = 0
  function acknowledge() {
    // 復号器が実際に取り出した分だけ、Go 側に次の映像を要求する。
    const queued = decoder?.decodeQueueSize ?? 0
    while (pending > queued) {
      pending--
      post('painted')
    }
  }
  function reset() {
    cancelAnimationFrame(animation)
    animation = 0
    latest?.close()
    latest = undefined
    if (decoder && decoder.state !== 'closed') decoder.close()
    decoder = undefined
    frames = new Frames()
    acknowledge()
  }
  function paint() {
    animation = 0
    const frame = latest
    latest = undefined
    if (!frame) return
    try {
      const received = frames.draw(frame.timestamp)
      if (received)
        receiver.draw(
          frame,
          screen,
          generation,
          performance.now() - frame.timestamp / 1000,
          received,
        )
    } finally {
      frame.close()
    }
  }
  function decode(msg: Reply) {
    if (msg.screen !== screen || msg.codec !== mime || !generation) return
    const data = Uint8Array.from(atob(msg.value), (v) => v.charCodeAt(0))
    const key = keyframe(data, mime)
    if (!decoder) {
      if (!key) return
      const instance: VideoDecoder = new VideoDecoder({
        output(frame) {
          if (closed || decoder !== instance) {
            frame.close()
            return
          }
          latest?.close()
          latest = frame
          if (!animation) animation = requestAnimationFrame(paint)
        },
        error() {
          if (!closed && decoder === instance)
            receiver.end('Linuxで映像を復号できません。GStreamerのデコーダーを確認してください。')
        },
      })
      instance.ondequeue = acknowledge
      decoder = instance
      instance.configure({
        codec: mime === 'video/VP8' ? 'vp8' : 'avc1.42E01F',
        optimizeForLatency: true,
      })
    }

    decoder.decode(
      new EncodedVideoChunk({
        type: key ? 'key' : 'delta',
        timestamp: frames.receive(performance.now()),
        data,
      }),
    )
  }
  function header(raw: string) {
    const meta = JSON.parse(raw)
    if (
      meta.video !== 1 ||
      !Number.isSafeInteger(meta.generation) ||
      meta.generation < 1 ||
      !Number.isInteger(meta.count) ||
      meta.count > 64 ||
      !Number.isInteger(meta.screen) ||
      meta.screen < 0 ||
      meta.screen >= meta.count ||
      !['H.264', 'VP8'].includes(meta.codec)
    )
      throw Error()
    if (meta.generation < generation) return
    const codec = meta.codec === 'VP8' ? 'video/VP8' : 'video/H264'
    if (generation === meta.generation) {
      if (screen !== meta.screen || mime !== codec) throw Error()
    } else {
      reset()
      generation = meta.generation
      screen = meta.screen
      mime = codec
    }
    channel.onmessage?.({ data: raw })
  }
  window.viewerReply = (msg) => {
    if (msg.id !== id || closed) return
    try {
      switch (msg.kind) {
        case 'answer':
          receiver.sign(msg.value).catch(() => {
            if (!closed) receiver.end('接続情報に署名できません。')
          })
          break
        case 'open':
          channel.readyState = 'open'
          receiver.open(channel)
          break
        case 'header':
          header(msg.value)
          break
        case 'frame':
          pending++
          decode(msg)
          acknowledge()
          break
        case 'stats':
          stats = new Map([['pair', JSON.parse(msg.value)]])
          break
        case 'end':
          receiver.end(msg.value)
          break
      }
    } catch {
      receiver.end('Linuxの映像受信に失敗しました。')
    }
  }
  post('offer', sdp)
  return {
    close() {
      post('stop')
      closed = true
      channel.readyState = 'closed'
      delete window.viewerReply
      reset()
    },
    async getStats() {
      post('stats')
      return stats
    },
  }
}
