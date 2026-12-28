import {createGraphEngine} from './index.ts'
import assert from 'node:assert/strict'
import {readFileSync} from 'node:fs'
const render = await createGraphEngine(Uint8Array.from(readFileSync(new URL('./wolf.wasm',import.meta.url))).buffer)
const g={Nodes:[{ID:'a',X:10,Y:10},{ID:'b',X:90,Y:10}],Edges:[{From:'a',To:'b'}]}
const result=render(g)
assert.equal(result.length,1024*576*4)
assert.equal(result[(10*1024+50)*4],0x6c)
assert.throws(()=>render({...g,Edges:[{From:'a',To:'c'}]}))
assert.throws(()=>render({...g,Nodes:[{ID:'a',X:0,Y:10}]}))
if(process.argv[2]){
 const x=JSON.parse(readFileSync(process.argv[2],'utf8'))
 console.log('RGBA bytes',render(x).length)
}
console.log('WOLF Graph OK')
