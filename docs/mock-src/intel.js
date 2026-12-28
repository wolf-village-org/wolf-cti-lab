function intelligence({db,page,section,active,go,say,viewer,busy}){
 let gen=0,timer,articleGen=0
 const mode=()=>page.value==='management'?section.value:page.value
 const sourceNames={manual:'Manual',attack:'MITRE ATT&CK',jpcert:'JPCERT/CC',google:'Google TI',kev:'CISA KEV',epss:'FIRST EPSS'}
 const viewDate=t=>t?new Date(t).toLocaleString('sv-SE',{timeZone:'UTC',hour12:false}).slice(0,16):'—'
 const data=reactive({
  sourceNames,viewDate,article:null,articleError:'',articleBusy:false,
  vertex(e,key){
   const n=data.article?.Doc?.Entities?.find(v=>v.ID===e[key]?.Entities?.[0])
   return n?.Name||'Unknown'
  },
  async readArticle(){
   const v=data.current,seq=++articleGen
   data.article=null;data.articleError='';data.articleBusy=false
   if(page.value!=='inbox'||!['google','jpcert'].includes(v?.Provider))return
   data.articleBusy=true
   try{
    const a=await request('intel/articles/'+v.ID)
    if(seq===articleGen)data.article=a
   }catch(e){if(seq===articleGen)data.articleError=e.message}
   finally{if(seq===articleGen)data.articleBusy=false}
  },
  async createDraft(){
   const a=data.article,v=data.current
   if(!a?.Doc?.Events?.length||!v||viewer)return
   await data.action(async()=>{
    const result=await request('intel/articles/'+v.ID+'/case','POST',JSON.stringify({Digest:a.Digest,Rules:a.Rules}))
    location.hash='#diamond/'+result.ID
    location.reload()
   })
  },
  loading:false,error:'',message:'',q:'',provider:'',screening:'',versions:false,
  screeningNames:{draft:'Diamond draft',partial:'Lead only',no_method:'No method',no_signal:'No signal'},offset:0,
  total:0,items:[],selected:0,tab:'Matches',asOf:'',entity:'',report:null,feeds:null,editing:null,form:null,
  a:0,b:1,reason:'',state:'All',term:'',diffOnly:false,format:'text',file:null,
  get collecting(){return !!data.feeds?.Jobs.some(j=>j.Status==='running')},
  get reviews(){return data.report?.Reviews||{}},
  get candidates(){return (data.report?.Candidates||[]).filter(v=>
    (data.state==='All'||(v.Decision||'suggested')===data.state)&&
    (!data.term||[v.Title,v.Source,...v.Terms].join(' ').toLowerCase().includes(data.term.trim().toLowerCase())))},
  get list(){return page.value==='inbox'?data.items:data.candidates},
  get current(){return data.list.find(v=>v.Ref===data.selected)||data.list[0]},
  get review(){return data.reviews[data.current?.Ref]},
  get comparisons(){
   const events=data.report?.Events||[],a=events[data.a],b=events[data.b]
   if(!a||!b)return []
   return [...axes.map(([k,icon])=>{
    const l=a.Vertices[k],r=b.Vertices[k]
    const same=x=>x.Names.map(s=>s.trim().toLowerCase()).sort().join('\n')
    const status=!l.Names.length||!r.Names.length?'Unknown':same(l)!==same(r)?'Changed':l.Kind===r.Kind?'Same':'Assessment'
    return {k,icon,status,fields:[l,r]}
   }),...['At','Phase','Result','Direction','Methodology','Resources'].map(key=>({
    k:key==='At'?'Timestamp':key,icon:key==='At'?'Clock':'Minus',
    status:!a[key]||!b[key]?'Unknown':a[key]===b[key]?'Same':'Changed',
    fields:[a,b].map(e=>({Names:e[key]?[e[key]]:[]}))
   }))].filter(v=>!data.diffOnly||['Changed','Assessment'].includes(v.status))
  },
  select(v){data.selected=v.Ref;data.reason=''},
  switchTab(t){data.tab=t;data.reason=''},
  eventLabel(v){return v.ID+' · '+v.Name+' / '+v.CaseID+' · '+(v.At?.slice(0,10)||'Undated')},
  compare(i){data.a=Math.max(i-1,0);data.b=i===0?1:i;data.tab='Compare'},
  get activeMode(){return mode()},
  async refresh(keep=false){
   const view=mode(),id=active.value.id,seq=++gen
   clearTimeout(timer)
   data.error=''
   if(!['feeds','inbox','enrichment'].includes(view))return
   if(view==='enrichment'&&!id)return
   data.loading=true
   if(!keep){data.report=null;data.diffOnly=false;data.selected=0;data.reason='';data.a=0;data.b=1}
   try{
    if(view==='feeds'){
     const f=await request('admin/feeds')
     if(gen!==seq)return
     data.feeds=f
     if(data.collecting)timer=setTimeout(()=>data.refresh(true),1700)
    }else{
     const p=new URLSearchParams({q:data.q,offset:data.offset,provider:data.provider,screening:data.screening,versions:data.versions?'all':'latest'})
     const [x,y]=await Promise.all([
      id?request('intel/analysis/'+id+(view==='enrichment'?'?'+new URLSearchParams({asOf:data.asOf,entity:data.entity}):'')):null,
      view==='inbox'?request('intel?'+p):null])
     if(gen!==seq)return
     if(y){data.items=y.Items.map(v=>({...v,Ref:'doc/'+v.ID}));data.total=y.Total}
     data.report=x
    }
   }catch(e){if(gen===seq){data.error=e.message;data.report=null;data.items=[]}}
   finally{if(gen===seq)data.loading=false}
  },
  search(offset=0){data.offset=offset;data.refresh()},
  toggleImport(){
   data.form=data.form?null:{Title:'',Source:'',Summary:'',URL:'',Published:'',Terms:''}
   data.file=null;data.format='text';data.error='';data.message=''
  },
  async action(work){
   if(busy.value||viewer)return
   busy.value=true;data.error='';data.message=''
   try{await work()}catch(e){data.error=e.message}finally{busy.value=false}
  },
  async submit(){
   await data.action(async()=>{
    const doc={...data.form,Terms:data.form.Terms.split('|').map(s=>s.trim()).filter(Boolean)}
    const f=data.file,format=data.format
    let body
    if(format==='text')body=JSON.stringify([doc])
    else{
     if(!f||f.size>(format==='pdf'?5:8)*1024*1024)throw Error('ファイルとサイズを確認してください。')
     if(format==='pdf'){
      const PDF=await new Promise((resolve,reject)=>{const r=new FileReader();r.onload=()=>resolve(r.result.split(',')[1]);r.onerror=()=>reject(r.error);r.readAsDataURL(f)})
      body=JSON.stringify({Doc:doc,PDF})
     }else body=(await f.text()).replace(/^\uFEFF/,'')
    }
    const r=await request('intel/import?format='+(format==='text'?'json':format),'POST',body)
    data.form=null;data.q='';data.provider='manual';data.offset=0;data.versions=false
    data.message=r.Added+' 件を追加、'+(r.Seen-r.Added)+' 件は重複のためスキップ'
    await data.refresh()
   })
  },
  async decide(decision){
   const doc=data.current,c=active.value
   if(!c.id||!doc||!data.report||data.review||page.value==='enrichment'&&data.asOf)return
   await data.action(async()=>{
    if(data.report.Rev!==c.rev)throw Error('別の更新があります。ページを再読み込みしてください。')
    const r=await request('intel/review/'+c.id,'POST',JSON.stringify({Ref:doc.Ref,Decision:decision,Reason:data.reason,Entity:data.entity}),c.rev)
    if(decision==='accepted'){
     const v=displayCase({Doc:r.Doc,Rev:r.Decision.Rev,At:r.Decision.At.slice(0,19)})
     Object.assign(c,{rev:v.rev,date:v.date,evidence:v.evidence})
     db.logs.unshift({id:c.id,date:r.Decision.At,who:0,what:'Evidence linked',key:'evidence'})
    }
    data.reason=''
    say(decision==='accepted'?'Evidence added · '+c.id:'Candidate rejected')
    await data.refresh(true)
   })
  },
  edit(f){data.editing={...f}},
  async control(f,save){
   await data.action(async()=>{
    const cfg={Enabled:f.Enabled,Minutes:f.Minutes,Version:f.Version}
    await request('admin/feeds/'+f.ID,save?'PUT':'POST',save?JSON.stringify(cfg):undefined)
    data.editing=null
    if(save)say('Schedule saved')
    await data.refresh(true)
   })
  }
 })
 watch([mode,()=>active.value.id],()=>{
  data.editing=null;data.form=null;data.message='';data.tab='Matches';data.asOf='';data.entity='';data.term='';data.state='All';data.diffOnly=false
  data.refresh()
 })
 watch([()=>data.current,()=>page.value],()=>{data.reason='';data.readArticle()})
 return data
}
