import { z } from 'zod'
import { encoded } from './negotiation'
export const proof = z.object({
  type: z.literal('proof'),
  viewerRevocation: z.boolean().optional(),
  lease: z.boolean().optional(),
  commitment: encoded.optional(),
  nonce: z.uuid(),
  name: z
    .string()
    .max(32)
    .regex(/^[^\p{Cc}\p{Cf}]*$/u)
    .optional(),
  key: z.string().regex(/^[A-Za-z0-9_-]{43}$/),
  signature: z.string().regex(/^[A-Za-z0-9_-]{86}$/),
})
export function deviceID(hash: ArrayBuffer) {
  const alphabet = 'ABCDEFGHJKMNPQRT'
  const letters = Array.from(new Uint8Array(hash, 0, 6), (b) => alphabet[b >> 4] + alphabet[b & 15])
  return [letters.slice(0, 2), letters.slice(2, 4), letters.slice(4)]
    .map((part) => part.join(''))
    .join('-')
}
