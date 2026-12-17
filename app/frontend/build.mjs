import {basename} from 'node:path'
import {build} from 'esbuild'
import {writeFile} from 'node:fs/promises'
const {outputFiles} = await build({
  entryPoints:['src/main.tsx'],bundle:true,minify:true,write:false,
  outfile:'screen.js',globalName:'sandwichUI',format:'iife',define:{'process.env.NODE_ENV':'"production"'}
})
for(const file of outputFiles) {
  await writeFile('../ui/'+basename(file.path),file.contents)
}
