import {build} from 'esbuild'
import {writeFile} from 'node:fs/promises'
const {outputFiles} = await build({
  entryPoints:['src/main.tsx'],bundle:true,minify:true,write:false,
  outfile:'screen.js',globalName:'sandwichUI',format:'iife',define:{'process.env.NODE_ENV':'"production"'}
})
for(const file of outputFiles) {
  await writeFile('../ui/'+file.path.split('/').pop(),file.contents)
}
