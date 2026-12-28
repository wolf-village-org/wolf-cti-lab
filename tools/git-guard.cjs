// No network calls. Never print rejected content, addresses, URLs or Git arguments.
'use strict'
const fs=require('node:fs'), crypto=require('node:crypto')
const {spawnSync}=require('node:child_process')
const git=(args,input)=>{
 const r=spawnSync('git',args,{input,env:{...process.env,GIT_NO_REPLACE_OBJECTS:'1',GIT_NO_LAZY_FETCH:'1'},maxBuffer:64*1024*1024})
 if(r.status!==0||r.error)stop('Git data unavailable or too large. Check repository, identity and complete history.')
 return r.stdout
}
function stop(msg){console.error('WOLF publication blocked. '+msg);process.exit(1)}
const binary=new Map([
 // Only these reviewed captures from the isolated training database may be published.
 ['docs/guide/images/snapshots.png','6bb5075f6ca14d96d26ccc0209d22328057229c06f2a3f06ed9f827e4ca1cb6f'],
 ['docs/guide/images/compare.png','7fc27dcc64b7de85d9a6af2311fbafd58540a8b72f5cf38447de9312389fdccc'],
 ['docs/guide/images/diamond.png','5c3f8e04706a3bda0374cb1771971805c21b55dc5322407949c00f0de903de9e'],
 ['docs/guide/images/edit.png','17e369ec2662906400c2d5f39e9e71c8e514ff632ffef4fdf932d3679ad5b807'],
 ['docs/guide/images/enable.png','9dd8c0b55dca1c4c4be096eb9ac31c35770f0c5bff88b48e6a6c084536a1fd88'],
 ['docs/guide/images/enrich.png','0fee1cc7c041e1eb495e1834dd77663fba986b747c531aa068c385d19f516d6a'],
 ['docs/guide/images/feeds.png','76d2dd888d19beafa809cf3425459c44812ad965d8fea1aefd78a38c892da34b'],
 ['docs/guide/images/graph.png','b0835dafa8c5a497affa2a72d1f1bb960fd36cfb225007e272380d4862f157bd'],
 ['docs/guide/images/home.png','7449451600262f971257ca62ab4b0b5c0b2b6286a2e6d2e7d1a681b9f3399d5a'],
 ['docs/guide/images/import.png','0f5cc1898f25701507a0185de6454c35e0f4d497193447ccf6e35081d2d0b945'],
 ['docs/guide/images/inferred.png','b8114252ddf038abe9d2dffae53602e7e7a36f6015cd42b2a55ed7cfef532152'],
 ['docs/guide/images/open.png','1fe7363b306d270be1128496102c30a4bd5e04840239ce5196730d4a686ee224'],
 ['docs/guide/images/queue.png','4e809171218161aaa9da6ef4c49f44f9d350ba15ce1db3f84fa3b2f84a74d285'],
 ['docs/guide/images/registered.png','5e928a75fe6d45220a994db53ea3ca4fb8fb175099de77644f8dc6ba06bcd406'],
 ['docs/guide/images/report.png','5f7bc5059bb3d2bb335e6556c360a447618ab33151dfb04291b16c7a96ca5217'],
 ['docs/guide/images/yes.png','be0de2216da5895a208b7a69372ba25f251df7f437f8f8ba7ac8edd48b9c6a09'],
 ['packages/wolf-graph/wolf.wasm','fef1e0ff1ab6ecaf9d8cfb82e603709b1fd56010ddc8f0e43a359c684e086a67'],
 ['docs/mock-src/type/WOLF-Brush.woff2','fb3870c6af65c6c6243cf4db04fa747cb544997b9326e99f429881a612a4e5c6']
])
// Keep reviewed versions for history checks. Only these two complete files may exceed 2 MB.
const downloads=new Map([
 ['docs/guide/WOLF-CTI-Lab-Slides-JA.pdf',new Set(['7aa56a3fd8f063f36fea66b9a9691a039c98aef80f7f83c8ff19d4c37433c04c'])],
 ['docs/guide/WOLF-CTI-Lab-Features-JA.html',new Set(['aeb248b46fc29e7ffabcc018bcf45b89f955081beb0842083bb03d2effc36056'])]
])
const paths=[
 /^docs\/guide\/(?:README|FILES|SLIDES)\.md$/,
 /^(?:[a-z][\w-]*\.go|go\.(?:mod|sum)|README\.md|SECURITY\.md|LICENSE|(?:test-local|start|stop)\.ps1|\.gitignore|\.gitattributes)$/,
 /^\.githooks\/(?:pre-commit|pre-merge-commit|pre-applypatch|commit-msg|pre-push)$/,
 /^(?:\.github\/workflows\/verify\.yml|tools\/(?:git-guard|test-guard)\.cjs|cmd\/wolf\/[a-z][\w-]*\.go)$/,
 /^deploy\/(?:README\.md|package\.sh|wolf-lab\.service|wolf-cti\.env\.example)$/,
 /^examples\/(?:tutorial\.json|case\.json|intel-sample\.csv)$/,
 /^docs\/mock-src\/(?:(?:admin|api|app|fixtures|graph|intel|feeds|article)\.(?:js|css|html)|(?:automation|inference)\.(?:css|html|js)|(?:canvas|contours|library|management|threads|workspace)\.html|pages\.css|(?:build|test|test-live|test-intel|test-article|test-inference|test-automation)\.cjs|package(?:-lock)?\.json|type\/make\.py)$/,
 /^packages\/diamond\/(?:engine\.go|engine_test\.go|Reference\.lean|reference\.js|demo\.html|README\.md|AUTOMATION\.md)$/,
 /^packages\/wolf-graph\/(?:graph\.blood|graph\.go|index\.ts|package\.blood|package\.json|test\.mjs)$/
]
const publicHosts=new Set(('api.github.com github.com docs.github.com raw.githubusercontent.com registry.npmjs.org opencollective.com tidelift.com www.w3.org www.apache.org www.raspberrypi.com developers.cloudflare.com www.jpcert.or.jp feeds.feedburner.com epss.empiricalsecurity.com www.cisa.gov api.first.org cloud.google.com attack.mitre.org go.dev git-scm.com cheatsheetseries.owasp.org').split(' '))
const noreply=/^(?:[0-9]+\+)?[a-zA-Z0-9-]+@users\.noreply\.github\.com$/i
const secretRules=[
 /-----BEGIN (?:[A-Z0-9 ]+ )?PRIVATE KEY-----/,
 /\b(?:gh[pousr]_[\w]{18,}|github_pat_[\w]{20,}|(?:AKIA|ASIA)[A-Z0-9]{16}|AIza[0-9A-Za-z_-]{32,}|xox[baprs]-[\w-]{10,}|sk-(?:proj-|ant-)?[\w-]{16,}|glpat-[\w-]{16,}|npm_[\w-]{25,}|(?:sk|rk)_live_[\w]{12,}|eyJ[\w-]{8,}\.[\w-]{6,}\.[\w-]{6,})/,
 /\bBearer\s+[a-z0-9._~+\/=-]{12,}/i,
 /(?:^|[^a-z0-9])(?:[a-z0-9]+[_-])*(?:api[-_]?key|password|passwd|access[-_]?key|secret|secret[-_]?key|token|auth[-_]?key|client[-_]?secret)["']?\s*(?::?=|:)\s*["'\x60]?[a-z0-9+._\/=-]{8,}(?![a-z0-9+._\/(=-])/i,
 /[a-z][\w+.-]*:\/\/[^\s/]+:[^\s/]+@/i,
 /(?:[?&](?:key|code|token|secret|sig|signature|access_token|api_key)=)[^&\s"']{8,}/i,
 /(?:\\Users\\|\/Users\/|\/home\/|\/mnt\/[a-z]\/Users\/)[a-z0-9._-]+[\\/]/i
]
function inspect(text,where){
 const mail=text.match(/[a-z0-9._%+-]+@[a-z0-9-]+(?:\.[a-z0-9-]+)+/gi)||[]
 if(mail.some(x=>!noreply.test(x)))stop(where+' contains an email address.')
 for(const [i,r] of secretRules.entries())if(r.test(text))stop(where+' has a possible credential or private path (rule '+(i+1)+').')
 for(const [,host] of text.matchAll(/\b(?:https?|wss?|s?ftp):\/\/([a-z0-9._-]+|\[[\da-f:]+\])/gi)){
  const h=host.toLowerCase()
  if(!publicHosts.has(h)&&h!=='127.0.0.1'&&!/(?:^|\.)example\.(?:org|com|net)$|\.(?:example|invalid)$/.test(h))stop(where+' refers to an unapproved network host.')
 }
}
function checkIdentity(meta,where){
 const m=meta.match(/<([^<>]*)> \d+ [+-]\d{4}$/)
 if(!m||!noreply.test(m[1]))stop(where+' requires a GitHub noreply email for author, committer and tagger.')
 inspect(meta,where)
}
function localIdentity(){
 for(const key of ['GIT_AUTHOR_IDENT','GIT_COMMITTER_IDENT'])checkIdentity(git(['var',key]).toString().trim(),'Local Git identity')
}
const visited=new Set(),objects=new Set()
function tree(rev){
 if(visited.has(rev))return
 visited.add(rev)
 const entries=git(rev?['ls-tree','-rz',rev]:['ls-files','--stage','-z']).toString().split('\0').filter(Boolean)
 const list=[]
 for(const row of entries){
  const m=row.match(/^100(?:644|755) (?:blob )?([a-f0-9]{40,64})(?: 0)?\t([^\r\n\t]+)$/)
  if(!m)stop('Unmerged file, symlink or submodule.')
  const [,oid,name]=m
  if(!paths.some(r=>r.test(name))&&!binary.has(name)&&!downloads.has(name))stop('File outside the public source allowlist. Review git status.')
  if(/(?:^|[-_.\/])(?:credentials?|private|secrets?|tokens?|backup|apikey|password)(?:[-_.\/]|$)/i.test(name))stop('Private filename.')
  const key=oid+'/'+name
  if(objects.has(key))continue
  objects.add(key);list.push([oid,name])
 }
 if(!list.length)return
 const buf=git(['cat-file','--batch'],list.map(([oid])=>oid+'\n').join(''))
 let pos=0
 for(const [oid,name] of list){
  const end=buf.indexOf(10,pos),[hash,kind,len]=buf.subarray(pos,end).toString().split(' ')
  const reviewed=downloads.get(name)
  if(end<0||hash!==oid||kind!=='blob'||!Number.isSafeInteger(+len)||+len>(reviewed?6000000:2000000))stop('Invalid or oversized public file.')
  const b=buf.subarray(end+1,end+1+Number(len));pos=end+2+Number(len)
  if(reviewed){
   if(!reviewed.has(crypto.createHash('sha256').update(b).digest('hex')))stop('Unreviewed guide download.')
   if(name.endsWith('.pdf'))continue
  }
  if(binary.has(name)){
   if(crypto.createHash('sha256').update(b).digest('hex')!==binary.get(name))stop('Unreviewed binary.')
  }else{
   if(b.includes(0)||!require('node:buffer').isUtf8(b))stop('Unreviewed binary or encoding.')
   const content=b.toString()
   // Embedded screenshots were verified with the entire download above.
   inspect(reviewed?content.replace(/src="data:image\/(?:png|jpeg);base64,[A-Za-z0-9+/]+=*"/g,''):content,name)
  }
 }
}
function history(tips){
 if(!tips.length)return
 if(git(['rev-parse','--is-shallow-repository']).toString().trim()!=='false')stop('Complete history required.')
 for(const rev of tips){
  if(!/^(?:[a-f0-9]{40}|[a-f0-9]{64})$/.test(rev))stop('Unexpected revision.')
  let sha=rev
  while(git(['cat-file','-t',sha]).toString().trim()==='tag'){
   const tag=git(['cat-file','tag',sha]).toString()
   inspect(tag,'Annotated tag')
   checkIdentity(tag.split('\n').find(l=>l.startsWith('tagger '))||'','Tag')
   sha=tag.match(/^object ([a-f0-9]+)\n/)[1]
  }
  if(git(['cat-file','-t',sha]).toString().trim()!=='commit')stop('Only commits and tags of commits may be pushed.')
 }
 const revs=git(['rev-list','--stdin'],tips.join('\n')+'\n').toString().trim().split('\n').filter(Boolean)
 for(const sha of revs){
  const body=git(['cat-file','commit',sha]).toString()
  const headers=body.split('\n\n')[0].split('\n')
  for(const field of ['author ','committer '])checkIdentity(headers.find(x=>x.startsWith(field))||'','Commit '+sha.slice(0,10))
  inspect(body,'Commit '+sha.slice(0,10))
  tree(headers[0].split(' ')[1])
 }
 console.log('Verified '+revs.length+' commits including historical snapshots.')
}
function main(){
 switch(process.argv[2]){
 case 'install':
  if(git(['rev-parse','--show-prefix']).toString().trim()||!fs.existsSync('.githooks/pre-push'))stop('Run from the WOLF repository root.')
  git(['config','--local','core.hooksPath','.githooks'])
  git(['config','--local','user.useConfigOnly','true'])
  for(const name of fs.readdirSync('.githooks'))fs.chmodSync('.githooks/'+name,0o755)
  break
 case 'staged':localIdentity();tree('');break
 case 'index':tree('');break
 case 'message':inspect(fs.readFileSync(process.argv[3],'utf8'),'Commit message');break
 case 'push':{
  const tips=[]
  for(const line of fs.readFileSync(0,'utf8').trim().split('\n').filter(Boolean)){
   const [src,oid,dest]=line.split(' ')
   if(!oid||!dest)stop('Invalid push.')
   if(/^0+$/.test(oid))continue
   inspect(src+' '+dest,'Git ref')
   tips.push(oid)
  }
  history(tips);break
 }
 case 'history':{
  const lines=git(['for-each-ref','--format=%(objectname) %(refname)']).toString().split('\n').filter(Boolean)
  inspect(lines.join('\n'),'Git refs')
  history([...new Set([...lines.map(x=>x.split(' ')[0]),git(['rev-parse','--verify','HEAD']).toString().trim()])])
  break
 }
 default:stop('Specify install, staged, index, message, push or history.')
 }
}
try{main()}catch{stop('Inspection failed. Nothing was approved.')}
