export type Reply = {
  request?: number
  id: string
  kind: string
  screen: number
  codec: string
  value: string
}
export type Receiver = {
  post: (message: string) => void
  sign: (sdp: string) => Promise<void>
  audio: (packet: ArrayBuffer) => void
  open: (channel: Channel) => void
  draw: (
    frame: VideoFrame,
    screen: number,
    generation: number,
    elapsed: number,
    received: number,
  ) => void
  end: (message: string, kind?: 'lost' | 'end') => void
}
export type Channel = {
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
