import {useEffect,useRef,useState,type FormEvent} from 'react'
import {useInfiniteQuery, useQuery} from '@tanstack/react-query'
import {api,fmt,Icon,Modal,useApp,type Item} from './shared'
import WorkoutCalendar from './WorkoutCalendar'
import WorkoutPart from './WorkoutPart'
import {ItemDetail} from './Tables'

type SetRow={id:number;weight:string;reps:string|null;note:string|null}
type Exercise={id:number;category_id:number;name:string;note:string|null;sets:SetRow[]}
export type Workout={id:number;training_date:string;item:Item;exercises:Exercise[]}
type Edit={kind:'workout';w?:Workout}|{kind:'exercise';w:Workout;e?:Exercise}|{kind:'set';e:Exercise;s?:SetRow}
type Action=Edit|{kind:'item';item:Item}
export type GymPage={rows:Workout[];total:number}

function Editor({action,close,open,showWorkout}:{action:Edit;close:()=>void;open:(a:Action)=>void;showWorkout:(id?:number)=>void}){
  const {data,mutate,toast}=useApp()
  const [busy,setBusy]=useState(false)
  const [remove,confirm]=useState(false)
  const [error,fail]=useState('')
  const w=action.kind==='workout'?action.w:undefined
  const e=action.kind==='exercise'?action.e:undefined
  const s=action.kind==='set'?action.s:undefined
  const id=w?.id||e?.id||s?.id
  const kind=action.kind==='workout'?'训练':action.kind==='exercise'?'动作':'分组'
  const title=remove?'删除'+kind:id?kind+'详情':action.kind==='workout'?'新建训练':'添加'+kind
  const path=action.kind==='workout'?'/workouts'+(w?'/'+w.id:''):
    action.kind==='exercise'?(e?'/exercises/'+e.id:'/workouts/'+action.w.id+'/exercises'):
    s?'/sets/'+s.id:'/exercises/'+action.e.id+'/sets'
  async function submit(event:FormEvent<HTMLFormElement>){
    event.preventDefault()
    if(busy)return
    const fields=Object.fromEntries(new FormData(event.currentTarget))
    const body:Record<string,unknown>={...fields}
    if(fields.category_id)body.category_id=Number(fields.category_id)
    if(fields.reps==='')body.reps=null
    if(fields.note==='')body.note=null
    setBusy(true);fail('')
    try {
      const result=await mutate(path,remove?'DELETE':id?'PATCH':'POST',remove?undefined:body)
      toast(kind+(remove?'已删除':id?'已保存':'已添加'))
      close()
      if(action.kind==='workout'&&(!id||remove))showWorkout(remove?undefined:result.id)
    }catch(err){fail(err instanceof Error?err.message:'操作失败');setBusy(false)}
  }
  return <Modal title={title} kind={!id&&action.kind==='workout'?'dialog':'drawer'} onClose={()=>{if(!busy)close()}}
    footer={<>
      {id&&!remove&&<button className="danger" disabled={busy} onClick={()=>confirm(true)}><Icon name="trash"/>删除</button>}
      <button className="outline" disabled={busy} onClick={()=>remove?confirm(false):close()}>取消</button>
      <button form="gym-editor" className="primary" disabled={busy}>{busy?'提交中…':remove?'确认删除':id?'保存':'添加'}</button>
    </>}>
    <form id="gym-editor" onSubmit={submit}>
      {remove?<p>{w?'删除本次训练会同时软删除关联事项、全部动作和分组。':e?'删除此动作会同时软删除它的所有分组。':'确定删除这组记录吗？'}</p>:<>
      {action.kind==='workout'&&<>
        <label>名称 *<input required name="name" defaultValue={w?.item.name??'增肌训练'}/></label>
        <label>训练日期 *<input required type="date" name="training_date" defaultValue={w?.training_date??data.today}/></label>
      </>}
      {action.kind==='exercise'&&<>
        <label>动作 *<input required data-focus name="name" defaultValue={e?.name}/></label>
        <label>分类 *<select name="category_id" required defaultValue={e?.category_id??''}>
          <option value="">选择分类</option>{data.workout_categories.map(c=><option key={c.id} value={c.id}>{c.name}</option>)}
        </select></label>
      </>}
      {action.kind==='set'&&<>
        <p className="help">{action.e.name} · 第 {s?action.e.sets.indexOf(s)+1:action.e.sets.length+1} 组</p>
        <label>重量（kg 或自重） *<input required data-focus name="weight" defaultValue={s?.weight??action.e.sets.at(-1)?.weight} onFocus={event=>event.currentTarget.select()}/></label>
        <label>次数<input name="reps" defaultValue={s?.reps??''}/></label>
      </>}
      <label>备注<textarea name="note" defaultValue={w?.item.note??e?.note??s?.note??''}/></label>
      {w&&<button type="button" className="blue" onClick={()=>open({kind:'item',item:w.item})}><Icon name="link"/>关联事项详情</button>}
      </>}
      {error&&<p role="alert" className="danger">{error}</p>}
    </form>
  </Modal>
}

