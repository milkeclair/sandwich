import { DurableObject } from 'cloudflare:workers'
import { allowed } from './access'
import { Registration } from './registration'
import { download } from './updates'

interface Env {
  UPDATES?: Fetcher
  EMAIL: string
  ATTEMPTS: RateLimit
  ROOMS: DurableObjectNamespace<Room>
}

export default {
  async fetch(request, env, ctx) {
    const identity = await ctx.access?.getIdentity()
    if (!identity?.email || !allowed(env.EMAIL, identity.email)) {
      return new Response('Forbidden', { status: 403 })
    }
    const url = new URL(request.url)
    if (url.pathname.startsWith('/updates/')) return download(request, env.UPDATES)
    if (url.pathname === '/') {
      return new Response('sandwich', {
        headers: {
          'Content-Type': 'text/plain;charset=utf-8',
          'Cache-Control': 'no-store',
          'Content-Security-Policy':
            "default-src 'none'; connect-src 'self' " +
            url.origin.replace(/^http/, 'ws') +
            "; style-src 'unsafe-inline'; media-src blob:; frame-ancestors 'none'; base-uri 'none'",
          'Permissions-Policy': 'camera=(), microphone=(), display-capture=(self)',
          'Referrer-Policy': 'no-referrer',
        },
      })
    }
    const paired =
      /^\/v2\/(host|viewer)\/([ABCDEFGHJKMNPQRT]{4}(?:-[ABCDEFGHJKMNPQRT]{4}){2})$/.exec(
        url.pathname,
      )
    if (
      paired &&
      request.headers.get('Origin') === url.origin &&
      request.headers.get('Upgrade')?.toLowerCase() === 'websocket'
    ) {
      const result = await env.ATTEMPTS.limit({ key: identity.email })
      if (!result.success) return new Response(null, { status: 429 })
      const forwarded = new Request(request)
      forwarded.headers.set('X-Verified-Email', identity.email)
      return env.ROOMS.getByName('v2:' + paired[2]).fetch(forwarded)
    }
    return new Response(null, { status: 404 })
  },
} satisfies ExportedHandler<Env>

export class Room extends DurableObject<Env> {
  private registration = new Registration(this.ctx)
  webSocketMessage(ws: WebSocket, raw: string | ArrayBuffer) {
    return this.registration.message(ws, raw)
  }
  webSocketClose(ws: WebSocket) {
    this.registration.end(ws)
  }
  webSocketError(ws: WebSocket) {
    this.registration.end(ws)
  }
  alarm() {
    this.registration.alarm()
  }
  fetch(request: Request) {
    return this.registration.connect(request)
  }
}
