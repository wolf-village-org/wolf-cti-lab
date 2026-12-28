const fs=require('fs')
process.chdir(__dirname)
const read=f=>fs.readFileSync(f,'utf8')
const brush=fs.readFileSync("type/WOLF-Brush.woff2").toString("base64")
const branded=['doparufu-security-lab.png','wolf-village-logo-horizontal-original.png'].every(name=>fs.existsSync('assets/'+name))
const css=`@font-face{font-family:"WOLF Brush";font-weight:400;font-display:swap;src:url(data:font/woff2;base64,${brush}) format("woff2")}`+(read('app.css')+read('admin.css')+read('intel.css')+read('pages.css')+read('inference.css')+read('automation.css')).replace(/url\(assets\/([\w-]+\.png)\)/g,(_,file)=>branded?'url(data:image/png;base64,'+fs.readFileSync('assets/'+file).toString('base64')+')':'none')+(branded?'':'.brand .doparufu{display:none}.brand .wordmark{background:none;filter:none;display:grid;place-items:center}.brand .wordmark:after{content:"WOLF";font:23px "WOLF Brush",sans-serif}')
const font=f=>fs.readFileSync('node_modules/@fontsource-variable/'+f+'/files/'+f+'-latin-wght-normal.woff2').toString('base64')
const parts=['workspace','threads','library','management','graph','admin','intel','inference','automation','feeds','article','canvas','contours']
const layout=parts.reduce((s,key)=>s.replaceAll('<!--'+key.toUpperCase()+'-->',()=>read(key+'.html')),read('app.html').replace('<!--ADMIN-->','<!--ADMIN--><!--INTEL-->'))
if(/<!--[A-Z]+-->/.test(layout))throw Error('Unresolved page template')
const names=new Set((layout+['intel','admin','fixtures','app','inference'].map(k=>read(k+'.js')).join(' ')).match(/[A-Z][a-zA-Z0-9]+/g))
const {icons}=require('lucide')
const shapes={}
for(const name of names)if(icons[name])shapes[name]=icons[name][2].map(([tag,attrs])=>'<'+tag+' '+Object.entries(attrs).filter(([k])=>k!=='key').map(([k,v])=>k+'="'+v+'"').join(' ')+'/>').join('')
const {compile}=require('@vue/compiler-dom')
const render=template=>'(()=>{'+compile(template,{mode:'function',prefixIdentifiers:true,hoistStatic:true}).code+'})()'
const source=read('app.js').replace(/template:'((?:\\.|[^'\\])*)'/g,(_,s)=>'render:'+render(s.replaceAll("\\'","'")))
const html='<!DOCTYPE html><html lang="ja"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>WOLF CTI Lab</title><style>'+
 ['inter','source-serif-4'].map(f=>'@font-face{font-family:'+f+';src:url(data:font/woff2;base64,'+font(f)+') format("woff2");font-weight:100 900;font-display:swap}').join('')+css+'</style><body><div id="app"></div><script>'+
 read('node_modules/vue/dist/vue.runtime.global.prod.js').replace(/<\/script/gi,'<\\/script')+'\n;(async()=>{const shapes='+JSON.stringify(shapes)+',renderLayout='+render(layout)+';\n'+read('fixtures.js')+'\n'+read('api.js')+'\n'+read('admin.js')+'\n'+read('intel.js')+'\n'+read('inference.js')+'\n'+read('automation.js')+'\n'+source+'\n})().catch(e=>{document.getElementById("app").textContent="WOLF CTI Lab · "+e.message+" — Reload to retry."})</script></body></html>'
const licenses=['vue','lucide','@fontsource-variable/inter','@fontsource-variable/source-serif-4'].map(n=>n+'\n'+read('node_modules/'+n+'/LICENSE')).join('\n')
const complete=html+'\n<!--\n'+licenses.replaceAll('--','—')+'\n-->'
for(const name of ['graph-concept','WOLF-CTI-Lab'])fs.writeFileSync('../'+name+'.html',complete)
console.log('Offline mock',html.length,'characters')
