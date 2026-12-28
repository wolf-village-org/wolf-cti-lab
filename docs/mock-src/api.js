// The standalone file remains an offline design demo. HTTP always uses the API.
const live=location.protocol!=='file:'
const snapshots=new Map()
const states=['investigating','review','draft','completed','archived']
const collections={nodes:'Entities',edges:'Relationships',events:'Events',evidence:'Evidence',hypotheses:'Hypotheses',reports:'Reports'}
const iso=s=>s.replace(' ','T')+'Z'
const titleCase=s=>s.charAt(0).toUpperCase()+s.slice(1)
const memberIDs=[]
function member(id,role=''){
 let i=memberIDs.indexOf(id)
 if(i!==-1)return i
 memberIDs.push(id)
 const name=id==='local'?'Local user':!id?'Unassigned':/^\d+$/.test(id)?'GitHub #'+id:id
 return profiles.push([id==='local'?'L':id.slice(-2)||'–',name,titleCase(role)])-1
}
function displayKind(kind){
 const key=kind.toLowerCase().replaceAll('-',' ')
 return palettes.find(k=>k.toLowerCase()===key)||'Other'
}

async function request(path,method='GET',body,rev){
 const headers={'X-Wolf':'1'}
 if(rev!==undefined)headers['If-Match']='"'+rev+'"'
 if(method==='PUT')headers['Content-Type']='application/json'
 const r=await fetch('/api/v1/'+path,{method,headers,body,redirect:'error'})
 if(r.status===412)throw Error('別の更新があります。入力内容を控えてページを再読み込みしてください。')
 if(r.status===401)throw Error('セッションが切れました。ページを再読み込みしてください。')
 if(!r.ok)throw Error((await r.json()).error||'HTTP '+r.status)
 return r.status===204?null:r.json()
}
function displayEvent(e){
 const features=axes.map(([role])=>e[role])
 const sources=[...new Set(features.flatMap(v=>v.Evidence||[]))]
 return {id:e.ID,name:e.Name,date:e.Timestamp,phase:e.Phase,Result:e.Result,Direction:e.Direction,Methodology:e.Methodology,Resources:e.Resources,desc:e.Description||'',
  members:features.map(v=>v.Entities||[]),axes:features.map(v=>v.Entities?.[0]||''),sources,source:sources[0]||'',
  claims:features.map(v=>({mark:v.Entities?.length?titleCase(v.Kind):'Observed',source:v.Evidence?.[0]||'',sources:v.Evidence||[],reason:v.Reason||'',multiple:v.Entities?.length>1||v.Evidence?.length>1}))}
}
function displayCase(s){
 const d=s.Doc
 snapshots.set(d.ID,s)
 return {id:d.ID,name:d.Title,owner:member(d.Assignee||''),status:states.indexOf(d.Status),note:d.Notes,date:iso(s.At),rev:s.Rev,comments:[],
  nodes:(d.Entities||[]).map((n,i)=>({id:n.ID,aliases:(n.Aliases||[]).join('\n'),type:displayKind(n.Kind),name:n.Name,note:n.Notes||'',score:n.Confidence??null,
   x:n.Position?.X??(100+(i*111)%510),y:n.Position?.Y??(50+(i*73)%218)})),
  edges:(d.Relationships||[]).map(r=>({id:r.ID,from:r.From,to:r.To,label:r.Type,mark:titleCase(r.Kind),
   source:r.Evidence?.[0]||'',score:r.Confidence,reason:r.Reason,multiple:r.Evidence?.length>1})),
  events:(d.Events||[]).map(displayEvent),
  evidence:(d.Evidence||[]).map(v=>({id:v.ID,title:v.Title||v.Source,date:v.Date,source:v.Source,text:v.Excerpt,provenance:v.Provenance})),
  hypotheses:(d.Hypotheses||[]).map(x=>({id:x.ID,title:x.Title||x.Statement,text:x.Statement,status:titleCase(x.Status),support:x.Support||[],counter:x.Counter||[]})),
  reports:(d.Reports||[]).map(r=>({id:r.ID,title:r.Title,text:r.Text,date:r.Date,status:titleCase(r.Status)}))}
}
async function loadWorkspace(){
 const w=await request('workspace')
 Object.assign(types,{Vulnerability:['ShieldAlert','#955128'],Indicator:['Fingerprint','#71537c'],'IP Address':['Network','#397674'],Organization:['Building','#486777'],'File Hash':['FileDigit','#826039']})
 palettes.push('Vulnerability','Indicator','IP Address','Organization','File Hash')
 types.Other=['Boxes','#766f68']
 palettes.push('Other')
 profiles.length=0
 member(w.Me.ID,w.Me.Role)
 for(const [id,role] of Object.entries(w.Members||{}))member(id,role)
 member('')
 const cases=w.Cases.map(displayCase)
 const byID=new Map(cases.map(c=>[c.id,c]))
 const logs=w.Activity.map(r=>({id:r.ID,date:iso(r.At),who:member(r.Actor),what:r.Rev===1?'Case created':'Revision '+r.Rev,key:'cases'}))
 for(const x of w.Comments){
  const date=iso(x.At),author=member(x.Actor)
  byID.get(x.ID).comments.push({text:x.Text,date,author})
  logs.push({id:x.ID,date,who:author,what:'Comment added',key:'cases'})
 }
 logs.sort((a,b)=>b.date.localeCompare(a.date))
 let prefs={}
 try{prefs=JSON.parse(localStorage.getItem('wolf-prefs'))||{}}catch{}
 return {cases,logs,me:w.Me,seen:false,showLabels:prefs.showLabels??true,showGrid:prefs.showGrid??true,compact:!!prefs.compact,light:!!prefs.light}
}