function MobileExercise({exercise:e,workout:w,category,open}:{
  exercise:Exercise;workout:Workout;category?:string;open:(a:Action)=>void
}){
  const {mutate,toast}=useApp()
  const pending=useRef(false)
  const [copying,setCopying]=useState(false)
  const [fresh,highlight]=useState<number>()
  const actions=useRef<HTMLDivElement>(null)
  const last=e.sets.at(-1)
  useEffect(()=>{
    if(!fresh)return
    actions.current?.scrollIntoView({block:'nearest'})
    const timer=window.setTimeout(()=>highlight(undefined),3000)
    return ()=>clearTimeout(timer)
  },[fresh])

  async function copyLast(){
    if(!last||pending.current)return
    pending.current=true
    setCopying(true)
    try{
      const {id}=await mutate('/exercises/'+e.id+'/sets','POST',{weight:last.weight,reps:last.reps})
      highlight(id)
      toast('已复制为第 '+(e.sets.length+1)+' 组',async()=>{
        try{
          await mutate('/sets/'+id,'DELETE')
          highlight(current=>current===id?undefined:current)
          toast('已撤销复制')
        }catch{/* mutate reports the error */}
      })
    }catch{/* mutate reports the error */}
    finally{pending.current=false;setCopying(false)}
  }
  return <div className="exercise">
    <button className="exname" onClick={()=>open({kind:'exercise',w,e})}>
      <b>{e.name}</b><WorkoutPart name={category}/><span className="push"/><Icon name="right" size={15}/>
      {e.note&&<small>{e.note}</small>}
    </button>
    <div className="setrow sub"><span>重量 kg</span><span>次数</span><span>备注</span></div>
    {e.sets.map(s=><button className={'setrow'+(s.id===fresh?' fresh':'')} key={s.id} onClick={()=>open({kind:'set',e,s})}>
      <span>{s.weight}</span><span>{s.reps||'—'}</span><span>{s.note||'—'}{s.id===fresh&&<Icon name="check" size={15}/>}</span>
    </button>)}
    <div className="set-actions" ref={actions}>
      <button className="addrow" onClick={()=>open({kind:'set',e})}><Icon name="plus"/>添加分组</button>
      <button className="addrow" disabled={!last||copying} onClick={copyLast}><Icon name="copy"/>{copying?'复制中…':'复制上一组'}</button>
    </div>
  </div>
}

