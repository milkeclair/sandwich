// PionのAVC出力は各NALの直前に4バイトの長さを付ける。
export function inspect(data) {
  const view = new DataView(data.buffer, data.byteOffset, data.byteLength)
  let sps, pps
  let key = false
  for (let offset = 0; offset < data.length; ) {
    const size = view.getUint32(offset)
    offset += 4
    if (!size || size > data.length - offset) throw Error()
    const type = data[offset] & 31
    if (type === 5) key = true
    if (type === 7) sps = data.subarray(offset, offset + size)
    if (type === 8) pps = data.subarray(offset, offset + size)
    offset += size
  }
  if (!key || !sps || !pps) return { key }
  if (sps.length < 4 || sps.length > 65535 || pps.length > 65535) throw Error()
  // WebKitGTKのH.264パーサーが初期化時に要求するAVCDecoderConfigurationRecord。
  const description = new Uint8Array(11 + sps.length + pps.length)
  const header = new DataView(description.buffer)
  description.set([1, sps[1], sps[2], sps[3], 255, 225])
  header.setUint16(6, sps.length)
  description.set(sps, 8)
  description[8 + sps.length] = 1
  header.setUint16(9 + sps.length, pps.length)
  description.set(pps, 11 + sps.length)
  return { key, description }
}
