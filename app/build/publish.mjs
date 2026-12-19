import { createHash, createPrivateKey, sign } from 'node:crypto'
import { readFileSync, writeFileSync, mkdirSync } from 'node:fs'
import { join } from 'node:path'

const [, , target, file, out] = process.argv
const { UPDATE_BUILD, UPDATE_PUBLIC_KEY, UPDATE_SIGNING_FILE } = process.env
if (!/^(darwin-(arm64|amd64)|windows-(arm64|amd64)|linux-amd64|android-arm64)$/.test(target)) throw Error('対象OSとCPUを確認してください')
if (!/^[1-9]\d{0,9}$/.test(UPDATE_BUILD) || Number(UPDATE_BUILD)>2100000000) throw Error('版番号を確認してください')
const key = createPrivateKey(readFileSync(UPDATE_SIGNING_FILE))
if (key.asymmetricKeyType !== 'ed25519' || Buffer.from(key.export({format:'jwk'}).x,'base64url').toString('hex') !== UPDATE_PUBLIC_KEY) throw Error('署名鍵が一致しません')
const data = readFileSync(file)
if (!data.length || data.length > 256*1024*1024) throw Error('配布物のサイズを確認してください')
const digest = createHash('sha256').update(data).digest('hex')
const body = `sandwich-v1 ${target} ${UPDATE_BUILD} ${digest}`
const signature = sign(null, Buffer.from(body), key).toString('hex')
mkdirSync(out, {recursive:true})
writeFileSync(join(out, target+'.bin'), data)
writeFileSync(join(out, target+'.txt'), body+'\n'+signature)
