const $=s=>document.querySelector(s)
const root=$('#app'), main=$('#main'), overlay=$('#overlay')
const esc=s=>String(s??'').replaceAll('&','&amp;').replaceAll('<','&lt;').replaceAll('>','&gt;').replaceAll('"','&quot;').replaceAll("'","&#39;")
const paths={
 todo:'M20 11v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2h10 M8 11l4 4L21 5',
 projects:'M3 6a2 2 0 0 1 2-2h5l2 3h7a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z M3 10h18',
 stats:'M4 20V10h3v10zM11 20V4h3v16zM18 20v-7h3v7z',
 gym:'M6 7l11 11M4 9l5-5M15 20l5-5M2 6l4-4M18 22l4-4M4 4l2 2M18 18l2 2M3 11l8-8M13 21l8-8',
 run:'M14 4a1.6 1.6 0 1 0 3.2 0 1.6 1.6 0 1 0-3.2 0M4 10l4-3 5 1 3 4h5M13 8l-4 7 6 2 1 5M10 14l-4 5H2',
 bills:'M3 6h16v14H3zM3 6l13-3v3M21 11h-7v4h7z',
 budget:'M12 3a9 9 0 1 0 9 9h-9zM15 2v7h7A8 8 0 0 0 15 2',
 course:'M12 6Q7 3 2 5v14q5-2 10 1 5-3 10-1V5q-5-2-10 1v14',
 study:'M3 10a9 9 0 1 1 1 7M3 4v6h6M12 7v5l3 2',
 menu:'M3 6h18M3 12h18M3 18h18',side:'M3 4h18v16H3zM10 4v16',
 phone:'M8 2h8q2 0 2 2v16q0 2-2 2H8q-2 0-2-2V4q0-2 2-2zM11 18h2',
 monitor:'M3 4h18v13H3zM8 21h8M12 17v4',
 more:'M5 12h.1M12 12h.1M19 12h.1',down:'M6 9l6 6 6-6',right:'M9 6l6 6-6 6',back:'M15 6l-6 6 6 6',
 plus:'M12 5v14M5 12h14',close:'M6 6l12 12M18 6 6 18',check:'M4 12l5 5L20 6',
 date:'M4 5h16v16H4zM8 3v4m8-4v4M4 10h16M8 14h2m4 0h2',
 search:'M17 10.5a6.5 6.5 0 1 1-13 0 6.5 6.5 0 1 1 13 0M16 16l5 5',
 filter:'M3 4h18v2l-7 8v6l-4 1v-7L3 6z',sort:'M4 6h11M4 11h8M4 16h5M18 5v15l-3-3m3 3 3-3',
 group:'M4 4h16v4H4zM4 12h16v8H4z',columns:'M3 4h18v16H3zM9 4v16m6-16v16',
 edit:'M4 15 16 3l5 5L9 20l-6 1zM13 6l5 5',save:'M4 3h13l4 4v14H4zM8 3v6h8V3M8 21v-7h9v7',
 open:'M14 3h7v7m0-7-9 9M10 5H4v15h15v-6',
 note:'M4 4h16v13h-9l-5 4v-4H4zM8 9h8M8 12h4',trash:'M3 6h18M9 6V3h6v3M6 6l1 15h10l1-15M10 10v7m4-7v7',
 reset:'M3 5v6h6M3 11a9 9 0 1 1 2 7', text:'M5 6h14M5 11h14M5 16h9',tag:'M3 4h9l9 9-8 8-10-10zM8 8h.2',
 flag:'M5 21V4h8l1 2h6v10h-7l-1-2H5',expand:'M4 10V4h6m4 0h6v6m0 4v6h-6m-4 0H4v-6',
 link:'M9 9l4-4a4 4 0 0 1 6 6l-4 4m0-6-6 6m0-6-4 4a4 4 0 0 0 6 6l4-4'
}
const icon=(id,size=16)=>`<svg width="${size}" height="${size}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="${id==='more'?3.6:1.8}" stroke-linejoin="round" stroke-linecap="round" aria-hidden="true"><path d="${paths[id]||paths.stats}"/></svg>`
const btn=(act,txt,ic='',cls='',label='')=>`<button type="button" class="${cls}" data-act="${act}" ${label?`title="${esc(label)}" aria-label="${esc(label)}"`:''}>${ic?icon(ic):''}${txt}</button>`
const ib=(act,ic,label,cls='')=>btn(act,'',ic,'icon '+cls,label)
const badge=(id,color)=>`<span class="badge" style="--color:${color}">${icon(id,15)}</span>`
const mini=()=>matchMedia('(max-width: 720px)').matches||root.classList.contains('mobile')
const folded=i=>icon(collapsed.has(i)?'right':'down',15)
const groupsNav=[['事项',['todo','projects','stats']],['运动',['gym','run','sportStats']],['账单',['bills','budget','moneyStats']],['单词',['course','study']]]
const navColors={todo:'#4779fa',projects:'#f1a13c',stats:'#8165e8',gym:'#20b28f',run:'#3e9ce6',sportStats:'#8a75e9'}
let narrow=false, search=false, timer, undo, editor, lastFocus, mode='new'
function sidebar() {
  $('#sidebar').innerHTML=`<div class="brand"><img src="logo.svg" alt=""><b>个人助理</b>${ib('sidebar',mini()?'close':'side','收起导航')}</div>
  <nav>${groupsNav.map(([g,ids],i)=>`<section class="navgroup">
    ${btn('folder:'+i,g,navClosed.has(i)?'right':'down','folder')}
    ${navClosed.has(i)?'':ids.map(id=>`<button type="button" class="navitem ${id===page?'active':''}" data-act="go:${id}" ${i>1?'disabled title="后续开放"':''}>${badge(id,navColors[id]||'#afb6c2')}${pages[id]}${id==='todo'?`<small>${active(tasks).filter(t=>!t.done&&t.day).length}</small>`:''}</button>`).join('')}
  </section>`).join('')}</nav><footer><span class="demo"><i></i>示例数据</span>${ib('reset','reset','重置设计稿')}</footer>`
}
function header(){
  let m=mini(), title=pages[page]
  $('#preview').innerHTML=root.classList.contains('mobile')?btn('mobile','返回桌面','monitor','outline'):''
  return `<header>${(m||narrow)?ib('sidebar','menu','展开导航'):''}
    ${m?btn('sidebar',title,'','mobile-title'):`<h1>${badge(page,navColors[page])}${title}</h1>`}
    <div class="push"></div>
    ${m?(page==='gym'?btn('new','训练','plus','primary'):tabs[page]?ib('search','search','查找'): ''):`<span class="date">${icon('date')}${fmt(today)}</span><em></em>${btn('mobile','手机预览','phone','device')}`}
  </header>`
}
function tabbar(){
  const names=[...tabs[page],...saved[page].map(v=>v.name)]
  return `<div class="tabs"><div class="tabscroll">${names.map((name,i)=>btn('tab:'+i,esc(name)+(mini()?'':`<small>${rows(i,saved[page][i-tabs[page].length]?.view||firstView()).length}</small>`),'',i===tab?'current':'')).join('')}</div>
  ${mini()?ib('views','down','显示全部视图'):btn('new','新建','plus','primary')}</div>`
}
const filterCount=()=>['pid','pri','status','period','cat'].filter(k=>view[k]!=='').length
function tools(){
  const fixed=!customizable(), group=groupKey()
  const k={today:'计划日期',pid:'项目',finished:'完成日期',cat:'分类',day:'计划日期',pri:'优先级',none:''}
  const t=filterCount()
  return `<div class="tools">
    ${btn('filter',t?'筛选 · '+t:'筛选','filter',t?'lit':'')}
    ${btn('sort','排序','sort',view.sort?'lit':'')}
    ${btn('group',k[group]?'分组 · '+k[group]:'分组','group',k[group]?'lit':'')}
    ${mini()?'':btn('columns','字段配置','columns',view.cols?'lit':'')}
    <div class="push"></div>
    ${!mini()?ib('search','search','查找',search?'lit':''):''}
    ${!fixed&&!mini()?btn('save','另存为视图','save','outline blue'):''}
    ${ib('options','more','更多操作')}
  </div>${search?`<div class="searchbar">${icon('search')}<input id="query" aria-label="查找" placeholder="查找名称、项目或备注" value="${esc(view.query)}">${ib('search','close','清除并关闭')}</div>`:''}`
}
function pname(p){
  return `<span class="project-link" style="--color:${colors[(p.id-1)%6]}">${icon('projects',15)}<span>${esc(p.name)}</span></span>`
}
const tag=(text,i)=>`<span class="tag c${i}">${esc(text)}</span>`
const priorityTag=n=>`<span class="tag c${[0,1,2,4,0,3,5][n]}"><i class="bars"><i></i><i style="opacity:${n<5?1:.3}"></i><i style="opacity:${n<4?1:.3}"></i></i>${priority[n]}</span>`
const tick=t=>btn('toggle:'+t.id,'',t.done?'check':'','tick '+(t.done?'checked':''),(t.done?'取消完成 ':'完成 ')+t.name)
function cell(t,key) {
  const p=isProject()?t:project(t.pid)
  const value=key==='pid'?pname(p):key==='cat'?esc(categories[p.cat]):key==='pri'?priorityTag(t.pri):key==='status'?tag(t.done?'已完成':'进行中',t.done?3:0):esc(t[key])
  if(key==='done')return tick(t)
  if(key==='cat'&&!isProject())return `<span class="cut">${value}</span>`
  return btn('edit:'+t.id+':'+key,`<span class="cut">${value||'<span class="mute">—</span>'}</span>`,'','cellbtn',labels[key]+' · '+(key==='pid'?p.name: key==='pri'?priority[t.pri]:key==='cat'?categories[p.cat]:key==='status'?t.done?'已完成':'进行中':t[key]||'点击编辑'))
}
function groupTitle(v,i){
  const key=groupKey()
  if(key==='pid')return pname(project(v))
  if(key==='pri')return priorityTag(v)
  if(key==='cat')return tag(categories[v],i%5)
  return tag(fmt(v),[0,3,4,2,5][i%5])+(v===today?'<span class="today">今天</span>':'')
}
function empty(msg='暂无匹配的记录',action='clear',label='清除筛选'){
  return `<div class="empty">${icon('group',34)}<b>${msg}</b>${action?btn(action,label,'','outline'):''}</div>`
}
function table(){
  const list=rows(), key=groupKey(), m=mini()
  if(!list.length)return filterCount()||view.query?empty():empty('还没有记录','new','新建')
  const cols=view.cols||defaults[page][Math.min(tab,tabs[page].length-1)]
  const widths={name:'minmax(214px,1.45fr)',done:'82px',pid:'minmax(130px,.85fr)',cat:'minmax(110px,.7fr)',pri:'112px',note:'minmax(155px,1.2fr)',after:'minmax(170px,1fr)',status:'135px'}
  const template=cols.map(k=>widths[k]||'145px')
  const min=template.reduce((v,w)=>v+parseInt(w.replace('minmax(','')),46)
  const fieldIcon={name:'text',done:'todo',pid:'link',cat:'tag',pri:'flag',day:'date',finished:'date',status:'tag'}
  const head=m?'':`<div class="grid head"><div>#</div>${cols.map(k=>`<div class="${k}">${icon(fieldIcon[k]||'text',14)}${labels[k]}</div>`).join('')}</div>`
  return `<div class="table" style="--min:${min}px;--cols:46px ${template.join(' ')}">${head}${grouped(list).map(([v,records],i)=>{
    const id='g'+i
    return `<section class="block">${key==='none'?'':btn('fold:'+id,folded(id)+groupTitle(v,i)+`<small>${records.length} 条</small>`,'','ghead')}
    ${collapsed.has(id)&&key!=='none'?'':records.map((t,n)=>m?
      `<article class="card" data-act="detail:${t.id}">${!isProject()?tick(t):''}<div class="cardbody"><strong>${esc(t.name)}</strong><div class="meta">${isProject()?tag(t.done?'已完成':'进行中',t.done?3:0)+esc(categories[t.cat]):pname(project(t.pid))+priorityTag(t.pri)}</div>${t.note?`<p>${esc(t.note)}</p>`:''}</div>${ib('detail:'+t.id,'right','打开详情')}</article>`:
      `<div class="grid row" data-act="detail:${t.id}">${btn('detail:'+t.id,`<span>${n+1}</span>${icon('open',15)}`,'','index','打开详情 · '+t.name)}${cols.map(k=>`<div class="${k}">${cell(t,k)}</div>`).join('')}</div>`).join('')}
    </section>`
  }).join('')}</div>`
}

