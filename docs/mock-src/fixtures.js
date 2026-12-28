const types = {
 'Threat Actor':['VenetianMask','#a24c37'],
 'Campaign':['Radar','#856144'],
 'Malware':['Bug','#7b638e'],
 'Infrastructure':['Server','#317873'],
 'Domain':['Globe2','#347488'],
 'Tool':['Wrench','#526e90'],
 'Attack Pattern':['Crosshair','#bb7b2e'],
 'Victim':['Building2','#5b7453']
}
const nav=[
 ['Workspace',[['dashboard','LayoutDashboard','Dashboard'],['cases','FolderOpen','Cases'],['activity','History','Activity Log']]],
 ['Analysis',[['graph','Network','Knowledge Graph'],['diamond','Diamond','Diamond Model'],['threads','GitBranch','Activity Threads'],['matrix','Grid2X2','ATT&CK Matrix']]],
 ['Intelligence',[['entities','Boxes','Entities'],['evidence','Files','Evidence'],['hypotheses','Lightbulb','Hypotheses'],['reports','BookOpen','Reports']]],
 ['Management',[['data','Database','Data Manager'],['settings','Settings','Settings']]]
]
const pages=nav.flatMap(x=>x[1])
const profiles=[['RT','Runa T.','Admin'],['AK','Aki K.','Analyst'],['MS','Mio S.','Analyst'],['YT','Yui T.','Viewer']]
const statusList=['Investigating','In review','Draft','Completed','Archived']
const marks=['Observed','Inferred','Hypothesis']
const axes=[['Adversary','VenetianMask','Threat Actor'],['Capability','Crosshair','Attack Pattern'],['Infrastructure','Server','Infrastructure'],['Victim','Building2','Victim']]
const palettes=Object.keys(types)
const scenarios=[
 ['Kagero Cluster','請求書を装うメールと外部ドメインの関連を調べる。送信者の帰属は未確定。','Kagero','Winter Invoice','Moth Loader','Relay 04','billing.example.org','Doc Viewer','Spearphishing','Aoba Finance','Ash Dropper','mail.example.org','Kita Trading','Relay 07','Invoice lure','請求書メールの受信記録'],
 ['Silent Harbor','港湾関連企業を狙った偽の配送通知について、受信先と中継点を比較する。','Harbor Fox','Parcel Notice','Drift RAT','Gateway 09','port.example.org','Mail Client','Phishing Link','Minato Port','Wave Loader','ship.example.org','Seto Logistics','Relay 11','Delivery notice','配送通知の転送記録'],
 ['Frost Lantern','更新案内を装うメッセージと過去の配信基盤との重複を確認する。','Frost Lantern','Blue Update','Snowfall','Server 31','patch.example.org','Update Client','User Execution','Hoshi Labs','Ice Loader','alert.example.org','Yuki Media','Proxy 02','Update lure','更新通知と配布先一覧'],
 ['Copper Finch','採用を装うメールの送信経路と添付ファイルの共通性を分析する。','Copper Finch','Career Desk','Feather','Relay 19','cv.example.org','CV Reader','Attachment','Kiri Tech','Quill','jobs.example.org','Sora Studio','Proxy 12','Hiring lure','採用メールの一次記録'],
 ['Orchid Drift','展示会の案内メールに関連した事象を再確認した。','Orchid Drift','Expo Pass','Violet','Node 13','expo.example.org','Pass Reader','Spearphishing','Hana Works','Bud','event.example.org','Sakura Design','Node 12','Expo invitation','展示会案内の受信記録'],
 ['Ember Line','申請フォームを装う事象の調査を完了した。','Ember Line','Desk Form','Coal','Node 03','form.example.org','Form Viewer','Phishing Link','Koyo Corp','Cinder','desk.example.org','Mine Works','Node 11','Form lure','フォームへの遷移記録']
]
const positions=[[351,154],[226,76],[511,77],[347,39],[623,147],[104,132],[213,228],[482,231],[613,260],[74,235],[349,270],[82,44]]
const kindOrder=[0,1,2,3,4,5,6,7,2,4,7,3]
const relations=[
 [1,0,'attributed to',1],[0,2,'uses',1],[0,3,'uses',2],[2,4,'contacts',0],[0,6,'uses',1],[0,7,'targets',1],
 [1,5,'uses',0],[1,6,'uses',0],[5,9,'connects to',0],[9,6,'related to',1],[1,11,'uses',0],[3,2,'hosts',1],[2,8,'drops',1],[4,8,'delivers',0],[8,7,'targets',2],[6,10,'targets',2],[6,7,'targets',0],[4,7,'related to',1],[11,5,'hosts',0]
]
function stamp(days=0,hour=10,min=0){
 const d=new Date();d.setDate(d.getDate()-days);d.setHours(hour,min,0,0);return d.toISOString()
}
function seed(){
 const cases=scenarios.map((s,i)=>{
 const labels=s.slice(2,14),num=String(24-i).padStart(3,'0'),start=[2,5,6,8,15,24][i]
 const id='CTI-'+num, owner=i%3
 const evidence=[
  {id:'EV-'+num+'-1',title:s[15],source:'Mail archive / '+id+' §1',text:labels[7]+' 宛ての本文に '+labels[4]+' へのリンクを確認した。受信だけではリンクのクリックや被害発生は確認できない。',date:stamp(start,9,15),author:owner},
  {id:'EV-'+num+'-2',title:'接続記録の照合',source:'Network log / '+id+' §2',text:labels[2]+' の分析記録に '+labels[4]+' との通信が残っている。同じ期間の他の端末については調査中。',date:stamp(start-1,11,24),author:1},
  {id:'EV-'+num+'-3',title:'代替説明の検討',source:'Analyst notes / '+id+' §3',text:labels[3]+' が複数の組織で利用されている可能性がある。インフラの一致だけでは攻撃主体を特定できない。',date:stamp(start-2,8,0),author:2}
 ]
 const nodes=labels.map((name,j)=>({id:'N'+j,name,type:palettes[kindOrder[j]],score:[65,79,85,50,95,76,88,90,72,84,42,58][j],x:positions[j][0],y:positions[j][1],note:['関連性を検討中の活動主体。直接の帰属を示す情報は未確認。','関連する一連の活動を束ねた調査名。','検体の解析メモに記載された名称。','複数の事象で確認された中継点。','メール本文のリンク先。'][j]||''}))
 const edges=relations.map(([a,b,label,m],j)=>({id:'R'+j,from:'N'+a,to:'N'+b,label,mark:marks[m],source:evidence[m===2?2:a===2||b===2?1:0].id,score:m===0?92:m===1?72:40}))
 const events=[
 {id:'E01',name:s[14],date:stamp(start,9,15),phase:'Delivery',axes:['','N6','N4','N7'],source:evidence[0].id,desc:evidence[0].text},
 {id:'E02',name:'Network observation',date:stamp(start-1,11,24),phase:'Command & Control',axes:['N0','N2','N4','N7'],source:evidence[1].id,desc:evidence[1].text},
 {id:'E03',name:'Infrastructure overlap',date:stamp(start-2,8,0),phase:'Analysis',axes:['N0','N8','N3','N10'],source:evidence[2].id,desc:evidence[2].text}
 ]
 return {id,name:s[0],note:s[1],owner,status:[0,1,0,2,3,3][i],date:stamp(start-2,8,15),nodes,edges,evidence,events,
 hypotheses:[{id:'H-'+num,title:labels[0]+' と '+labels[1]+' の帰属関係',text:'共通する通信先は同一主体による運用を示すか。共有サービスによる偶然の一致も考慮する。',status:'Open',support:[evidence[1].id],counter:[evidence[2].id]}],
 reports:[{id:'REP-'+num,title:s[0]+' — Initial assessment',text:s[1]+'\n\n'+evidence[0].text+'\n\n'+evidence[2].text,status:i>3?'Reviewed':'Draft',author:owner,date:stamp(start-2,8,5)}],comments:[]}
 })
 const logs=[['Evidence added','evidence',0,0],['Case updated','cases',1,1],['Relationship reviewed','graph',0,2],['Report drafted','reports',2,0],['Hypothesis added','hypotheses',3,1],['Event added','threads',1,1],['Case created','cases',4,2],['Case closed','cases',5,2]].map(([what,key,c,who],i)=>({what,key,who,id:cases[c].id,date:new Date(Date.now()-[12,38,94,192,360,1400,21000,32000][i]*60000).toISOString()}))
 return {cases,logs,seen:false,showLabels:true,showGrid:true,compact:false}
}
