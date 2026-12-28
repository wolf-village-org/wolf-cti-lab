// Disposable, entirely local repositories and artificial patterns only.
const assert=require('node:assert/strict'),fs=require('node:fs'),os=require('node:os'),path=require('node:path')
const {spawnSync}=require('node:child_process')
const dir=fs.mkdtempSync(path.join(os.tmpdir(),'wolf-guard-'))
const env={...process.env}
for(const k of Object.keys(env))if(k.startsWith('GIT_'))delete env[k]
env.GIT_CONFIG_NOSYSTEM='1'
env.GIT_CONFIG_GLOBAL=path.join(dir,'empty')
const run=(cmd,args,{ok=true,input,opts={}}={})=>{
 const r=spawnSync(cmd,args,{cwd:dir,encoding:'utf8',env:{...env,...opts},input,timeout:20000})
 if(ok)assert.equal(r.status,0,'failed '+cmd+' '+args[0]+' '+r.stderr.slice(0,220))
 else assert.ok(r.status>0&&r.stderr.includes('WOLF publication blocked.'),'expected guard refusal for '+args[0])
 return r.stdout.trim()
}
const git=(args,opts)=>run('git',args,opts)
const check=(mode,opts)=>run(process.execPath,['tools/git-guard.cjs',mode],opts)
const write=(f,s)=>fs.writeFileSync(path.join(dir,f),s)
const fake='test'+'@'+'example.org'
const alias='99000+example'+'@users.noreply.github.com'
const bad=['API_'+'KEY='+'T'.repeat(24),'gh'+'p_'+'C'.repeat(36),fake,'https:'+'//'+['host','internal'].join('.')+'/api','BEGIN '+'PRIVATE KEY']
try{
 fs.mkdirSync(path.join(dir,'tools'))
 fs.copyFileSync(path.join(__dirname,'git-guard.cjs'),path.join(dir,'tools/git-guard.cjs'))
 fs.cpSync(path.join(__dirname,'../.githooks'),path.join(dir,'.githooks'),{recursive:true})
 git(['init','-q','-b','main'])
 git(['init','-q','--bare','destination.git'])
 git(['config','user.name','Test operator'])
 git(['config','user.email',alias])
 check('install')
 write('README.md','Public example\n')
 git(['add','README.md'])
 git(['commit','-m','Initial'])
 git(['remote','add','local',path.join(dir,'destination.git')])
 git(['push','local','main'])
 check('history')
 const clean=git(['rev-parse','HEAD^{tree}'])
 const base=git(['rev-parse','HEAD'])
 for(const value of [...bad.slice(0,-1),'-----'+bad.at(-1)+'-----']){
  write('README.md',value)
  git(['add','README.md'])
  check('index',{ok:false})
 }
 const dirty=git(['write-tree'])
 write('README.md','Reviewed\n')
 git(['add','README.md'])
 git(['commit','-m','Trailer '+fake],{ok:false})
 git(['commit','-m','Identity'],{ok:false,opts:{GIT_AUTHOR_EMAIL:fake}})
 fs.mkdirSync(path.join(dir,'docs','guide','images'),{recursive:true})
 for(const name of ['.env','wolf.db','archive.zip','snapshot.html','docs/guide/images/home.png','docs/guide/images/custom.png',
  'docs/guide/WOLF-CTI-Lab-Slides-JA.pdf','docs/guide/WOLF-CTI-Lab-Features-JA.html','docs/guide/other.pdf','docs/guide/other.html']){
  write(name,'sensitive')
  git(['add','-f',name])
  check('index',{ok:false})
  git(['rm','--cached','--quiet',name])
 }
 write('docs/guide/SLIDES.md','a'.repeat(2000001))
 git(['add','docs/guide/SLIDES.md'])
 check('index',{ok:false})
 git(['rm','--cached','--quiet','docs/guide/SLIDES.md'])
 const old=git(['commit-tree',dirty,'-p',base,'-m','Old snapshot'])
 const fixed=git(['commit-tree',clean,'-p',old,'-m','Clean snapshot'])
 const stale=git(['commit-tree',clean,'-p',base,'-m','Identity'],{opts:{GIT_COMMITTER_EMAIL:fake}})
 for(const tip of [fixed,stale]){
  git(['push','local',tip+':refs/heads/archive'],{ok:false})
 }
 git(['tag','-a','test-tag','-m','Trailer '+fake])
 git(['push','local','refs/tags/test-tag'],{ok:false})
 assert.equal(git(['--git-dir=destination.git','for-each-ref','--format=%(refname)']),'refs/heads/main')
 console.log('Guard passed: allowlisted push, private files, credentials, email, endpoint, metadata, removed history and annotated tag.')
}finally{
 if(path.dirname(dir)===os.tmpdir()&&path.basename(dir).startsWith('wolf-guard-'))fs.rmSync(dir,{recursive:true,force:true})
}