function gymPage(){
  const all=active(workouts).sort((a,b)=>b.date.localeCompare(a.date)||b.id-a.id)
  const m=mini(), parts=all.map(w=>{
    const exs=active(w.ex).filter(e=>!selectedMuscles.length||selectedMuscles.includes(e.muscle))
    if(selectedMuscles.length&&!exs.length)return ''
    const cats=[...new Set(exs.map(e=>muscles[e.muscle]))]
    const t=task(w.tid), id='w'+w.id
    const max=Math.max(0,...exs.map(e=>active(e.sets).length))
    const count=expanded?Math.max(6,max+1):6
    const sets=Array.from({length:count},(_,i)=>i)
    return `<section class="block training">
      <div class="whead">${btn('fold:'+id,folded(id)+`<b>${fmt(w.date)}</b>`+(!m?esc(cats.join('、'))+`<span class="cut">${esc(t.note)}</span>`:''),'','ghead')}${ib('work:'+w.id,'edit','编辑训练')}</div>
      ${collapsed.has(id)?'':`<div class="matrix" style="--count:${count}">
        ${m?'':`<div class="exrow head"><span>动作</span><span>分类</span><span>备注</span>${sets.map(i=>`<span>第 ${i+1} 组</span>`).join('')}</div>`}
        ${exs.map(e=>{
          const ss=active(e.sets)
          const add=btn('set:'+e.id,'添加分组','plus','addrow')
          if(m)return `<div class="exercise">${btn('exercise:'+w.id+':'+e.id,`<b>${esc(e.name)}</b>${tag(muscles[e.muscle],3)}<small>${esc(e.note)}</small>`,'','exname')}
          <div class="setrow sub"><span>重量 kg</span><span>次数</span><span>备注</span></div>
          ${ss.map(s=>btn('set:'+e.id+':'+s.id,`<span>${esc(s.weight)}</span><span>${esc(s.reps||'—')}</span><span>${esc(s.note||'—')}</span>`,'','setrow')).join('')}
          ${add}</div>`
          return `<div class="exrow">${[esc(e.name),tag(muscles[e.muscle],3),esc(e.note)||'—'].map(text=>btn('exercise:'+w.id+':'+e.id,text,'','excell')).join('')}${sets.map(i=>{
            const s=ss[i]
            return s?btn('set:'+e.id+':'+s.id,esc(s.weight)+(s.reps?' × '+esc(s.reps):'')+(s.note?icon('note',13):''),'','setcell',s.note||'编辑分组'):i===ss.length?ib('set:'+e.id,'plus','添加分组','setcell blue'):'<span></span>'
          }).join('')}</div>`
        }).join('')}</div>
        <div class="addline">${btn('exercise:'+w.id,'添加动作','plus','addrow')}${!m&&max>=6?btn('expand',expanded?'收起至 6 组':max>6?'展开其余 '+(max-6)+' 组':'添加更多组','columns','blue'):''}</div>`}
    </section>`
  }).join('')
  return `<div class="tools gymtools">${btn('muscles',selectedMuscles.length?selectedMuscles.map(c=>muscles[c]).join('、'):'筛选分类','filter',selectedMuscles.length?'lit':'')}${selectedMuscles.length?ib('allmuscles','close','清空分类筛选'):''}<div class="push"></div>${m?'':btn('new','新建训练','plus','primary')}</div><div class="scroll gymview">${parts||empty('暂无匹配的训练','allmuscles','查看全部')}</div>`
}
function charts(){
  return `<div class="scroll charts"><div class="date">${icon('date')}最近 26 周 · ${weekStart(shift(-25*7))} 至 ${today}</div>${[6,7].map((pid,j)=>{
    const data=weekly(pid), top=Math.max(4,Math.ceil(Math.max(...data.map(d=>d.count))/4)*4), color=j?'#13a782':'#3370ff'
    const points=data.map((d,i)=>[38+i*32,204-180*d.count/top])
    const path='M'+points.map(p=>p.join(' ')).join(' L')
    return `<section class="graph"><h2>每周${esc(project(pid).name)}数</h2><div class="total">共 <b>${data.reduce((a,d)=>a+d.count,0)}</b> 次 · 本周 ${data[25].count} 次</div>
      <div class="plot"><svg viewBox="0 0 880 246" style="color:${color}" class="chart">
      <defs><linearGradient id="fill${pid}" x2="0" y2="1"><stop stop-color="currentColor" stop-opacity=".16"/><stop offset="1" stop-color="currentColor" stop-opacity="0"/></linearGradient></defs>
      ${[0,1,2,3,4].map(i=>`<path d="M38 ${204-i*45}h800" stroke="#e2e6ed" stroke-dasharray="4 4"/><text x="14" y="${208-i*45}">${i*top/4}</text>`).join('')}
      <path d="${path}V204 H38Z" fill="url(#fill${pid})"/><path d="${path}" stroke="currentColor" fill="none" stroke-width="2.4" stroke-linejoin="round"/>
      ${data.map((d,i)=>`<circle cx="${points[i][0]}" cy="${points[i][1]}" r="3.5" fill="white" stroke="currentColor" stroke-width="2"/><rect data-point="${d.week} · ${d.count} 次" x="${points[i][0]-16}" y="10" width="32" height="200" fill="transparent"/>${i%5===0?`<text x="${points[i][0]}" y="232" text-anchor="middle">${d.week}</text>`:''}`).join('')}</svg></div><output></output></section>`
  }).join('')}</div>`
}
function render(keep=false){
  const old=$('.scroll'), y=keep&&old?old.scrollTop:0, x=keep&&old?old.scrollLeft:0
  sidebar()
  main.innerHTML=header()+(tabs[page]?tabbar()+tools()+'<div class="scroll results">'+table()+'</div>'+(mini()?ib('new','plus','新建','fab'):''):page==='gym'?gymPage():page==='stats'?charts():empty('暂未开放','go:todo','返回待办'))
  const scroll=$('.scroll')
  if(scroll){scroll.scrollTop=y;scroll.scrollLeft=x}
  $('.current')?.scrollIntoView({block:'nearest',inline:'nearest'})
}
function toast(txt,action){
  undo=action
  clearTimeout(timer)
  $('#notice').innerHTML=esc(txt)+(action?btn('undo','撤销'):'')
  timer=setTimeout(()=>{$('#notice').innerHTML=''},4000)
}
function closeLayer(){
  root.classList.remove('nav-open')
  overlay.innerHTML=''
  editor=null
  if(lastFocus?.isConnected)lastFocus.focus({preventScroll:true})
}
function layer(title,html,type='dialog',foot=''){
  if(!overlay.childElementCount)lastFocus=document.activeElement
  overlay.innerHTML=`<div class="shade" data-act="close"></div><section role="dialog" aria-modal="true" aria-label="${esc(title)}" class="layer ${type}"><div class="ltitle"><h2>${title}</h2>${ib('close','close','关闭')}</div><div class="inside">${html}</div>${foot?`<div class="actions">${foot}</div>`:''}</section>`
  const input=$('.layer [autofocus]')||$('.layer button')
  // 抽屉滑入前仍在视口外，聚焦时保持背景滚动位置。
  input?.focus({preventScroll:true})
  if(input?.select && input.type==='text')input.select()
}
const choice=(name,label,options,val='',required=false)=>`<label>${label}${required?'<b class="req"> *</b>':''}<select name="${name}" ${required?'required':''}>${options.map(([k,v])=>`<option value="${k}" ${String(k)===String(val)?'selected':''}>${esc(v)}</option>`).join('')}</select></label>`
const field=(name,label,val='',type='text',required=false,focus=false)=>`<label>${label}${required?'<b class="req"> *</b>':''}${type==='area'?`<textarea rows="3" name="${name}" ${focus?'autofocus':''}>${esc(val)}</textarea>`:`<input type="${type}" name="${name}" value="${esc(val)}" ${type==='number'?'min="0" step="1"':''} ${focus?'autofocus':''} ${required?'required':''}>`}</label>`
const indexed=arr=>arr.map((n,i)=>[i,n])
const poptions=(all,id)=>active(projects).filter(p=>all||!p.done||id===p.id).map(p=>[p.id,p.name])
const priopts=indexed(priority).slice(1)
const statusOpts=[['no','未完成'],['yes','已完成']]
const catopts=indexed(categories)
function editField(t,k,focus=false){
  switch(k) {
    case 'pid':return choice('pid','项目',[['','请选择项目'],...poptions(false,t.pid)],t.pid??'',true)
    case 'pri':return choice('pri','优先级',priopts,t.pri||4)
    case 'cat':return choice('cat','分类',catopts,t.cat??0,true)
    case 'done':return choice(k,'完成状态',statusOpts,t.done?'yes':'no')
    case 'status':return choice(k,'状态',[['no','进行中'],['yes','已完成']],t.done?'yes':'no')
    case 'name':return field(k,'名称',t.name,'text',true,focus)
    case 'day':case 'finished':return field(k,labels[k],t[k],'date',k==='finished'&&t.done,focus)
    case 'estimate':case 'actual':return field(k,labels[k],t[k],'number',false,focus)
    default:return field(k,labels[k],t[k],'area',false,focus)
  }
}
function form(title,html,submit,label='确定',type='dialog'){
  layer(title,`<form id="entry">${html}</form>`,type,btn('close','取消','','outline')+`<button class="primary" form="entry">${label}</button>`)
  $('#entry').onsubmit=e=>{
    e.preventDefault()
    if(!valid($('#entry')))return
    const data=Object.fromEntries(new FormData(e.target))
    if(submit(data)===false)return
    closeLayer();render(true)
  }
}
function valid(form){
  for(const f of form.querySelectorAll('[required]')){
    f.setCustomValidity(f.value.trim()?'':'请填写此项')
    if(!f.reportValidity()){f.oninput=()=>f.setCustomValidity('');return false}
  }
  return form.reportValidity()
}
function create(){
  if(page==='gym')return workoutForm()
  if(isProject())return form('新建项目',editField({},'name',true)+editField({},'cat')+editField({},'note'),d=>{
    projects.unshift({id:serial++,name:d.name,cat:+d.cat,note:d.note,done:false});toast('已创建项目')
  },'创建')
  const done=mode==='done'
  const t={finished:today,done}
  const html=`<div class="switch">${btn('mode:new','创建新待办','',''+(!done?'chosen':''))}${btn('mode:done','登记已完成','',''+(done?'chosen':''))}</div>`
  form('新建事项',html+(done?['name','pid','finished','after']:['name','pid','day','pri','note']).map(k=>editField(t,k,k==='name')).join(''),d=>{
    addTask(d.name,+d.pid,done?d.finished:d.day,+d.pri||4,d.note,d.finished,d.after)
    toast(done?'已登记完成事项':d.day?'已添加待办事项':'已加入待排期')
  },done?'登记':'创建')
}
function complete(t,v){
  t.done=v
  t.finished=v?today:''
}
function assign(t,k,value){
  if(k==='done')complete(t,value==='yes')
  else if(k==='status')t.done=value==='yes'
  else if(k==='finished'){t.finished=value;t.done=!!value}
  else if(k==='pid'&&linked(t)&&+value!==3){toast('已关联训练，需保留健身项目');return false}
  else t[k]=['pid','pri','cat'].includes(k)?Number(value):value
  return true
}
function detail(t){
  const w=!isProject()&&linked(t)
  const keys=isProject()?['name','cat','status','note']:['name','done','pid','pri','day','finished','note','after','estimate','actual']
  const fields=keys.map(k=>editField(t,k)).join('')
  layer(isProject()?'项目详情':'事项详情',`<form id="entry" class="details">${fields}</form>`+(w?btn('work:'+w.id,'查看关联训练','gym','outline blue'):''),'drawer',(!w?btn('delete:'+t.id,'删除','trash','danger'):'')+'<div class="push"></div><small id="saved">更改自动保存</small>')
  editor=t
  const f=$('#entry')
  if(w)f.elements.pid.disabled=true
  f.onsubmit=e=>{e.preventDefault();document.activeElement.blur()}
  f.onchange=e=>{
    const input=e.target
    if(!valid(f)||!assign(t,input.name,input.value)){input.value=t[input.name]??'';input.setCustomValidity('');return}
    if(!isProject()){f.elements.finished.value=t.finished;f.elements.finished.required=t.done;f.elements.done.value=t.done?'yes':'no'}
    $('#saved').textContent='已保存';render(true)
  }
}
function inline(t,k,el){
  if(k==='pid'&&linked(t))return toast('已关联训练，需保留健身项目')
  const host=el.parentElement
  host.innerHTML=`<form class="inline">${editField(t,k,true)}</form>`
  const f=host.firstElementChild, input=f.elements[0]
  const initial=input.value
  let finished=false
  function finish(save){
    if(finished)return
    finished=true
    if(!save||input.value===initial||!input.checkValidity()||(input.required&&!input.value.trim())){
      host.innerHTML=cell(t,k)
      return
    }
    assign(t,k,input.value)
    render(true)
  }
  f.onsubmit=e=>{e.preventDefault();finish(true)}
  input.onkeydown=e=>{if(e.key==='Escape')finish(false);if(e.key==='Enter'&&!e.isComposing&&!e.shiftKey){e.preventDefault();finish(true)}}
  input.onblur=()=>finish(true)
  if(input.tagName==='SELECT')input.onchange=()=>finish(true)
  input.focus()
  if(input.type==='text')input.select()
  if(input.showPicker&&['select-one','date'].includes(input.type)){try{input.showPicker()}catch{}}
}

