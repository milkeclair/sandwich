import {execFileSync} from 'node:child_process'
import {readFileSync,readdirSync,writeFileSync} from 'node:fs'
import {join} from 'node:path'

const modules=new Map()
function add(name,dir){
  const files=readdirSync(dir).filter(f=>/^(license(\.(txt|md))?|notice(\.txt)?)$/i.test(f))
  if(!files.length)throw Error(name+' のライセンス文がありません')
  const texts=files.sort().map(file=>readFileSync(join(dir,file),'utf8'))
  if(texts.some(text=>!text.trim()))throw Error(name+' のライセンス文が空です')
  modules.set(name,texts.join('\n'))
}
const root=execFileSync('go',['env','GOROOT'],{encoding:'utf8'}).trim()
add('Go runtime',root)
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
for(const target of ['darwin/arm64','windows/amd64','linux/amd64','android/arm64']){
  const [GOOS,GOARCH]=target.split('/')
  const list=execFileSync('go',['list','-deps','-tags','production','-f',
    '{{with .Module}}{{if not .Main}}{{.Path}}@{{.Version}}{{"\\t"}}{{.Dir}}{{end}}{{end}}','.'],
    {encoding:'utf8',env:{...process.env,GOOS,GOARCH,CGO_ENABLED:'1'}})
  for(const entry of new Set(list.trim().split('\n'))){
    if(!entry)continue
    const [name,path]=entry.split('\t')
    add(name,path.trim())
  }
}
const lock=JSON.parse(readFileSync('frontend/package-lock.json','utf8'))
for(const [path,pkg] of Object.entries(lock.packages)){
  if(path&&!pkg.dev)add(path.replace('node_modules/','')+'@'+pkg.version,join('frontend',path))
}
const output=Array.from(modules).sort(([a],[b])=>a.localeCompare(b)).map(([name,text])=>name+'\n'+text).join('\n\n')
writeFileSync(process.argv[2],output)
console.log(modules.size+' 件のライセンス通知を生成しました')
