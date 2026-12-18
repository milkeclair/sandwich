import { inspect } from './avc.mjs'
import { Frames } from './frames.mjs'
import { identifier } from './signaling'

type Reply = {
  request?: number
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

export function linuxViewer(sdp: string, receiver: Receiver) {
  const id = identifier()
  let closed = false
  function post(kind: string, value = '', request?: number) {
    if (!closed) receiver.post('sandwich:viewer:' + JSON.stringify({ id, kind, value, request }))
  }
  const channel: Channel = {
    readyState: 'connecting',
    bufferedAmount: 0,
    send: (raw) => post('input', raw),
  }
  let decoder: VideoDecoder | undefined
  let frames = new Frames()
  let generation = 0
  let request = 0
  let finishStats: ((report: Map<string, unknown>) => void) | undefined
  let screen = 0
  let mime = ''
  let pending = 0
  let latest: { frame: VideoFrame; elapsed: number } | undefined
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
    latest?.frame.close()
    latest = undefined
    if (decoder && decoder.state !== 'closed') decoder.close()
    decoder = undefined
    frames = new Frames()
    acknowledge()
  }
  function paint() {
    animation = 0
    if (!latest) return
    const { frame, elapsed } = latest
    latest = undefined
    animation = requestAnimationFrame(paint)
    try {
      const received = frames.draw(frame.timestamp)
      if (received) receiver.draw(frame, screen, generation, elapsed, received)
    } finally {
      frame.close()
    }
  }
  function decode(msg: Reply) {
    if (msg.screen !== screen || msg.codec !== mime || !generation) return
    const data = Uint8Array.from(atob(msg.value), (v) => v.charCodeAt(0))
    const { key, description } =
      mime === 'video/H264'
        ? inspect(data)
        : {
            key:
              mime === 'video/VP9'
                ? (data[0] & 0xfc) === 0x80 &&
                  data[1] === 0x49 &&
                  data[2] === 0x83 &&
                  data[3] === 0x42
                : (data[0] & 1) === 0,
            description: undefined,
          }
    if (!decoder) {
      if (!key || (mime === 'video/H264' && !description)) return
      const instance: VideoDecoder = new VideoDecoder({
        output(frame) {
          if (closed || decoder !== instance) {
            frame.close()
            return
          }
          latest?.frame.close()
          latest = { frame, elapsed: Math.max(0, performance.now() - frame.timestamp / 1000) }
          if (!animation) paint()
        },
        error() {
          if (!closed && decoder === instance)
            receiver.end('Linuxで映像を復号できません。GStreamerのデコーダーを確認してください。')
        },
      })
      instance.ondequeue = acknowledge
      decoder = instance
      instance.configure({
        codec:
          mime === 'video/VP9' ? 'vp09.00.41.08' : mime === 'video/VP8' ? 'vp8' : 'avc1.42E01F',
        description,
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
      !['H.264', 'VP8', 'VP9'].includes(meta.codec)
    )
      throw Error()
    if (meta.generation < generation) return
    const codec = meta.codec === 'H.264' ? 'video/H264' : 'video/' + meta.codec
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
          if (msg.request === request) finishStats?.(new Map([['pair', JSON.parse(msg.value)]]))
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
      finishStats?.(new Map())
      channel.readyState = 'closed'
      delete window.viewerReply
      reset()
    },
    getStats() {
      finishStats?.(new Map())
      return new Promise<Map<string, unknown>>((resolve) => {
        if (closed) return resolve(new Map())
        const timer = setTimeout(() => finishStats?.(new Map()), 1000)
        finishStats = (report) => {
          clearTimeout(timer)
          finishStats = undefined
          resolve(report)
        }
        post('stats', '', ++request)
      })
    },
  }
}
