import {useState, type ReactNode} from 'react'
import {useQuery} from '@tanstack/react-query'
import {api,fmt,Icon,Modal,shift,useApp} from './shared'
import type {Workout, GymPage} from './Gym'
import './WorkoutCalendar.css'

const weekdays = ['一','二','三','四','五','六','日']
const labels:Record<string,string> = {
  练背:'背部', 练胸:'胸部', 练肩:'肩部', 练手臂:'手臂', 练核心:'核心', 练下肢:'下肢', 有氧训练:'有氧'
}

// Use date-only UTC arithmetic, independent of the browser's time zone and DST.
function calendar(month:string){
  const first=month+'-01'
  const offset=(new Date(first).getUTCDay()+6)%7
  const next=new Date(first)
  next.setUTCMonth(next.getUTCMonth()+1)
  const end=next.toISOString().split('T')[0]
  const length=(next.getTime()-Date.parse(first))/86400000
  const weeks=Math.ceil((length+offset)/7)
  return {
    previous:shift(-1,first).slice(0,7),next:end.slice(0,7),weeks,
    dates:Array.from({length:weeks*7},(_,i)=>shift(i-offset,first))
  }
}

async function loadMonth(month:string,signal:AbortSignal){
  const rows:Workout[]=[]
  for(;;){
    const page=await api<GymPage>('/workouts?month='+month+'&limit=100&offset='+rows.length,{signal:AbortSignal.any([signal,AbortSignal.timeout(25000)])})
    rows.push(...page.rows)
    if(!page.rows.length || rows.length>=page.total)return rows
  }
}

function Tick(){
  return <span className="wc-tick" aria-hidden><Icon name="check" size={12}/></span>
}

function Parts({names,compact=false}:{names:string[];compact?:boolean}){
  const visible=compact?names.slice(0,2):names
  return <div className="wc-parts">
    {visible.map(name=><span key={name} className="wc-part" data-part={name}>{labels[name]||name}</span>)}
    {visible.length<names.length&&<small>+{names.length-visible.length}</small>}
  </div>
}

function setSummary(sets:Workout['exercises'][number]['sets']){
  const runs:{text:string;count:number}[]=[]
  for(const {weight,reps} of sets){
    const load=/^\d+(\.\d+)?$/.test(weight)?weight+' kg':weight
    const text=load+(reps?' × '+reps:'')
    const last=runs.at(-1)
    if(last?.text===text)last.count++
    else runs.push({text,count:1})
  }
  return runs.map(({text,count})=>text+(count>1?' × '+count+' 组':'')).join('、')||'暂无分组'
}

type Props={
  month:string
  changeMonth:(value?:string)=>void
  filters:number[]
  controls:ReactNode
  openTable:(id:number)=>void
}

export default function WorkoutCalendar({month,changeMonth,filters,controls,openTable}:Props){
  const {data,mobile}=useApp()
  const [selected,pick]=useState<string>()
  const {dates,previous,next,weeks}=calendar(month)
  const query=useQuery({queryKey:['workouts','month',month],queryFn:({signal})=>loadMonth(month,signal)})
  const days=new Map<string,Workout[]>()
  for(const workout of query.data||[]){
    if(filters.length&&!workout.exercises.some(e=>filters.includes(e.category_id)))continue
    const date=workout.training_date
    if(!days.has(date))days.set(date,[])
    days.get(date)!.push(workout)
  }
  const names=(sessions:Workout[])=>{
    const ids=new Set(sessions.flatMap(w=>w.exercises.map(e=>e.category_id)))
    return data.workout_categories.filter(c=>ids.has(c.id)).map(c=>c.name)
  }
  const selectedWorkouts=selected&&days.get(selected)
  return <>
    <div className="wc-bar">
      <b className="wc-month" aria-live="polite">{month.slice(0,4)}年{Number(month.slice(5))}月</b>
      <button className="icon" aria-label="上个月" disabled={month==='0001-01'} onClick={()=>changeMonth(previous)}><Icon name="back"/></button>
      <button className="icon" aria-label="下个月" disabled={month==='9999-12'} onClick={()=>changeMonth(next)}><Icon name="right"/></button>
      <button className="outline" onClick={()=>changeMonth()}>今天</button>
      <span className="wc-summary" aria-live="polite">{filters.length?'匹配训练':'本月训练'}<b>{query.data?days.size:'—'}</b>天</span>
      <div className="wc-filters">{controls}</div>
    </div>
    {query.isError?<div className="empty">{query.error.message}<button className="outline" onClick={()=>void query.refetch()}>重试</button></div>:
      query.isPending?<div className="gym-empty">加载中…</div>:
      <div className="scroll wc-scroll" key={month}>
        <div className="wc-grid" style={{gridTemplateRows:'var(--week-head) repeat('+weeks+',minmax(min-content,1fr))'}}>
          {weekdays.map(w=><div key={w} className="wc-week">周{w}</div>)}
          {dates.map(date=>{
            const outside=!date.startsWith(month)
            const sessions=days.get(date)
            const parts=sessions?names(sessions):[]
            const today=date===data.today
            const content=<>
              <div className="wc-top"><span className="wc-number">{Number(date.slice(-2))}</span>{sessions&&<Tick/>}</div>
              {sessions&&<Parts names={parts} compact={mobile}/>}
            </>
            const className='wc-day'+(today&&!outside?' wc-today':'')+(outside?' wc-other':'')
            if(!sessions)return <div key={date} className={className} aria-current={today&&!outside?'date':undefined}>{content}</div>
            const title=fmt(date)+' · '+sessions.length+' 次训练 '+parts.join('、')
            return <button key={date} className={className} aria-current={today?'date':undefined}
              title={title} aria-label={title} onClick={()=>pick(date)}>{content}</button>
          })}
        </div>
      </div>}
    {selected&&selectedWorkouts&&<Modal title="训练详情" kind="drawer" onClose={()=>pick(undefined)}>
      <h2 className="wc-detail-date"><Tick/>{fmt(selected)}</h2>
      {selectedWorkouts.map(w=><section className="wc-session" key={w.id}>
        <p>{w.item.name} · {w.exercises.length} 个动作{w.item.actual_minutes!=null?' · '+w.item.actual_minutes+' 分钟':''}</p>
        <Parts names={names([w])}/>
        {w.item.note&&<p>{w.item.note}</p>}
        <h4>{w.exercises.length?'训练动作':'暂无训练动作'}</h4>
        {w.exercises.map(e=><div className="wc-exercise" key={e.id}>
          <span>{e.name}</span><small>{setSummary(e.sets)}</small>
        </div>)}
        <button className="outline" onClick={()=>openTable(w.id)}>在表格中查看<Icon name="right"/></button>
      </section>)}
    </Modal>}
  </>
}
