function automationDesk({page,section,go,db,say}){
 const labels={necessary:'Yes',refuted:'No',openQuestion:'Open',inconsistent:'Conflict'}
 const names={review:'Review',held:'Review',manual:'Manual',auto:'Auto',dismissed:'Dismissed',inbox:'Inbox'}
 const bucket=x=>['review','held'].includes(x.Status)?'Review':x.Revision?'Registered':names[x.Status]
 let seq=0
 const desk=reactive({
  labels,names,bucket,state:null,tab:'Review',selected:null,article:null,doc:null,history:[],pending:false,loading:false,error:'',query:'',
  get items(){return desk.state?.Items||[]},
  get tabs(){return ['Review','Registered','Inbox','Dismissed'].map(k=>({k,count:desk.items.filter(v=>bucket(v)===k).length}))},
  get rows(){return desk.items.filter(v=>bucket(v)===desk.tab&&('RSS-'+v.Doc+' '+v.Title).toLowerCase().includes(desk.query.trim().toLowerCase()))},
  get current(){return desk.items.find(x=>x.Doc===desk.selected)},
  get reviewing(){return desk.current&&bucket(desk.current)==='Review'},
  get id(){return 'RSS-'+desk.selected},
  get events(){return (desk.doc?.Events||[]).map(e=>({id:e.ID,name:e.Name,fields:axes.map(([key,icon])=>{
   const f=e[key],entity=desk.doc.Entities?.find(v=>v.ID===f.Entities?.[0])
   return {key,icon,value:entity?.Name,kind:titleCase(f.Kind||'unknown'),quote:desk.doc.Evidence?.find(v=>v.ID===f.Evidence?.[0])?.Excerpt,why:f.Reason}
  })}))},
  prior(i,x,policy='Expanded'){
   const prev=desk.history[i+1]?.Checks.find(y=>['Left','Right','Role','Entity'].every(k=>y[k]===x[k]))
   return prev&&prev[policy]!==x[policy]?labels[prev[policy]]:null
  },
  date(v){return v?new Date(v).toLocaleString('ja-JP',{month:'numeric',day:'numeric',hour:'2-digit',minute:'2-digit'}):'—'},
  async select(v){
   const token=++seq
   desk.selected=v?.Doc;desk.article=null;desk.doc=null;desk.history=[];desk.error='';desk.loading=!!v
   if(!v)return
   const id='RSS-'+v.Doc
   try{
    const [article,doc,history]=await Promise.all([request('intel/articles/'+v.Doc),v.Revision?request('cases/'+id+'?rev='+v.Revision):null,v.Revision?request('automation/checks/'+id):[]])
    if(token!==seq)return
    desk.article=article;desk.doc=doc||article.Doc
    desk.history=history.filter(x=>x.Revision<=v.Revision)
   }catch(e){if(token===seq)desk.error=e.message}
   finally{if(token===seq)desk.loading=false}
  },
  choose(tab){
   desk.tab=tab;desk.query='';desk.select(desk.rows[0])
  },
  open(p,id=desk.id){
   const c=db.cases.find(v=>v.id===id)
   if(!c||id===desk.id&&c.rev!==desk.current.Revision){location.hash='#'+p+'/'+id;location.reload()}
   else go(p,c)
  },
  async update(action='',focus){
   if(desk.pending)return
   desk.pending=true;desk.error=''
   const x=desk.current
   try{
    const body={Action:action,Version:['configure','run'].includes(action)?desk.state?.Version:x?.Version,Enabled:!desk.state?.Enabled,Doc:x?.Doc,Revision:x?.Revision}
    desk.state=action?await request('automation','POST',JSON.stringify(body)):await request('automation')
    let wanted=desk.items.find(v=>v.Doc===(focus||x?.Doc))
    if(action==='draft'&&wanted?.Revision){desk.open('diamond','RSS-'+wanted.Doc);return}
    if(focus&&wanted){desk.query='';desk.tab=bucket(wanted)}
    if(action&&action!=='configure')say(action==='run'?'保存済みの記事を再判定しました':'レビューを更新しました')
    await desk.select(desk.rows.find(v=>v.Doc===wanted?.Doc)||desk.rows[0])
   }catch(e){desk.error=e.message}
   finally{desk.pending=false}
  }
 })
 watch(()=>[page.value,section.value],()=>{
  if(page.value==='review'){
   desk.tab='Review';desk.query='';desk.selected=null
   desk.update('',Number(section.value.replace(/^RSS-/,'')))
  }else ++seq
 })
 return desk
}
