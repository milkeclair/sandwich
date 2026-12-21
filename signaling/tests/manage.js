import { strict as assert } from 'node:assert'
import { sign } from 'node:crypto'
const origin='http://127.0.0.1:'+Number(process.env.PORT)
export async function manage(owner,target){
  const url=origin+'/v2/devices'
  const headers={Origin:origin,'X-Device-Key':owner.key,'Content-Type':'application/json'}
  const challenge=await fetch(url+(target==='enroll'?'/enrollment':'/challenge'),{method:'POST',headers,body:'{}'})
  assert.equal(challenge.status,200)
  const {nonce}=await challenge.json()
  const bytes=Buffer.from('sandwich/devices/'+origin+'/'+target+'/'+nonce)
  const signature=sign(null,bytes,owner.privateKey).toString('base64url')
  return fetch(url,{method:'POST',headers,body:JSON.stringify({key:owner.key,target,nonce,signature})})
}