// Patch only the edited item. Preserve other fields, including CLI-only metadata,
// thread/group references, aliases and multi-valued evidence.
function encode(item,k,old){
 const x=item,v={...old,ID:x.id}
 switch(k){
 case 'nodes':return {...v,Aliases:(x.aliases||'').split('\n').map(a=>a.trim()).filter(Boolean),Name:x.name,Kind:old&&displayKind(old.Kind)===x.type?old.Kind:x.type.toLowerCase().replaceAll(' ','-'),
  Notes:x.note,Confidence:x.score,Position:{X:x.x,Y:x.y}}
 case 'edges':return {...v,From:x.from,To:x.to,Type:x.label,Kind:x.mark.toLowerCase(),Confidence:x.score,
  Evidence:old?.Evidence?.length>1?old.Evidence:x.source?[x.source]:[],Reason:x.reason}
 case 'events':
  Object.assign(v,{Name:x.name,Timestamp:x.date,Phase:x.phase,Result:x.Result,Direction:x.Direction,Methodology:x.Methodology,Resources:x.Resources,Description:x.desc})
  axes.forEach(([role],i)=>{
   const claim=x.claims[i],id=x.axes[i]
   if(claim.multiple)return
   const prior=old?.[role]
   v[role]=id?{Entities:[id],Kind:claim.mark.toLowerCase(),Evidence:claim.source?[claim.source]:[],Reason:claim.reason,
    Confidence:prior?.Entities?.[0]===id&&prior.Kind===claim.mark.toLowerCase()&&prior.Evidence?.[0]===(claim.source||undefined)?prior.Confidence:null}:{Kind:'unknown'}
  })
  return v
 case 'evidence':return {...v,Title:x.title,Source:x.source,Date:x.date,Excerpt:x.text}
 case 'hypotheses':return {...v,Title:x.title,Statement:x.text,Status:x.status.toLowerCase(),Support:x.support,Counter:x.counter}
 case 'reports':return {...v,Title:x.title,Text:x.text,Status:x.status.toLowerCase(),Date:x.date}
 }
}
async function persist(c,k,item){
 const s=snapshots.get(c.id)
 const doc={...s?.Doc,ID:c.id}
 if(k==='case')Object.assign(doc,{Title:item.name,Notes:item.note,Assignee:memberIDs[item.owner],Status:states[item.status]})
 else{
  const field=collections[k],rows=[...(doc[field]||[])],i=rows.findIndex(v=>v.ID===item.id)
  const encoded=encode(item,k,rows[i])
  rows[i<0?rows.length:i]=encoded
  doc[field]=rows
 }
 const result=await request('cases/'+c.id,'PUT',JSON.stringify(doc),s?.Rev||0)
 c.rev=result.revision
 snapshots.set(c.id,{Doc:doc,Rev:c.rev})
 if(k==='events')Object.assign(item,displayEvent(doc.Events.find(v=>v.ID===item.id)))
}
async function signOut(){
 await request('logout','POST')
 document.body.replaceChildren()
 const again=document.createElement('a')
 again.href='/auth/login'
 again.textContent='Signed out · Sign in with GitHub'
 again.className='btn'
 document.body.append(again)
}
