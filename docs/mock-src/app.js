const {createApp,ref,reactive,computed,watch,nextTick,onMounted}=Vue
const key='wolf-design-04'
const clamp=(v,a,b)=>Math.min(b,Math.max(a,v))
const read=()=>{try{return JSON.parse(localStorage.getItem(key))||seed()}catch{return seed()}}
const short=(s,n=28)=>s?.length>n?s.slice(0,n-1)+'…':s
const fmt=(t,long=false)=>!t?'—':new Date(t).toLocaleDateString('en-US',{month:'short',day:'numeric',...(long?{year:'numeric'}:{})})
const when=t=>!t?'—':new Date(t).toLocaleTimeString('en-GB',{hour:'2-digit',minute:'2-digit'})
function age(t){const m=Math.max(0,Math.round((Date.now()-new Date(t))/60000));return m<1?'Just now':m<60?m+'m ago':m<1440?Math.floor(m/60)+'h ago':m<10080?Math.floor(m/1440)+'d ago':fmt(t)}
const state=reactive(live?await loadWorkspace():read())
const isAdmin=live&&state.me.Role==='admin'
if(live){
 const inbox=['inbox','Inbox','Intel Inbox'],analysis=['enrichment','ScanSearch','Enrichment']
 const review=['review','ListChecks','Review Queue']
 nav.find(v=>v[0]==='Intelligence')[1].unshift(inbox,review)
 nav.find(v=>v[0]==='Analysis')[1].push(analysis)
 const inference=['inference','Waypoints','Inference']
 nav.find(v=>v[0]==='Analysis')[1].splice(2,0,inference)
 pages.push(inbox,review,analysis,inference)
}
if(isAdmin){
 const managementPage=['management','ShieldCheck','Administration']
 nav.find(v=>v[0]==='Management')[1].splice(1,1,managementPage)
 pages.push(managementPage)
}
const app=createApp({
 render:renderLayout,
 setup(){
 const db=state
 const viewer=db.me?.Role==='viewer',busy=ref(false)
 const empty={id:'',name:'',nodes:[],edges:[],events:[],comments:[],hypotheses:[],reports:[],evidence:[]}
 const documentFor=c=>live?snapshots.get(c.id).Doc:c
 const pngURL=(c,event)=>'/api/v1/cases/'+c.id+'/graph.png?rev='+c.rev+(event?'&event='+event:'')
 async function write(fn){
  if(!live)return true
  if(busy.value||viewer)return false
  busy.value=true
  try{await fn();return true}
  catch(e){if(modal.value)error.value=e.message;else say(e.message);return false}
  finally{busy.value=false}
 }
 const page=ref('dashboard'),caseID=ref(db.cases[0]?.id||''),section=ref('Overview'),eventID=ref('E01'),filter=ref('All'),q=ref(''),menu=ref(''),compactNav=ref(false),mobile=ref(false),modal=ref(''),detail=ref(null),toast=ref(''),search=ref(''),form=ref({}),note=ref(''),error=ref(''),days=ref(0),storageOk=ref(true),range=ref('All cases'),editIndex=ref(null)
 const map=ref(null),pan=reactive({x:0,y:0}),scale=ref(1),drag=ref(null),hover=ref(''),focus=ref(''),hidden=ref([]),kindFilter=ref('All'),threadMode=ref('Timeline')
 const active=computed(()=>db.cases.find(c=>c.id===caseID.value)||db.cases[0]||empty)
 const node=id=>active.value.nodes.find(x=>x.id===id)
 const getCase=id=>db.cases.find(c=>c.id===id)
 const ev=computed(()=>active.value.events.find(e=>e.id===eventID.value)||active.value.events[0])
 const comparison=ref('')
 const roleIDs=(e,i)=>e.members?.[i]||(e.axes[i]?[e.axes[i]]:[])
 const sameRole=(a,b,i)=>{
  const x=new Set(roleIDs(a,i)),y=new Set(roleIDs(b,i))
  return x.size>0&&x.size===y.size&&[...x].every(id=>y.has(id))
 }
 const roleText=(e,i)=>roleIDs(e,i).map(id=>node(id)?.name||id).join(' · ')||'Unknown'
 const second=computed(()=>active.value.events.find(x=>x.id===comparison.value&&x!==ev.value)||active.value.events.find(x=>x!==ev.value))
 const groupings=computed(()=>active.value.nodes.flatMap(n=>{
  const events=active.value.events.filter(e=>e.members?e.members.some(ids=>ids.includes(n.id)):e.axes.includes(n.id))
  return events.length>1?[{n,events}]:[]
 }))
 const radius=n=>n.type==='Threat Actor'?25:n.type==='Campaign'||n.type==='Malware'?19:17
 const neighbors=computed(()=>linksTo(hover.value))
 function linksTo(id){return new Set(active.value.edges.filter(e=>e.to===id||e.from===id).map(e=>e.to===id?e.from:e.to))}
 const visibleNodes=computed(()=>{
 const c=active.value,related=linksTo(focus.value)
 return c.nodes.filter(n=>!hidden.value.includes(n.type)&&(!focus.value||n.id===focus.value||related.has(n.id))&&(!q.value||page.value!=='graph'||matches([n.name,n.type,n.aliases,n.id].join(' '))))})
 const plotted=computed(()=>{
 const nodes=new Map(visibleNodes.value.map(n=>[n.id,n]))
 return active.value.edges.flatMap(e=>{
 const a=nodes.get(e.from),b=nodes.get(e.to)
 if(!a||!b||kindFilter.value!=='All'&&e.mark!==kindFilter.value)return []
 const dx=b.x-a.x,dy=b.y-a.y,d=Math.hypot(dx,dy)||1,s=(radius(a)+1)/d,t=1-(radius(b)+3)/d
 return [{...e,mx:a.x+dx*.5+(e.id==='R3'?12:e.id==='R0'?6:e.id==='R12'?-22:0),my:a.y+dy*.5+(e.id==='R3'?-6:e.id==='R0'?6:e.id==='R12'?-9:0),path:'M'+(a.x+dx*s)+' '+(a.y+dy*s)+' L'+(a.x+dx*t)+' '+(a.y+dy*t)}]})})
 function resetView(){pan.x=0;pan.y=0;scale.value=1;hover.value='';focus.value='';hidden.value=[];kindFilter.value='All';q.value=''}
 function zoom(delta){scale.value=clamp(scale.value*(delta<0?.83:1.2),.45,3)}
 function pointer(e){return new DOMPoint(e.clientX,e.clientY).matrixTransform(map.value.getScreenCTM().inverse())}
 function begin(e,n){if(e.button!==0||busy.value)return
 const p=pointer(e);drag.value={n,px:p.x,py:p.y,x:n?n.x:pan.x,y:n?n.y:pan.y,moved:false};map.value.setPointerCapture(e.pointerId)}
 function move(e){const d=drag.value;if(!d)return
 const p=pointer(e),x=p.x-d.px,y=p.y-d.py
 if(Math.hypot(x,y)<3&&!d.moved)return;d.moved=true
 if(d.n&&viewer)return
 if(d.n){d.n.x=clamp(d.x+x/scale.value,35,680);d.n.y=clamp(d.y+y/scale.value,28,280)}
 else{pan.x=d.x+x;pan.y=d.y+y}}
 async function stop(){
 const d=drag.value,c=active.value
 drag.value=null
 if(!d?.n)return
 if(!d.moved){inspect('Entity',d.n);return}
 if(live&&!viewer){
  if(await write(()=>persist(c,'nodes',d.n)))saveLog(c,'Layout saved','graph')
  else Object.assign(d.n,{x:d.x,y:d.y})
 }
 }
 function cancelDrag(){const d=drag.value;if(d?.n)Object.assign(d.n,{x:d.x,y:d.y});drag.value=null}
 function toggleType(name){hidden.value=hidden.value.includes(name)?hidden.value.filter(s=>s!==name):hidden.value.concat(name)}
 const pageInfo=computed(()=>pages.find(p=>p[0]===page.value))
 const group=computed(()=>nav.find(v=>v[1].some(p=>p[0]===page.value))?.[0])
 const inCase=computed(()=>['graph','diamond','threads','matrix','inference','enrichment','inbox'].includes(page.value)||isCase.value)
 const isCase=computed(()=>page.value==='cases'&&section.value!=='List')
 const inLibrary=computed(()=>['entities','evidence','hypotheses','reports'].includes(page.value))
 const which={entities:'nodes',evidence:'evidence',hypotheses:'hypotheses',reports:'reports'}
 const itemName={entities:'Entity',evidence:'Evidence',hypotheses:'Hypothesis',reports:'Report'}
 const title=computed(()=>isCase.value?active.value.name:pageInfo.value[2])
 const activeCases=computed(()=>(page.value==='dashboard'?within.value:db.cases).filter(c=>c.status<3))
 const within=computed(()=>db.cases.filter(c=>!days.value||(Date.now()-new Date(c.date))<days.value*86400000))
 const dataCases=computed(()=>page.value==='dashboard'?within.value:db.cases)
 const list=computed(()=>db.cases.filter(c=>(filter.value==='All'||statusList[c.status]===filter.value)&&matches(c.name+' '+c.id+' '+c.note)))
 const roll=k=>dataCases.value.reduce((v,c)=>v+c[k].length,0)
 const statList=computed(()=>[
 ['Active cases',within.value.filter(c=>c.status<3).length,'FolderOpen','cases','#a04b35',[1,1,2,2,1,1,2,2,3,2,2,3,3,4]],
 ['Entities',roll('nodes'),'Boxes','entities','#377773',[1,2,1,3,4,3,5,6,4,6,5,6,8,7,9]],
 ['Relationships',roll('edges'),'GitFork','graph','#85629a',[2,3,2,4,4,3,2,5,5,4,6,8,6,7,9]],
 ['Evidence',roll('evidence'),'Files','evidence','#af7929',[1,1,3,1,2,4,2,3,3,5,6,3,5,6,7]]
 ])
 function spark(pts){return pts.slice(days.value===7?-7:days.value===14?-11:0).map((v,i,a)=>(i*100/(a.length-1))+','+(30-v*2.8)).join(' ')}
 const summary=computed(()=>{let total=roll('nodes'),acc=0;return palettes.map(k=>{
 let v=dataCases.value.flatMap(c=>c.nodes).filter(n=>n.type===k).length
 const pct=total?v/total*100:0;const start=acc;acc+=pct
 return {k,v,start,end:acc}}).filter(x=>x.v)})
 const ring=computed(()=>summary.value.length?'conic-gradient('+summary.value.map(x=>types[x.k][1]+' '+x.start+'% '+x.end+'%').join(',')+')':'#efe8d9')
 const logs=computed(()=>db.logs.filter(x=>(page.value!=='dashboard'||!days.value||(Date.now()-new Date(x.date))<days.value*86400000)&&matches(x.what+' '+x.id+' '+getCase(x.id)?.name)))
 const rows=computed(()=>db.cases.filter(c=>range.value==='All cases'||range.value===c.id).flatMap(c=>(c[which[page.value]]||[]).map(item=>({item,c}))).filter(({item})=>(filter.value==='All'||item.type===filter.value||item.status===filter.value)&&matches([item.name,item.title,item.id,item.text,item.type,item.source,item.aliases,item.note,item.provenance].join(' '))))
 const searchResults=computed(()=>{
 const s=search.value.toLowerCase().trim()
 return [...pages.map(p=>({title:p[2],icon:p[1],tag:'Page',action:()=>go(p[0])})),...db.cases.flatMap(c=>[
 {title:c.name,icon:'FolderOpen',tag:c.id,action:()=>openCase(c)},
 ...Object.entries(which).flatMap(([p,k])=>c[k].map(n=>({title:n.title||n.name,aliases:n.aliases,tag:c.id+' · '+itemName[p],icon:pages.find(v=>v[0]===p)[1],action:()=>{go(p,c);inspect(itemName[p],n,c)}})))])].filter(x=>[x.title,x.tag,x.aliases].join(' ').toLowerCase().includes(s)).slice(0,25)})
 const matches=s=>!q.value||s.toLowerCase().includes(q.value.toLowerCase().trim())
 function clear(){menu.value='';modal.value='';detail.value=null;mobile.value=false;error.value='';note.value=''}
 function go(p,c,sub,firstEvent){
 if(p==='settings'&&isAdmin){p='management';sub='settings'}
 if(p==='management'&&!adminTabs.some(t=>t[0]===sub))sub='members'
 clear();page.value=p;section.value=sub||(p==='cases'?'List':'Overview');filter.value='All';range.value='All cases';threadMode.value='Timeline';if(c)caseID.value=c.id;eventID.value=firstEvent||active.value.events[0]?.id;resetView()
 if(p==='inference'&&live)ix.start(eventID.value)
 const ref='#'+p+(inCase.value?'/'+active.value.id:p==='management'||p==='review'&&sub?'/'+sub:'')
 if(location.hash!==ref)location.hash=ref
 document.title=title.value+' · WOLF CTI Lab';window.scrollTo(0,0)}
 function route(){const [p,id]=location.hash.slice(1).split('/')
 if(p==='review'&&live){if(page.value!==p||(id||'Overview')!==section.value)go(p,null,id);return}
 if(p==='management'&&isAdmin){
  if(page.value!==p||id!==section.value)go(p,null,id)
  return
 }
 if(pages.some(x=>x[0]===p)&&(p!==page.value||id&&id!==caseID.value||p==='cases'&&!!id!==isCase.value))go(p,getCase(id),p==='cases'&&getCase(id)?'Overview':null)}
 function openCase(c){go('cases',c,'Overview')}
 function switchCase(id){go(page.value,getCase(id),section.value)}
 function seeLog(l){const c=getCase(l.id);if(!c)return;if(l.key==='cases')openCase(c);else{go(l.key,c);if(inLibrary.value)range.value=c.id}}
 function inspect(label,item,c=active.value){if(!item)return
 if(label==='Relationship')item=c.edges.find(x=>x.id===item.id)||item
 clear();detail.value={label,item,c}}
 const selected=computed(()=>detail.value?.item)
 const dc=computed(()=>detail.value?.c||active.value)
 const byId=(c,id)=>c.nodes.find(x=>x.id===id)
 function evidence(id,c=active.value){inspect('Evidence',c.evidence.find(x=>x.id===id),c)}
 function focusNode(n,c){go('graph',c);focus.value=n.id}
 let clock
 function say(x){toast.value=x;clearTimeout(clock);clock=setTimeout(()=>toast.value='',2700)}
 function saveLog(c,what,key){
 c.date=new Date().toISOString();db.logs.unshift({id:c.id,date:c.date,who:0,what,key});db.seen=false}
 async function comment(){
 const c=active.value,text=note.value.trim()
 if(!text||viewer||busy.value)return
 if(live&&!await write(()=>request('cases/'+c.id+'/comments','POST',text,c.rev)))return
 c.comments.unshift({text,date:new Date().toISOString(),author:0});note.value='';saveLog(c,'Comment added','cases');say('Comment saved')}
 function openForm(type,it=null,c=active.value){
 if(busy.value)return
 if(viewer&&type!=='Search')return say('Read-only access')
 if(!c.id&&type!=='Search')type='Case'
 clear();search.value='';editIndex.value=it;caseID.value=c.id
 form.value={caseID:c.id,name:'',title:'',type:'Threat Actor',owner:0,status:0,note:'',score:75,reason:'',claims:axes.map(()=>({mark:'Observed',reason:'',source:''})),source:'',text:'',mark:'Observed',label:'uses',from:'',to:'',date:new Date(Date.now()-new Date().getTimezoneOffset()*60000).toISOString().slice(0,16),axes:['','','',''],desc:'',phase:'Delivery',support:[],counter:[]}
 if(type==='Hypothesis')form.value.status='Open'
 if(type==='Report')form.value.status='Draft'
 if(it){Object.assign(form.value,JSON.parse(JSON.stringify(it)))
 if(type==='Event')form.value.date=it.date?new Date(new Date(it.date)-new Date(it.date).getTimezoneOffset()*60000).toISOString().slice(0,19):''}
 modal.value=type
 if(type==='Search')nextTick(()=>document.querySelector('#searchAll')?.focus())}
 const formCase=computed(()=>getCase(form.value.caseID)||active.value)
 async function submit(){
 if(busy.value||viewer)return
 const f=form.value,c=formCase.value,t=modal.value,it=editIndex.value,now=new Date().toISOString(),key=live?crypto.randomUUID().slice(0,12):String(Date.now()).slice(-7)
 const bad=m=>{error.value=m}
 if(t==='Case'){
 if(!f.name.trim())return bad('Enter a case name.')
 const item={name:f.name.trim(),note:f.note,owner:f.owner,status:f.status}
 if(it){
 if(live&&!await write(()=>persist(it,'case',item)))return
 Object.assign(it,item);saveLog(it,'Case updated','cases');openCase(it)}
 else{const id='CTI-'+String(1+Math.max(0,...db.cases.map(x=>/^CTI-[0-9]{1,9}$/.test(x.id)?Number(x.id.slice(4)):0))).padStart(3,'0')
 const created={...item,id,date:now,nodes:[],edges:[],events:[],hypotheses:[],evidence:[],reports:[],comments:[]}
 if(live&&!await write(()=>persist(created,'case',item)))return
 db.cases.unshift(created);saveLog(created,'Case created','cases');openCase(created)}
 }else{
 const [k,p,prefix]=({Entity:['nodes','entities','N'],Relationship:['edges','graph','R'],Event:['events','diamond','E'],Evidence:['evidence','evidence','EV-'],Hypothesis:['hypotheses','hypotheses','H-'],Report:['reports','reports','REP-']})[t]
 if(t==='Relationship'&&(!f.from||!f.to||f.from===f.to))return bad('Choose two different endpoints.')
 if(t==='Relationship'&&f.mark!=='Hypothesis'&&!f.source)return bad('Select evidence or mark this as a hypothesis.')
 if(t==='Hypothesis'&&f.status==='Supported'&&!f.support.length)return bad('Select supporting evidence.')
 if(t==='Hypothesis'&&f.status==='Rejected'&&!f.counter.length)return bad('Select counterevidence.')
 if(t==='Hypothesis'&&f.support.some(id=>f.counter.includes(id)))return bad('Choose distinct sources.')
 if(live&&t==='Relationship'&&f.mark!=='Observed'&&!f.reason.trim())return bad('Provide a reason for this assessment.')
 if(live&&t==='Event'){
  for(const [i,claim] of f.claims.entries()){
   if(!f.axes[i]||claim.multiple)continue
   if(claim.mark!=='Hypothesis'&&!claim.source)return bad(axes[i][0]+' requires evidence.')
   if(claim.mark!=='Observed'&&!claim.reason.trim())return bad(axes[i][0]+' requires a reason.')
  }
 }
 const id=it?.id||prefix+key
 let x={id}
 if(t==='Entity')Object.assign(x,{aliases:f.aliases||'',name:f.name.trim(),type:f.type,score:f.score,note:f.note,x:it?.x??(100+(c.nodes.length*111)%510),y:it?.y??(50+(c.nodes.length*73)%218)})
 if(t==='Relationship')Object.assign(x,{from:f.from,to:f.to,label:f.label.trim(),mark:f.mark,source:f.source,score:f.score,reason:f.reason})
 if(t==='Event')Object.assign(x,{Result:f.Result,Direction:f.Direction,Methodology:f.Methodology,Resources:f.Resources,name:f.name.trim(),date:f.date?new Date(f.date).toISOString():'',phase:f.phase,axes:f.axes,source:f.source,desc:f.desc,claims:f.claims})
 if(t==='Evidence'||t==='Report')Object.assign(x,{title:f.title.trim(),date:it?.date??now,author:0,text:f.text,...(t==='Evidence'?{source:f.source}:{status:f.status})})
 if(t==='Hypothesis')Object.assign(x,{title:f.title.trim(),text:f.text,status:f.status,support:f.support,counter:f.counter})
 if((x.name??x.title??x.label??'').length===0)return bad('A title is required.')
 if(live&&!await write(()=>persist(c,k,x)))return
 if(it)Object.assign(it,x);else c[k].push(x)
 saveLog(c,t+(it?' updated':' added'),p)
 if(t==='Event'){eventID.value=id;go('diamond',c);eventID.value=id}
 if(page.value==='graph')resetView()
 if(inLibrary.value){range.value=c.id;filter.value='All';q.value=''}
 clear()
 }
 say(t+' saved')}
 function download(data,name,type='application/json'){const a=document.createElement('a');a.href=URL.createObjectURL(new Blob([data],{type}));a.download=name;a.click();setTimeout(()=>URL.revokeObjectURL(a.href),10000);menu.value='';say('Exported '+name)}
 const exportJSON=(obj,name)=>download(JSON.stringify(obj,null,2),name+'.json')
 function restore(){if(live||modal.value!=='Reset')return;Object.assign(db,seed());go('dashboard',db.cases[0]);say('Sample data restored')}
 function toggle(v){menu.value=menu.value===v?'':v}
 function showLibrary(p,c){go(p,c);range.value=c.id}
 function togglePref(k){db[k]=!db[k];say('Preferences updated')}
 const matrix=[
 ['Initial Access',[['T1566','Phishing',6],['T1190','Exploit Public-Facing Application'],['T1078','Valid Accounts']]],
 ['Execution',[['T1204','User Execution',5],['T1059','Command and Scripting Interpreter'],['T1053','Scheduled Task']]],
 ['Persistence',[['T1547','Boot or Logon Autostart Execution'],['T1136','Create Account']]],
 ['Discovery',[['T1082','System Information Discovery'],['T1016','System Network Configuration Discovery']]],
 ['Command & Control',[['T1071','Application Layer Protocol',4],['T1090','Proxy',3],['T1105','Ingress Tool Transfer']]],
 ['Exfiltration',[['T1041','Exfiltration Over C2 Channel'],['T1567','Exfiltration Over Web Service']]]
 ]
 const iconOf=p=>pages.find(x=>x[0]===p)?.[1]||'Activity'
 function keydown(e){
 if(m?.dialog)return
 if((e.metaKey||e.ctrlKey)&&e.key.toLowerCase()==='k'){e.preventDefault();openForm('Search')}
 if(e.key==='Escape')clear()}
 onMounted(()=>{route();window.addEventListener('hashchange',route);window.addEventListener('keydown',keydown);document.addEventListener('click',e=>{if(!e.target.closest('.menuhost'))menu.value=''})})
 if(live)watch(()=>[db.showGrid,db.showLabels,db.compact,db.light],([showGrid,showLabels,compact,light])=>{try{localStorage.setItem('wolf-prefs',JSON.stringify({showGrid,showLabels,compact,light}))}catch{storageOk.value=false}})
 else watch(db,()=>{try{localStorage.setItem(key,JSON.stringify(db))}catch{storageOk.value=false}},{deep:true})
 const m=isAdmin?administration({db,page,section,go,download,say}):null
 const intel=live?intelligence({db,page,section,active,go,say,viewer,busy}):null
 const orderedEvents=computed(()=>[...active.value.events].sort((a,b)=>(a.date?Date.parse(a.date):Infinity)-(b.date?Date.parse(b.date):Infinity)))
 const tactics=computed(()=>matrix.map(([k,items])=>[k,items.filter(([id,title])=>matches([k,id,title].join(' ')))]).filter(([,items])=>items.length))
 const ix=live?inferenceDesk({active,page,go,write,saveLog,exportJSON,viewer,busy,say}):null
 const aq=live?automationDesk({page,section,go,db,say}):null
 return {aq,roleIDs,roleText,sameRole,orderedEvents,tactics,ix,intel,m,live,viewer,busy,signOut,cancelDrag,documentFor,pngURL,comparison,second,groupings,db,nav,shapes,pages,group,page,title,pageInfo,types,profiles,statusList,marks,axes,fmt,when,age,short,mat:matrix,iconOf,logs,active,activeCases,list,caseID,section,isCase,inCase,inLibrary,range,summary,ring,statList,spark,roll,within,days,ev,eventID,q,filter,kindFilter,hidden,threadMode,itemName,menu,mobile,compactNav,error,modal,detail,selected,dc,search,searchResults,toast,form,formCase,editIndex,note,storageOk,rows,map,pan,scale,drag,hover,focus,neighbors,visibleNodes,plotted,node,radius,begin,move,stop,zoom,resetView,toggleType,byId,getCase,go,openCase,seeLog,switchCase,inspect,evidence,focusNode,openForm,clear,toggle,submit,comment,download,exportJSON,restore,togglePref,showLibrary,say}
 }})
app.component('IC',{props:{n:String,s:{default:17}},template:'<svg :width="s" :height="s" viewBox="0 0 24 24" class="ico" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true" v-html="path"></svg>',computed:{path(){return shapes[this.n]||shapes.Circle}}})
app.component('Avatar',{props:['i'],setup(){return {profiles}},template:'<span :class="[\'avatar\',\'user\'+i]" :title="profiles[i][1]">{{profiles[i][0]}}</span>'})
app.component('Status',{props:['id'],setup(){return {statusList}},template:'<span :class="[\'status\',\'st\'+id]">{{statusList[id]}}</span>'})
app.mount('#app')