function workoutForm(w){
  const t=w?task(w.tid):{name:'增肌训练'}
  form(w?'训练详情':'新建训练',field('name','名称',t.name,'text',true)+field('date','训练日期',w?.date||today,'date',true)+field('note','备注',t.note,'area')+(w?btn('item:'+t.id,'关联事项详情','link','blue'):''),d=>{
    if(w){w.date=d.date;t.name=d.name;t.note=d.note}else{addWorkout(d.name,d.date,d.note);selectedMuscles=[]}
    toast(w?'训练已更新':'已添加训练和对应事项')
  },w?'保存':'创建',w?'drawer':'dialog')
}
function exerciseForm(w,id){
  const e=w.ex.find(a=>a.id===id)
  form(e?'动作详情':'添加动作',field('name','动作',e?.name,'text',true,true)+choice('muscle','分类',[['','选择分类'],...indexed(muscles)],e?.muscle??selectedMuscles[0]??'',true)+field('note','备注',e?.note,'area'),d=>{
    if(e)Object.assign(e,d,{muscle:+d.muscle})
    else exercise(w,d.name,+d.muscle,d.note)
    toast(e?'动作已更新':'已添加动作')
  },e?'保存':'添加','drawer')
}
function setForm(e,id){
  const ss=active(e.sets), s=ss.find(x=>x.id===id)
  form(s?'编辑分组':'添加分组',`<p class="help">${esc(e.name)} · 第 ${s?ss.indexOf(s)+1:ss.length+1} 组</p>`+field('weight','重量（kg 或自重）',s?.weight??ss.at(-1)?.weight,'text',true,true)+field('reps','次数',s?.reps)+field('note','备注',s?.note,'area'),d=>{
    if(s)Object.assign(s,d)
    else {e.sets.push({id:serial++,...d});if(ss.length>=6)expanded=true}
    toast(s?'已更新分组':'已添加分组')
  },s?'保存':'添加','drawer')
}
function checks(list,chosen,key='checks'){
  return list.map(([v,n])=>`<label class="checkline"><input type="checkbox" name="${key}" value="${v}" ${chosen.includes(v)?'checked':''} ${v==='name'?'disabled':''}>${esc(n)}</label>`).join('')
}
function configure(act){
  const pr=isProject(), v=view, all=[['','不限']]
  if(act==='filter') {
    const dt=[['today','今天'],['prev','昨天'],['next','明天'],['week','本周'],['month','本月'],['last','最近 30 天'],['soon','未来 7 天'],['empty','日期为空']]
    let html=pr?'':choice('pid','项目',[...all,...poptions(true)],v.pid)+choice('pri','优先级',[...all,...priopts],v.pri)
    if(pr)html+=choice('cat','分类',[...all,...catopts],v.cat)
    if(customizable())html+=choice('status','状态',[...all,['yes','已完成'],['no',pr?'进行中':'未完成']],v.status)
    if(!pr)html+=choice('dateKey','日期字段',[['day','计划日期'],['finished','完成日期']],v.dateKey||(tab===1?'finished':'day'))+choice('period','日期范围',[...all,...dt],v.period)
    form('筛选',html+btn('clear','清空筛选','reset','blue'),d=>{Object.assign(view,d);collapsed.clear()},'应用','sheet')
  }else if(act==='group'||act==='sort') {
    const sort=act==='sort'
    let opts=sort?[['','默认排序'],['created','创建时间 · 从新到旧'],['old','创建时间 · 从旧到新'],['name','名称 · 升序']]:[['','默认分组'],['none','不分组'],['cat','分类']]
    if(!pr)opts.push(...(sort?[['pri','优先级 · 从高到低'],['day','计划日期 · 从早到晚'],['finished','完成日期 · 从晚到早']]:[['pid','项目'],['pri','优先级'],['day','计划日期'],['finished','完成日期']]))
    layer(sort?'排序':'分组',opts.map(([k,l])=>btn('choose:'+act+':'+k,esc(l)+(v[act]===k?icon('check'):''),'','menuitem '+(v[act]===k?'blue':''))).join(''),'sheet')
  }else if(act==='columns'){
    const cols=defaults[page].at(-1), selected=view.cols||defaults[page][Math.min(tab,tabs[page].length-1)]
    form('字段配置',checks(cols.map(k=>[k,labels[k]]),selected),()=>{
      view.cols=['name',...new FormData($('#entry')).getAll('checks')]
    },'应用','sheet')
  }else if(act==='muscles'){
    form('筛选训练分类',checks(indexed(muscles),selectedMuscles)+btn('allmuscles','清空筛选','reset','blue'),()=>{
      selectedMuscles=new FormData($('#entry')).getAll('checks').map(Number);collapsed.clear()
    },'应用','sheet')
  }else if(act==='save'){
    form('另存为视图',field('name','视图名称','','text',true,true),d=>{
      saved[page].push({name:d.name,view:{...view}})
      tab=tabs[page].length+saved[page].length-1;toast('已保存为新视图')
    },'保存')
  }else if(act==='options'){
    layer('更多操作',btn('columns','字段配置','columns','menuitem')+btn('restore','恢复默认设置','reset','menuitem')+(customizable()?btn('save','另存为视图','save','menuitem'):'')+(tab>=tabs[page].length?btn('updateView','保存当前视图','save','menuitem')+btn('removeView','移除视图','trash','menuitem danger'):'')+(mini()?btn('reset','重置设计稿','reset','menuitem'):''),'sheet')
  }else if(act==='views'){
    layer('切换视图',[...tabs[page],...saved[page].map(s=>s.name)].map((l,i)=>btn('tab:'+i,esc(l)+(tab===i?icon('check'):''),'','menuitem')).join(''),'sheet')
  }
}
function changeTab(n){
  closeLayer();tab=n
  const custom = tabs[page] && saved[page][n-tabs[page].length]
  view={...(custom?.view||firstView())}
  search=!!view.query;collapsed.clear();render()
}
function click(act,a,b,el){
  const n=Number(a), item=isProject()?project(n):task(n)
  switch(act){
    case 'new':mode='new';return create()
    case 'mode': {
      const current=new FormData($('#entry'))
      mode=a;create()
      for(const k of ['name','pid'])$('#entry').elements[k].value=current.get(k)
      return
    }
    case 'go':page=a;selectedMuscles=[];return changeTab(0)
    case 'tab':return changeTab(n)
    case 'detail':return detail(item)
    case 'item':if(page!=='gym'&&page!=='todo')return;return detail(task(n))
    case 'edit':return inline(item,b,el)
    case 'toggle':{
      const old={done:item.done,finished:item.finished}
      complete(item,!item.done);render(true)
      return toast(item.done?'已完成「'+item.name+'」':'已取消完成',()=>{Object.assign(item,old);render(true)})
    }
    case 'delete':
      if(isProject()&&active(tasks).some(t=>t.pid===n))return toast('项目下还有事项，无法删除')
      if(isProject()&&[3,6,7].includes(n))return toast('项目已绑定专项功能')
      return form('删除确认','<p>确认删除「'+esc(item.name)+'」？</p>',()=>{
        item.deleted=true;toast('已删除',()=>{item.deleted=false;render(true)})
      },'确认删除')
    case 'undo':undo?.();$('#notice').innerHTML='';return
    case 'mobile':root.classList.toggle('mobile');document.body.classList.toggle('stage');closeLayer();return render(true)
    case 'folder':navClosed.has(n)?navClosed.delete(n):navClosed.add(n);return sidebar()
    case 'sidebar':
      if(mini()){
        root.classList.toggle('nav-open')
        overlay.innerHTML=root.classList.contains('nav-open')?'<div class="shade" data-act="close"></div>':''
      }else{narrow=!narrow;root.classList.toggle('narrow',narrow);render(true)}
      return
    case 'fold':collapsed.has(a)?collapsed.delete(a):collapsed.add(a);return render(true)
    case 'close':return closeLayer()
    case 'search':search=!search;if(!search)view.query='';render();return $('#query')?.focus()
    case 'choose':view[a]=b;break
    case 'updateView':saved[page][tab-tabs[page].length].view={...view};toast('已更新视图');break
    case 'removeView':saved[page].splice(tab-tabs[page].length,1);return changeTab(tabs[page].length-1)
    case 'restore':return changeTab(tab)
    case 'clear':view={...firstView(),sort:view.sort,group:view.group,cols:view.cols};search=false;break
    case 'allmuscles':selectedMuscles=[];break
    case 'work':return workoutForm(workouts.find(w=>w.id===n))
    case 'exercise':return exerciseForm(workouts.find(w=>w.id===n),+b)
    case 'set':return setForm(workouts.flatMap(w=>w.ex).find(e=>e.id===n),+b)
    case 'expand':expanded=!expanded;return render(true)
    case 'reset':return form('重置设计稿','<p>清除本次预览中的修改，重新加载示例数据？</p>',()=>location.reload(),'重置')
    default:return configure(act)
  }
  closeLayer();collapsed.clear();render()
}
document.addEventListener('click',e=>{
  if(e.target.closest('.inline'))return
  const el=e.target.closest('[data-act]')
  if(!el||el.disabled)return
  const [act,a,b]=el.dataset.act.split(':')
  click(act,a,b,el)
})
document.addEventListener('input',e=>{
  if(e.target.id==='query'){
    view.query=e.target.value
    collapsed.clear();$('.results').innerHTML=table()
  }
})
document.addEventListener('keydown',e=>{
  if(e.key==='Escape'){
    if(overlay.childElementCount)closeLayer()
    else if(search)click('search')
  }
  if(e.key==='Tab'&&$('.layer')){
    const items=[...$('.layer').querySelectorAll('button:not(:disabled),input:not(:disabled),select:not(:disabled),textarea')]
    const end=e.shiftKey?items[0]:items.at(-1)
    if(document.activeElement===end){e.preventDefault();(e.shiftKey?items.at(-1):items[0]).focus()}
  }
})
main.addEventListener('pointerover',e=>{
  if(e.target.dataset.point)e.target.closest('.graph').querySelector('output').textContent=e.target.dataset.point
})
matchMedia('(max-width: 720px)').addEventListener('change',()=>{closeLayer();render(true)})
function refreshDate(){
  const current=businessDay()
  if(today===current||$('.inline'))return
  today=current
  render(true)
}
document.addEventListener('visibilitychange',refreshDate)
setInterval(refreshDate,30000)
render()
