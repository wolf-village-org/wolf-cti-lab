// The Go evaluator reads the same immutable revision as the workspace.
// In-flight responses cannot replace a newer question or another case.
function inferenceDesk({active,page,go,write,saveLog,exportJSON,viewer,busy,say}){
 const questions=['攻撃主体','能力','インフラ','被害対象']
 const modes={match:'同じ登録IDか',feature:'登録IDに含まれるか',thread:'イベントは発生するか',group:'同じ活動群に分類できるか'}
 const labels={necessary:'Yes',refuted:'No',openQuestion:'Open',inconsistent:'Conflict'}
 const events=()=>active.value.events
 const find=id=>events().find(e=>e.id===id)
 const entity=id=>active.value.nodes.find(n=>n.id===id)?.name||id
 const members=(e,i)=>e?.members?.[i]||[]
 let seq=0,controller, timer
 const ix=reactive({
  result:null,error:'',loading:false,trail:[],historyError:'',
  get changes(){
   if(!ix.first||!['feature','match'].includes(ix.mode))return []
   const m=ix.model
   return ix.trail.flatMap(h=>{
    const x=h.Checks.find(c=>c.Role===m.Role&&(m.Mode==='feature'?c.Left===m.Left&&c.Entity===m.Entity:((c.Left===m.Left&&c.Right===m.Right)||(c.Left===m.Right&&c.Right===m.Left))))
    return x?[{rev:h.Revision,policy:h.Policy,observed:labels[x.Strict],expanded:labels[x.Expanded]}]:[]
   })
  },mode:'match',view:'diamond',left:'',right:'',axis:2,target:'',
  inferred:false,excluded:[],conditions:[],rules:[],from:'',to:'',relation:'required',
  confidence:80,threshold:80,changed:false,modes,entity,
  get first(){return find(ix.left)},
  get other(){return find(ix.right)},
  get paired(){return ix.mode==='match'||ix.mode==='group'},
  get role(){return axes[ix.axis][0]},
  get ids(){return members(ix.first,ix.axis)},
  get verdict(){
   const d=ix.result
   if(!d)return ''
   return ix.mode==='group'?(d.Assigned?'Assigned':'Unassigned'):labels[d.Verdict]
  },
  get tone(){
   if(!ix.result)return ''
   return ix.mode==='group'?(ix.result.Assigned?'necessary':'openQuestion'):ix.result.Verdict
  },
  get prompt(){
   const role=questions[ix.axis]
   if(ix.mode==='thread')return (ix.first?.name||'')+' は発生するか'
   if(ix.mode==='feature')return role+'に「'+entity(ix.target)+'」が含まれるか'
   if(ix.mode==='group')return role+'を基準に '+ix.right+' を '+ix.left+' と同じ群に含められるか'
   return '2件の'+role+'の登録IDは一致するか'
  },
  get explanation(){
   const d=ix.result
   if(!d)return ''
   if(ix.mode==='group'){
    if(d.Assigned)return '基準のIDが一致し、提案の確信度も基準値を満たします。'
    if(d.Verdict==='openQuestion')return '基準に使える記録がそろっていません。'
    return d.Verdict==='refuted'?'基準のIDが異なります。':'提案の確信度が基準値を下回ります。'
   }
   if(ix.mode==='thread')return ({necessary:'すべての候補で発生します。',refuted:'発生する候補はありません。',openQuestion:'発生する場合と、発生しない場合が残ります。',inconsistent:'すべての条件を満たす候補はありません。'})[d.Verdict]
   if(d.Verdict==='openQuestion'){
    const rows=ix.paired?[ix.first,ix.other]:[ix.first]
    const missing=rows.filter(e=>!members(e,ix.axis).length)
    if(missing.length)return missing.map(e=>e.id).join('・')+' に'+questions[ix.axis]+'の記録がありません。'
    if(rows.some(e=>e.claims[ix.axis].mark==='Hypothesis'))return '仮説として登録された項目は判定に使いません。'
    if(!ix.inferred&&rows.some(e=>e.claims[ix.axis].mark==='Inferred'))return questions[ix.axis]+'は推定を含むため、観測記録だけでは判定できません。'
    return 'この項目の判定に必要な根拠が外れています。'
   }
   if(ix.mode==='feature')return d.Positive?'選択したIDが記録されています。':'この項目に選択したIDの記録はありません。'
   return d.Positive?'両方の記録で'+questions[ix.axis]+'のIDが一致します。':'2件で'+questions[ix.axis]+'の登録IDが異なります。'
  },
  get sources(){
   const ids=new Set((ix.paired?[ix.first,ix.other]:[ix.first]).flatMap(e=>e?.claims[ix.axis].sources||[]))
   return active.value.evidence.filter(x=>ids.has(x.id))
  },
  get model(){
   if(!ix.first)return null
   if(ix.mode==='thread')return {Mode:'thread',Left:ix.left,Present:events().filter((e,i)=>ix.conditions[i]==='yes').map(e=>e.id),Absent:events().filter((e,i)=>ix.conditions[i]==='no').map(e=>e.id),Gates:ix.rules.map(x=>({...x}))}
   const m={Mode:ix.mode,Left:ix.left,Role:ix.role,Inferred:ix.inferred,Exclude:ix.sources.filter(s=>ix.excluded.includes(s.id)).map(s=>s.id)}
   if(ix.paired)m.Right=ix.right
   else m.Entity=ix.target
   if(ix.mode==='group'){m.Confidence=ix.confidence;m.Threshold=ix.threshold}
   return m
  },
  start(id){
   ix.left=find(id)?.id||events()[0]?.id||''
   ix.right=events().find(e=>e.id!==ix.left)?.id||''
   ix.mode=ix.right?'match':active.value.nodes.length?'feature':'thread'
   ix.view=ix.right?'compare':'diamond'
   ix.from=ix.left;ix.to=ix.right
   ix.excluded=[];ix.rules=[];ix.conditions=events().map(()=>'any')
   ix.inferred=false;ix.confidence=80;ix.threshold=80
   const best=[0,2,1,3].find(i=>members(ix.first,i).length&&(!ix.right||members(ix.other,i).length))
   ix.selectAxis(best??0)
  },
  selectAxis(i){ix.axis=i;ix.target=ix.ids[0]||active.value.nodes[0]?.id||''},
  changeEvent(){
   if(ix.left===ix.right)ix.right=events().find(e=>e.id!==ix.left)?.id||''
   ix.selectAxis(ix.axis)
  },
  setMode(m){
   ix.mode=m
   ix.view=ix.paired?'compare':'diamond'
  },
  names(e,i){return members(e,i).map(entity).join(' · ')||'Unknown'},
  addRule(){
   if(!ix.from||!ix.to||ix.from===ix.to)return
   ix.rules.push({From:ix.from,To:ix.to,Mode:ix.relation})
  },
  get report(){
   if(!ix.result)return ''
   const d=ix.result
   const lines=['WOLF CTI Lab  /  Inference v1',d.Case+' · Rev. '+d.Revision+' · '+active.value.name,ix.prompt,ix.verdict+' — '+ix.explanation,'']
   if(ix.mode==='thread'){
    for(const e of events())lines.push(e.id+' · '+e.name)
    for(const name of ['Yes','No'])if(d[name])lines.push(name+' · '+(d[name].join(', ')||'∅'))
    lines.push('Compatible sets · '+d.Candidates+' / Positive · '+d.Positive)
   }else{
    for(const e of ix.paired?[ix.first,ix.other]:[ix.first])lines.push(e.id+' · '+e.name+' / '+ix.role+' · '+ix.names(e,ix.axis)+' ['+members(e,ix.axis).join(', ')+'] · '+e.claims[ix.axis].mark)
    if(ix.paired)lines.push('Matching roles · '+d.Matches+'/'+d.Dimensions+' / Comparable · '+d.Known.length)
    lines.push('採用した根拠 · '+(d.Sources.join(', ')||'—'),'登録IDの比較です。実世界の帰属を保証するものではありません。')
   }
   lines.push('','Model · diamond/v1',JSON.stringify(d.Model))
   return lines.join('\n')
  },
  download(){if(ix.result)exportJSON({engine:'diamond/v1',...ix.result,summary:ix.report},active.value.id+'-r'+ix.result.Revision+'-inference')},
  async save(){
   const c=active.value,d=ix.result
   if(!d||viewer||busy.value||c.rev!==d.Revision||c.id!==d.Case)return
   const item={id:'IX-'+crypto.randomUUID(),date:new Date().toISOString(),title:'Inference · '+ix.verdict+' / '+ix.prompt,text:ix.report,status:'Draft'}
   if(!await write(()=>persist(c,'reports',item)))return
   c.reports.push(item);saveLog(c,'Inference report saved','reports')
   go('reports',c)
   say('レポートを保存しました')
  }
 })
 watch(()=>page.value==='inference'?[active.value.id,active.value.rev]:null,async(key,old,cleanup)=>{
  ix.trail=[];ix.historyError=''
  if(!key)return
  let valid=true
  cleanup(()=>{valid=false})
  try{
   const rows=await request('automation/checks/'+encodeURIComponent(key[0]))
   if(valid)ix.trail=rows.filter(h=>h.Revision<=key[1])
  }catch(e){if(valid)ix.historyError=e.message}
 })
 watch(()=>page.value==='inference'?JSON.stringify([active.value.id,active.value.rev,ix.model]):'',key=>{
  controller?.abort();clearTimeout(timer)
  const turn=++seq
  ix.result=null;ix.error='';ix.loading=false
  if(!key||!ix.first)return
  if(ix.mode==='thread'&&events().length>16){ix.error='発生集合の列挙は16件までです。';return}
  if(ix.mode==='group'&&![ix.threshold,ix.confidence].every(n=>Number.isInteger(n)&&n>=0&&n<=100)){ix.error='0〜100の整数を指定してください。';return}
  const [id,rev,m]=JSON.parse(key)
  ix.loading=true
  timer=setTimeout(async()=>{
   controller=new AbortController()
   try{
    const query=new URLSearchParams({rev,model:JSON.stringify(m)})
    const r=await fetch('/api/v1/cases/'+encodeURIComponent(id)+'/inference?'+query,{signal:controller.signal,headers:{'X-Wolf':'1'},redirect:'error'})
    const d=await r.json()
    if(!r.ok)throw Error(d.error||'計算できませんでした。')
    if(turn===seq&&d.Case===id&&d.Revision===rev)ix.result=d
   }catch(e){if(turn===seq)ix.error=e.message}
   finally{if(turn===seq)ix.loading=false}
  },75)
 },{flush:'sync'})
 return ix
}
