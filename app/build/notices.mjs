import {execFileSync} from 'node:child_process'
import {readFileSync,readdirSync,writeFileSync} from 'node:fs'
import {createHash} from 'node:crypto'
import {dirname,join,relative,sep} from 'node:path'

const license=readFileSync(new URL('../../LICENSE',import.meta.url),'utf8')
if(!license.startsWith('MIT License\n'))throw Error('Sandwich のライセンスを確認してください')
const modules=new Map()
function add(name,dir,required=true){
  const files=readdirSync(dir).filter(f=>/^(licen[cs]e(\.(txt|md))?|notice(\.txt)?|copying)$/i.test(f))
  if(!required&&!files.length)return
  if(!files.length)throw Error(name+' のライセンス文がありません')
  const texts=files.sort().map(file=>readFileSync(join(dir,file),'utf8'))
  if(texts.some(text=>!text.trim()))throw Error(name+' のライセンス文が空です')
  modules.set(name,texts.join('\n'))
}
const root=execFileSync('go',['env','GOROOT'],{encoding:'utf8'}).trim()
add('Go runtime',root)
const gradle=readFileSync('android/build.gradle','utf8')
const android=gradle.match(/dependencies\s*\{\s*implementation 'androidx\.webkit:webkit:([\d.]+)'\s*\}/)
if(!android)throw Error('Android の依存とライセンス通知を確認してください')
const apache=readFileSync('build/licenses/Apache-2.0.txt','utf8')
if(!apache.trim())throw Error('Apache License 2.0 の原文が空です')
modules.set('androidx.webkit:webkit:'+android[1],apache)
const runtime=readFileSync('build/licenses/appimage.txt','utf8')
if(!runtime.trim())throw Error('AppImage のライセンス通知が空です')
modules.set('AppImage',runtime)
modules.set('libopus 1.6.1',readFileSync('build/licenses/opus.txt','utf8'))
modules.set('libvpx and libyuv',readFileSync('build/licenses/vp9.txt','utf8'))
modules.set('winpthreads (MinGW-w64)',readFileSync('build/licenses/winpthreads.txt','utf8'))
const linux=readFileSync('build/licenses/linux.txt','utf8')
const lgpl=readFileSync('build/licenses/LGPL-2.1.txt','utf8')
if(!linux.trim()||!lgpl.trim())throw Error('Linux のライセンス通知が空です')
modules.set('Linux',linux+'\n'+lgpl)
for(const name of ['virtual','wlr']){
  const source=readFileSync('internal/device/input/virtual/'+name+'.inc','utf8')
  const notice=source.match(/\/\*\n \* Copyright[\s\S]*?\*\//)
  if(!notice)throw Error('Waylandのライセンス文がありません')
  modules.set('Wayland '+name,notice[0])
}
const rdp='FreeRDP / WinPR / OpenSSL'
const rdpNotice=readFileSync('build/licenses/rdp.txt','utf8')
modules.set(rdp,rdpNotice+'\n'+apache)
let usesRDP=false
const packages=[
  '{{range .CgoPkgConfig}}{{if eq . "freerdp3"}}freerdp3{{"\\n"}}{{end}}{{end}}',
  '{{$dir := .Dir}}{{with .Module}}{{if not .Main}}{{.Path}}@{{.Version}}{{"\t"}}{{.Dir}}{{"\t"}}{{$dir}}{{end}}{{end}}',
].join('')
const visited=new Set()
for(const target of ['darwin/arm64','windows/amd64','linux/amd64','android/arm64']){
  const [GOOS,GOARCH]=target.split('/')
  const tags=GOOS==='darwin'&&process.argv[3]==='--mac-rdp'?'production,freerdp,freerdp_static':'production'
  const list=execFileSync('go',['list','-deps','-tags',tags,'-f',packages,'.'],
    {encoding:'utf8',env:{...process.env,GOOS,GOARCH,CGO_ENABLED:'1'}})
  for(const entry of new Set(list.trim().split('\n'))){
    if(!entry)continue
    if(entry==='freerdp3'){
      usesRDP=true
      continue
    }
    const [name,base,folder]=entry.split('\t')
    if(!modules.has(name))add(name,base)
    // モジュールの中に、別の条件で配布されるコードが含まれることがある。
    for(let dir=folder.trim();dir!==base&&!visited.has(dir);dir=dirname(dir)){
      if(dirname(dir)===dir)throw Error(name+' のモジュール境界を確認してください')
      visited.add(dir)
      add(name+'/'+relative(base,dir).split(sep).join('/'),dir,false)
    }
  }
}
const lock=JSON.parse(readFileSync('frontend/package-lock.json','utf8'))
for(const [path,pkg] of Object.entries(lock.packages)){
  if(path&&!pkg.dev)add(path.replace('node_modules/','')+'@'+pkg.version,join('frontend',path))
}
const entries=Array.from(modules).sort(([a],[b])=>a.localeCompare(b))
entries.unshift(['Sandwich',license])
const hashes=Object.fromEntries(entries.map(([name,text])=>[
  name,createHash('sha256').update(text).digest('hex'),
]))
const target=process.argv[2]
if(target==='--list'){
  console.log(JSON.stringify(hashes,null,2))
}else{
  const baseline=JSON.parse(readFileSync('build/licenses/hashes.json','utf8'))
  const names=new Set([...Object.keys(baseline),...Object.keys(hashes)])
  const changed=[...names].filter(name=>baseline[name]!==hashes[name])
  if(changed.length)throw Error('ライセンス通知の差分を確認してください '+changed.join(', '))
  if(target!=='--check'){
    // 未使用の構成でも通知の改変を検出するため、ハッシュの照合後に絞り込む。
    const notices=entries.filter(([name])=>usesRDP||name!==rdp)
    const output=notices.map(([name,text])=>name+'\n'+text).join('\n\n')
    writeFileSync(target,output)
    console.log((notices.length-1)+' 件のライセンス通知を生成しました')
  }
}
