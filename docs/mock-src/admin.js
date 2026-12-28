const adminTabs=[
 ['members','Users','Members'],['storage','HardDrive','Storage'],['retention','CalendarClock','Retention Policies'],
 ['backups','ArchiveRestore','Backup & Restore'],['audit','ScrollText','Audit Logs'],['feeds','Rss','Data Sources'],['settings','Settings','Settings']
]
function administration({db,page,section,go,download,say}){
 const api='admin/'
 const m=reactive({
  tabs:adminTabs,data:null,loading:false,error:'',dialog:'',form:{},dialogError:'',policy:{},
  memberQuery:'',role:'All roles',query:'',category:'All events',offset:0,output:null,
  get tab(){return section.value},
  get members(){return m.data.Members.filter(v=>(m.role==='All roles'||m.role===v.Role)&&
    [v.ID,v.Label,v.Role,v.Status].join(' ').toLowerCase().includes(m.memberQuery.trim().toLowerCase()))},
  get records(){return m.data.Logs.filter(r=>(m.category==='All events'||r.Action.split('.')[0]===m.category)&&
   Object.values(r).join(' ').toLowerCase().includes(m.query.toLowerCase().trim()))},
  get pending(){return m.data.Members.filter(v=>v.Status==='pending').length},
  get archiveSize(){return m.data.Backups.reduce((sum,f)=>sum+f.Bytes,0)},
  get total(){const s=m.data.Storage;return s.Database+s.WAL+s.SHM+m.archiveSize},
  get parts(){const s=m.data.Storage;return [
   ['Database',s.Database,'#a14d37','SQLite'],['Write-ahead log',s.WAL,'#377773','WAL'],
   ['Shared memory',s.SHM,'#b4833b','SHM'],['Snapshots',m.archiveSize,'#806588','Backups & copies']]},
  get chart(){let x=0;return 'conic-gradient('+m.parts.map(([,size,tone])=>{const start=x;x+=100*size/(m.total||1);return tone+' '+start+'% '+x+'%'}).join(',')+')'},
  get changed(){return ['Backups','Versions','Comments'].some(k=>m.data.Policy[k]!==m.policy[k])},
  get intervals(){const s=m.data.Storage;return [
   ['Backups','Database snapshots','Archive',m.data.Backups.length,m.data.Backups.filter(m.due).length],
   ['Versions','Case history','History',s.Past,s.ReviewVersions],
   ['Comments','Comments','MessageSquare',s.Comments,s.ReviewComments]]},
  get reviewCount(){return m.intervals.reduce((sum,x)=>sum+x[4],0)},
  due(f){return m.data.Policy.Backups>0&&Date.now()-Date.parse(f.Created)>=m.data.Policy.Backups*86400000},
  size(n){let i=0;while(n>=1024&&i<4){n/=1024;i++}return n.toLocaleString('en-US',{maximumFractionDigits:2})+' '+['B','KiB','MiB','GiB','TiB'][i]},
  time(t){const date=new Date(t.includes('T')?t:iso(t));return date.toLocaleString('sv-SE',{hour12:false})},
  roleName:titleCase,
  label(id){return m.data.Members.find(v=>v.ID===id)?.Label|| (id==='local'?'Local user':'GitHub #'+id)},
  switchTab(k){go('management',null,k)},
  resetPolicy(){m.policy={...m.data.Policy}},
  async fetchData(){
   m.data=await request(api+'overview')
   m.data.Members.sort((a,b)=>Number(b.ID===db.me.ID)-Number(a.ID===db.me.ID))
   m.resetPolicy()
   m.offset=0
  },
  async refresh(){
   if(m.loading)return
   m.loading=true;m.error=''
   try{await m.fetchData()}catch(e){m.error=e.message;m.data=null}
   finally{m.loading=false}
  },
  async open(kind,row){
   m.form=row?{...row}:{ID:'',Label:'',Role:'viewer',Status:'pending',Version:0}
   m.dialogError='';m.dialog=kind
   await nextTick()
   const dialog=document.querySelector('#adminDialog')
   if(dialog&&!dialog.open)dialog.showModal()
  },
  close(){if(!m.loading){m.dialog='';m.dialogError=''}},
  async save(){
   if(m.loading)return
   m.loading=true;m.error='';m.dialogError=''
   let done=''
   try{
    if(m.dialog==='member'){
     const {ID,Label,Role,Status,Version}=m.form
     if(!/^[1-9][0-9]{0,18}$/.test(ID))throw Error('GitHub の数値IDを入力してください。')
     await request(api+'members/'+ID,'PUT',JSON.stringify({Label,Role,Status,Version}))
     m.memberQuery='';m.role='All roles'
     done=Version?'Member updated':'Pending member added'
    }else if(m.tab==='retention'){
     await request(api+'policy','PUT',JSON.stringify(m.policy))
     done='Review intervals saved'
    }else{
     const action=m.dialog, name=m.form.Name||''
     const body=JSON.stringify({Action:action,Name:name})
     if(action==='download'){
      const r=await fetch('/api/v1/admin/backup',{method:'POST',headers:{'X-Wolf':'1'},body,redirect:'error'})
      if(!r.ok)throw Error((await r.json()).error||'Download failed')
      download(await r.blob(),name,'application/octet-stream')
     }else{
      const result=await request(api+'backup','POST',body)
      m.output={...result,action}
      done=({restore:'Restore copy ready',create:'Backup created',verify:'Integrity check passed'})[action]
     }
    }
    m.dialog=''
    if(done)say(done)
    try{await m.fetchData()}catch(e){m.data=null;m.error='保存後の再読込に失敗しました。'+e.message}
   }catch(e){if(m.dialog)m.dialogError=e.message;else m.error=e.message}
   finally{m.loading=false}
  }
 })
 watch([()=>m.query,()=>m.category],()=>m.offset=0)
 watch(page,p=>{if(p==='management')m.refresh();else{m.dialog='';m.output=null}})
 watch(section,()=>{m.dialog='';m.error='';if(m.data)m.resetPolicy()})
 return m
}