function Training({workout:w,open}:{workout:Workout;open:(a:Action)=>void}){
  const {mobile,data}=useApp()
  const [folded,fold]=useState(false)
  const [expanded,expand]=useState(false)
  const category=(e:Exercise)=>data.workout_categories.find(c=>c.id===e.category_id)?.name
  const labels=[...new Set(w.exercises.map(category))]
  const max=Math.max(0,...w.exercises.map(e=>e.sets.length))
  const [page,setPage]=useState(0)
  const offset=expanded?Math.min(page,Math.floor(max/8))*8:0
  const count=expanded?8:6
  const slots=Array.from({length:count},(_,i)=>offset+i)
  return <section className="block training">
    <div className="whead">
      <button className="ghead" onClick={()=>fold(!folded)} aria-expanded={!folded}>
        <Icon name={folded?'right':'down'}/><b>{fmt(w.training_date)}</b>
        {!mobile&&<>{labels.join('、')}<span className="cut">{w.item.note}</span></>}
      </button>
      {mobile&&<small>{w.exercises.length} 个动作</small>}
      <button className="icon" aria-label="编辑训练" onClick={()=>open({kind:'workout',w})}><Icon name="edit"/></button>
    </div>
    {!folded&&<>
      <div className="matrix" style={{'--count':count} as React.CSSProperties}>
        {!mobile&&<div className="exrow head"><span>动作</span><span>分类</span><span>备注</span>
          {slots.map(i=><span key={i}>第 {i+1} 组</span>)}</div>}
        {w.exercises.map(e=>{
          if(mobile)return <MobileExercise key={e.id} exercise={e} workout={w} category={category(e)} open={open}/>
          const edit=()=>open({kind:'exercise',w,e})
          const set=(s?:SetRow)=>open({kind:'set',e,s})
          const tag=<WorkoutPart name={category(e)}/>
          return <div className="exrow" key={e.id}>
            {[e.name,tag,e.note||'—'].map((text,i)=><button key={i} className="excell" onClick={edit}>{text}</button>)}
            {slots.map(i=>{
              const s=e.sets[i]
              return s?<button className="setcell" key={i} title={s.note||'编辑分组'} onClick={()=>set(s)}>
                {s.weight}{s.reps?' × '+s.reps:''}{s.note&&<Icon name="note" size={13}/>}
              </button>:i===e.sets.length?<button className="setcell blue" key={i} aria-label="添加分组" onClick={()=>set()}><Icon name="plus"/></button>:<span key={i}/>
            })}
          </div>
        })}
      </div>
      <div className="addline">
        <button className="addrow" onClick={()=>open({kind:'exercise',w})}><Icon name="plus"/>添加动作</button>
        {!mobile&&expanded&&offset>0&&<button className="blue" onClick={()=>setPage(offset/8-1)}>前 8 组</button>}
        {!mobile&&expanded&&max>=offset+8&&<button className="blue" onClick={()=>setPage(offset/8+1)}>从第 {offset+9} 组起</button>}
        {!mobile&&(expanded||max>=6)&&<button className="blue" onClick={()=>{setPage(0);expand(!expanded)}}><Icon name="columns"/>
          {expanded?'收起至 6 组':max===6?'添加更多组':'展开至 8 组'}
        </button>}
      </div>
    </>}
  </section>
}
export default function Gym({selected,clear,calendar,setCalendar}:{
  selected?:number;clear:()=>void;calendar:boolean;setCalendar:(value:boolean)=>void
}){
  const [month,changeMonth]=useState<string>()
  const {mobile,data}=useApp()
  const [filters,filter]=useState<number[]>([])
  const [show,setShow]=useState(false)
  const [action,edit]=useState<Action>()
  const [created,select]=useState<number>()
  const id=selected||created
  const single=useQuery({queryKey:['workout',id],queryFn:()=>api<Workout>('/workouts/'+id),enabled:!!id&&!calendar})
  const list=useInfiniteQuery({
    queryKey:['workouts',filters],enabled:!id&&!calendar,initialPageParam:0,
    queryFn:({pageParam})=>api<GymPage>('/workouts?limit=25&offset='+pageParam+'&categories='+filters.join(',')),
    getNextPageParam:(last,_,offset)=>last.rows.length&&last.total>offset+last.rows.length?offset+last.rows.length:undefined
  })
  const rows=id?(single.data&&!single.isError?[single.data]:[]):list.data?.pages.flatMap(p=>p.rows)||[]
  function reset(){clear();select(undefined);filter([])}
  const add=()=>edit({kind:'workout'})
  useEffect(()=>{
    if(calendar)return
    document.addEventListener('new-workout',add)
    return ()=>document.removeEventListener('new-workout',add)
  },[calendar])
  const query=id?single:list
  const controls=<>
    <button className={filters.length?'lit':''} onClick={()=>setShow(true)}>
      <Icon name="filter"/><span className="cut">{data.workout_categories.filter(c=>filters.includes(c.id)).map(c=>c.name).join('、')||'筛选分类'}</span>
    </button>
    {filters.length>0&&<button className="icon" onClick={()=>filter([])} aria-label="清空筛选"><Icon name="close"/></button>}
  </>
  function showCalendar(){
    if(id&&single.data)changeMonth(single.data.training_date.slice(0,7))
    clear()
    select(undefined)
    setCalendar(true)
  }
  return <>
    <div className="tabs gym-tabs"><div className="tabscroll">
      <button className={calendar?'':'current'} aria-pressed={!calendar} onClick={()=>setCalendar(false)}><Icon name="table"/>表格</button>
      <button className={calendar?'current':''} aria-pressed={calendar} onClick={showCalendar}><Icon name="date"/>月历</button>
    </div></div>
    {calendar?<WorkoutCalendar month={month??data.today.slice(0,7)} changeMonth={changeMonth}
      controls={controls} filters={filters} openTable={id=>{select(id);setCalendar(false)}}/>:<>
      <div className="tools gymtools">
        {id?<button onClick={reset}><Icon name="back"/>全部训练</button>:controls}
        <div className="push"/>
        {!mobile&&<button className="primary" onClick={add}><Icon name="plus"/>新建训练</button>}
      </div>
      <div className="scroll gymview" key={id||filters.join(',')}>
        {rows.map(w=><Training key={w.id} workout={w} open={edit}/>)}
        {query.isError?<div className="empty">{query.error.message}<button onClick={()=>void query.refetch()}>重试</button></div>:
          query.isPending?<div className="gym-empty">加载中…</div>:!rows.length&&
          <div className="empty"><Icon name="gym" size={34}/>
            {filters.length?<button className="outline" onClick={reset}>无匹配动作，清空筛选</button>:
            <><b>暂无训练明细</b><button className="outline blue" onClick={add}>添加第一次训练</button></>}
          </div>}
        {!id&&list.hasNextPage&&<button className="table-next" disabled={list.isFetching} onClick={()=>void list.fetchNextPage()}>加载更多训练</button>}
      </div>
    </>}
    {show&&<Modal title="筛选训练分类" kind="sheet" onClose={()=>setShow(false)} footer={<>
      <button onClick={()=>{filter([]);setShow(false)}}>清空筛选</button><button className="primary" form="gym-filters">应用</button>
    </>}>
      <form id="gym-filters" onSubmit={ev=>{ev.preventDefault();filter(new FormData(ev.currentTarget).getAll('category').map(Number));setShow(false)}}>
        {data.workout_categories.map(c=><label className="checkline" key={c.id}><input type="checkbox" defaultChecked={filters.includes(c.id)} name="category" value={c.id}/>{c.name}</label>)}
      </form>
    </Modal>}
    {action&&(action.kind==='item'?<ItemDetail item={action.item} onClose={()=>edit(undefined)}/>:
      <Editor action={action} close={()=>edit(undefined)} open={edit} showWorkout={newId=>{if(id||newId){reset();select(newId)}}}/>)}
  </>
}
