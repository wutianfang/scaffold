// All records below are synthetic. Calendar strings use Beijing business dates.
const dateAt = ms => new Date(ms).toISOString().slice(0,10)
const businessDay = () => dateAt(Date.now() + 4 * 3600000)
let today = businessDay()
const shift = (n,base=today) => dateAt(Date.parse(base) + n * 86400000)
const weekday = d => new Date(d).getUTCDay() || 7
const weekStart = d => shift(1-weekday(d),d)
const fmt = d => d ? d.replaceAll('-','/') + ' 星期' + '一二三四五六日'[weekday(d)-1] : '未排期'
function isoWeek(d) {
  const thursday=shift(3,weekStart(d)), year=thursday.slice(0,4)
  const n=1+Math.floor((Date.parse(thursday)-Date.parse(weekStart(year+'-01-04')))/604800000)
  return year+' W'+String(n).padStart(2,'0')
}
const categories = ['提升自我','生活大事','运动健身','个人杂项']
const colors = ['#5278ef','#e99432','#22ac8b','#a071e2','#eb7193','#4b9ecc']
const priority = ['','最优','高优','次优','正常','低优','最低']
const muscles = ['练背','练胸','练肩','练手臂','练核心','练下肢','有氧训练']
const projects = [
  ['技术学习',0,'阅读、实验和个人项目'],['生活杂项',3,'日常安排与采购'],['健身',2,'每周三次力量训练'],
  ['英语学习',0,'听力与阅读'],['周末短途游',1,'路线、住宿和行李'],['正念',0,'日常练习'],['冲击',3,'个人记录'],
  ['书房改造',1,'整理工作区',true]
].map(([name,cat,note,done=false],i)=>({id:i+1,name,cat,note,done}))
let serial=100
const tasks=[], workouts=[]
function addTask(name,pid,day,pri=4,note='',finished='',after='') {
  const t={id:serial++,name,pid,day,pri,note,done:!!finished,finished,after,estimate:'',actual:''}
  tasks.unshift(t)
  return t
}
const project = id=>projects.find(p=>p.id===id)
const task = id=>tasks.find(t=>t.id===id)
const active = xs=>xs.filter(x=>!x.deleted)
const linked = t=>active(workouts).find(w=>w.tid===t.id)
function addWorkout(name,date,note) {
  const t=addTask(name,3,date,4,note,date)
  const w={id:serial++,tid:t.id,date,ex:[]}
  workouts.unshift(w)
  return w
}
function exercise(w,name,muscle,note,sets=[]) {
  const ex={id:serial++,name,muscle,note,sets:sets.map(([weight,reps,memo=''])=>({id:serial++,weight:String(weight),reps:String(reps),note:memo}))}
  w.ex.push(ex)
  return ex
}
function seed() {
  for(let i=25;i>=0;i--) {
    for(const pid of [6,7]) {
      const n=pid===6 ? [4,6,3,5,8,5,6,4,9,7,5,6,9,11,6,8,4,8,9,7,4,5,8,6,4,2][25-i] : [2,3,1,5,6,2,0,2,4,4,2,5,2,3,4,1,4,6,3,1,3,4,1,3,2,1][25-i]
      for(let j=0;j<n;j++) {
        const d=shift(-7*i+j%(i?7:weekday(today)),weekStart(today))
        addTask(project(pid).name,pid,d,4,'',d)
      }
    }
  }
  for(const [n,p,d,a] of [['整理本周阅读摘录',1,-1,'补充了索引'],['确认民宿预订',5,-1,'已收到确认邮件'],['复习上周的生词',4,0,'完成 30 个'],['整理项目文件夹',1,0,'已归档']]) addTask(n,p,shift(d),4,'',shift(d),a)
  let w=addWorkout('下肢力量训练',shift(-4),'关注动作幅度')
  exercise(w,'杠铃深蹲',5,'',[[30,12],[40,10],[45,10],[50,8]])
  exercise(w,'罗马尼亚硬拉',5,'',[[40,10],[45,10],[50,8]])
  w=addWorkout('肩部与核心训练',shift(-2),'')
  exercise(w,'哑铃推举',2,'每侧重量',[[6,15],[8,12],[10,10],[10,8]])
  exercise(w,'平板支撑',4,'', [['自重','45 秒'],['自重','45 秒'],['自重','60 秒']])
  w=addWorkout('增肌训练',today,'上肢力量训练')
  exercise(w,'杠铃卧推',1,'注意肩胛稳定',[[40,12,'热身'],[50,10],[50,8,'力竭'],[45,10,'降重']])
  exercise(w,'上斜哑铃卧推',1,'每侧重量',[[15,12],[20,10],[20,8]])
  exercise(w,'坐姿划船',0,'顶峰收缩',[[25,12],[30,12],[30,10],[30,10],[30,8],[25,10],[20,12]])
  exercise(w,'高位下拉',0,'',[[30,12],[35,10],[35,8]])
  for(const [n,p,d,r,m] of [
   ['整理个人助理的页面需求',1,-2,2,'补充移动端交互细节'],
   ['完成英语听力精练',4,0,3,'跟读第 12 课，记录生词'],
   ['预约周末的羽毛球场',2,0,4,'优先选上午的场次'],
   ['整理本周训练计划',3,0,4,'胸背、肩部和下肢'],
   ['购买咖啡豆和滤纸',2,0,5,''],
   ['确认周末徒步路线',5,1,2,'查看天气和往返车次'],
   ['阅读 Go 并发编程笔记',1,1,4,'整理常见的使用场景'],
   ['练习深蹲和硬拉',3,1,4,''],
   ['复习本周英语生词',4,2,3,'使用间隔复习法'],
   ['整理旅行装备清单',5,2,4,'检查充电宝和雨具'],
   ['给阳台的植物浇水',2,2,5,''],
   ['备份本月照片',2,4,4,''],['梳理 SQLite 索引策略',1,5,4,''],
   ['阅读一本英文短篇',4,null,4,''],['更新个人作品集',1,null,4,''],
   ['规划下个月的阅读清单',1,null,5,''],['整理玄关收纳',2,null,4,''],
   ['给自行车做保养',2,null,4,''],['视频课程复习',4,null,3,'']
  ]) addTask(n,p,d===null?'':shift(d),r,m)
}
seed()
const pages={todo:'待办',projects:'项目',stats:'仪表盘',gym:'健身',run:'跑步',sportStats:'仪表盘',bills:'收支',budget:'预算',moneyStats:'仪表盘',course:'课程',study:'复习'}
const tabs={todo:['待办事项','已完成','待排期','全部事项'],projects:['进行中项目','全部项目']}
const saved={todo:[],projects:[]}
const labels={name:'名称',done:'完成',pid:'项目',cat:'分类',note:'备注',pri:'优先级',day:'计划日期',finished:'完成日期',after:'完成后备注',estimate:'预估耗时 (分)',actual:'实际耗时 (分)',status:'状态'}
const defaults={todo:[['name','done','pid','cat','note','pri'],['name','pid','cat','note','after'],['name','pid','cat','pri','note'],['name','done','pid','cat','note','pri','day','finished','after','estimate','actual']],projects:[['name','cat','note'],['name','cat','note','status']]}
const firstView=()=>({query:'',pid:'',pri:'',status:'',period:'',cat:'',sort:'',group:'',cols:null})
let page='todo', tab=0, view=firstView(), selectedMuscles=[], expanded=false
const collapsed=new Set(), navClosed=new Set()
const isProject=()=>page==='projects'
const customizable=()=>tabs[page] && tab>=tabs[page].length-1
function matchesDate(d,period) {
  if(!period)return true
  if(!d)return period==='empty'
  const monday=weekStart(today)
  const ranges={today:[today,today],next:[shift(1),shift(1)],week:[monday,shift(6,monday)],last:[shift(-29),today],soon:[shift(1),shift(7)],prev:[shift(-1),shift(-1)]}
  if(period==='month')return d.slice(0,7)===today.slice(0,7)
  const r=ranges[period]
  return !!r&&r[0]<=d&&d<=r[1]
}
function rows(which=tab,opts=view) {
  const list=active(isProject()?projects:tasks)
  return list.filter(t=>{
    if(isProject()?which===0&&t.done:which===0?t.done||!t.day:which===1?!t.done:which===2?t.done||t.day:false)return false
    const p=isProject()?t:project(t.pid)
    return (!opts.query||[t.name,t.note,t.after,p.name,categories[p.cat]].join(' ').toLowerCase().includes(opts.query.trim().toLowerCase()))
      && (!opts.status||t.done===(opts.status==='yes')) && (!opts.pid||t.pid===+opts.pid)
      && (!opts.pri||t.pri===+opts.pri) && (opts.cat===''||p.cat===+opts.cat)
      && matchesDate(t[opts.dateKey||'day'],opts.period)
  }).sort((a,b)=>{
    const fallback=b.id-a.id
    const sort=opts.sort||(!isProject()&&which<2?'pri':'created')
    if(sort==='pri')return a.pri-b.pri||a.id-b.id
    if(sort==='name')return a.name.localeCompare(b.name,'zh')||fallback
    if(sort==='day')return (a.day||'9999').localeCompare(b.day||'9999')||fallback
    if(sort==='finished')return b.finished.localeCompare(a.finished)||fallback
    return sort==='old'?-fallback:fallback
  })
}
function groupKey(){
  return view.group||(!isProject()?['today','finished','pid'][tab]:'')||'none'
}
function grouped(list) {
  const key=groupKey(), groups=new Map()
  for(const t of list) {
    const val=key==='today'?(t.day<today?today:t.day):key==='cat'?(isProject()?t.cat:project(t.pid).cat):t[key]
    if(!groups.has(val))groups.set(val,[])
    groups.get(val).push(t)
  }
  const entries=[...groups]
  if(['today','day','finished'].includes(key))entries.sort(([a],[b])=>!a?1:!b?-1:key==='finished'?b.localeCompare(a):a.localeCompare(b))
  return entries
}
function weekly(pid) {
  return Array.from({length:26},(_,i)=>{
    const date=shift((i-25)*7,weekStart(today))
    const count=active(tasks).filter(t=>t.pid===pid&&t.done&&t.finished<=today&&t.finished>=date&&t.finished<shift(7,date)).length
    return {date,count,week:isoWeek(date)}
  })
}
