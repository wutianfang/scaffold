import { useEffect, useLayoutEffect, useMemo, useRef, useState, type CSSProperties, type ReactNode } from 'react'
import { useInfiniteQuery, useQueries } from '@tanstack/react-query'
import { getCoreRowModel, useReactTable, type Row } from '@tanstack/react-table'
import { useVirtualizer } from '@tanstack/react-virtual'
import { api, fmt, Icon, Modal, shift, useApp, type Bootstrap, type Item, type Project, type View } from './shared'
import './tables.css'

type Page = 'todo' | 'projects'
type Entry = Item | Project
type Close = { onClose: () => void }
type Choice = [string | number, string]
type Controls = HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement
type ItemPage = { rows: Item[], total: number }
const isItem = (row: Entry): row is Item => 'project_id' in row
const pathFor = (row: Entry) => (isItem(row) ? '/items/' : '/projects/') + row.id
const colors = ['#5278ef','#e99432','#22ac8b','#a071e2','#eb7193','#4b9ecc']
const builtins = {
  todo: { todo: '待办事项', done: '已完成', unscheduled: '待排期', all: '全部事项' },
  projects: { active: '进行中项目', all: '全部项目' }
}
const labels = {
  name: '名称', completed: '完成', project_id: '项目', category_id: '分类', note: '备注',
  priority: '优先级', planned_date: '计划日期', completed_date: '完成日期', completion_note: '完成后备注',
  estimated_minutes: '预估耗时 (分)', actual_minutes: '实际耗时 (分)', status: '状态'
}
type FieldKey = keyof typeof labels
type Group = 'project_id' | 'category_id' | 'priority' | 'planned_date' | 'completed_date' | 'none'
type Column = { key: FieldKey, width?: number }
const itemFields: FieldKey[] = ['name','completed','project_id','priority','planned_date','completed_date','note','completion_note','estimated_minutes','actual_minutes']
const projectFields: FieldKey[] = ['name','category_id','status','note']
const fixedCols: Record<string, FieldKey[]> = {
  todo: ['name','completed','project_id','category_id','note','priority'],
  done: ['name','project_id','category_id','note','completion_note'],
  unscheduled: ['name','project_id','category_id','priority','note'],
  active: ['name','category_id','note']
}
const allCols: Record<Page, FieldKey[]> = {
  todo: [...fixedCols.todo,'planned_date','completed_date','completion_note','estimated_minutes','actual_minutes'],
  projects: [...fixedCols.active,'status']
}
const icons: Partial<Record<FieldKey,string>> = {
  completed: 'todo', project_id: 'link', category_id: 'tag', priority: 'flag',
  planned_date: 'date', completed_date: 'date', status: 'tag'
}
const classes: Partial<Record<FieldKey,string>> = {
  completed: 'done', category_id: 'cat', planned_date: 'day', completed_date: 'finished', completion_note: 'after'
}
const widths: Partial<Record<FieldKey,string>> = {
  name: 'minmax(214px,1.45fr)', completed: '82px', project_id: 'minmax(130px,.85fr)',
  category_id: 'minmax(110px,.7fr)', priority: '112px', note: 'minmax(155px,1.2fr)',
  completion_note: 'minmax(170px,1fr)', status: '135px'
}
const defaultGroup: Record<string, Group> = { todo: 'planned_date', done: 'completed_date', unscheduled: 'project_id' }
const periods: Choice[] = [
  ['today','今天'],['prev','昨天'],['next','明天'],['week','本周'],['month','本月'],['year','本年'],
  ['last','最近 30 天'],['soon','未来 7 天'],['empty','日期为空'],['custom','自定义日期']
]
type Config = {
  version: 1, q: string, project_id: string, priority: string, status: string, category_id: string,
  date_field: string, period: string, from: string, to: string, group: Group | '', sort: string, columns?: Column[]
}
function initial(tab: string, view?: View): Config {
  const config: Config = {
    version: 1, q: '', project_id: '', priority: '', status: '', category_id: '',
    date_field: tab === 'done' ? 'completed_date' : 'planned_date',
    period: '', from: '', to: '', group: '', sort: ''
  }
  if (view) {
    try {
      const saved = JSON.parse(view.config_json)
      if (saved.version !== 1) return config
      const fields = allCols[view.dataset_key === 'items' ? 'todo' : 'projects']
      for (const key of Object.keys(config)) {
        if (typeof saved[key] === 'string' && key !== 'version') Object.assign(config,{[key]:saved[key]})
      }
      if (Array.isArray(saved.columns)) {
        const seen = new Set<FieldKey>()
        const valid: Column[] = []
        for (const col of saved.columns) {
          if (!fields.includes(col?.key) || seen.has(col.key)) continue
          seen.add(col.key)
          const width = Number.isInteger(col.width) && col.width >= 80 && col.width <= 1200 ? col.width : undefined
          valid.push({key:col.key,width})
        }
        if (seen.has('name')) config.columns = valid
      }
    } catch { /* An unreadable view can still be reset from the toolbar. */ }
  }
  return config
}

function range(config: Config, today: string) {
  const day = (n: number) => shift(n, today)
  const monday = -((new Date(today).getUTCDay() + 6) % 7)
  const first = today.slice(0, 8) + '01'
  const year = today.slice(0, 4)
  switch (config.period) {
    case 'today': return [today,today]
    case 'prev': return [day(-1),day(-1)]
    case 'next': return [day(1),day(1)]
    case 'week': return [day(monday),day(monday+6)]
    case 'month': return [first,shift(-1,shift(31,first).slice(0,8)+'01')]
    case 'year': return [year+'-01-01',year+'-12-31']
    case 'last': return [day(-29),today]
    case 'soon': return [day(1),day(7)]
    case 'custom': return [config.from,config.to]
    default: return []
  }
}

function itemPath(tab: string, config: Config, today: string) {
  const { project_id, priority, category_id, status, date_field, q, sort, group } = config
  const [from,to] = range(config, today)
  const params = new URLSearchParams({view: tab.startsWith('view-') ? 'all' : tab})
  const empty_date = config.period === 'empty' ? '1' : ''
  const options = { project_id, priority, category_id, completed: status, q: q.trim(), sort, group, from, to, empty_date }
  for (const [key,value] of Object.entries(options)) if (value) params.set(key, value)
  if (config.period) params.set('date_field', date_field)
  return '/items?' + params
}

type Catalog = ReturnType<typeof catalogFor>
function catalogFor(data: Bootstrap) {
  const projects = new Map(data.projects.map(p => [p.id,p]))
  const categories = new Map(data.categories.map(c => [c.id,c.name]))
  return { projects, categories, priorities: data.priorities }
}

function filterProjects(data: Bootstrap, catalog: Catalog, tab: string, config: Config) {
  const term = config.q.trim().toLowerCase()
  const rows = data.projects.filter(p => (!config.category_id || p.category_id === +config.category_id)
    && (tab !== 'active' || p.status === 'active') && (!config.status || p.status === config.status)
    && (!term || [p.name,p.note,catalog.categories.get(p.category_id)].join(' ').toLowerCase().includes(term)))
  // Bootstrap is already ordered by descending creation time and ID.
  if (config.sort === 'created_at') rows.reverse()
  if (config.sort === 'name') rows.sort((a,b) => a.name.localeCompare(b.name,'zh-CN') || a.id-b.id)
  if (config.group === 'category_id') rows.sort((a,b) => a.category_id - b.category_id)
  return rows
}

function Select({name, label, choices, value}: {name:string, label:string, choices:Choice[], value:string}) {
  return <label>{label}<select name={name} defaultValue={value}>
    <option value="">不限</option>
    {choices.map(([key,title]) => <option key={key} value={key}>{title}</option>)}
  </select></label>
}

function choicesFor(key: FieldKey, data: Bootstrap, row?: Entry): Choice[] | undefined {
  switch (key) {
    case 'project_id': {
      const selected = row && isItem(row) ? row.project_id : undefined
      return data.projects.filter(p => p.status === 'active' || selected === p.id).map(p => [p.id,p.name])
    }
    case 'priority': return data.priorities.map((name,i) => [i+1,name])
    case 'category_id': return data.categories.map(c => [c.id,c.name])
    case 'completed': return [['0','未完成'],['1','已完成']]
    case 'status': return [['active','进行中'],['done','已完成']]
  }
}
function raw(row: Entry, key: FieldKey) {
  if (key === 'completed' && isItem(row)) return row.completed ? '1' : '0'
  return (row as Partial<Item & Project>)[key]?.toString() ?? ''
}
function parse(key: FieldKey, value: string) {
  if (key === 'completed') return value === '1'
  if (key === 'name') return value.trim()
  if (!value) return null
  if (['estimated_minutes','actual_minutes','project_id','priority','category_id'].includes(key)) return Number(value)
  return value
}

function Field({field, row, initialValue, done, focus, onCommit}: {
  field: FieldKey, row?: Entry, initialValue?: string, done?: boolean, focus?: boolean,
  onCommit?: (field: FieldKey, input: Controls) => void
}) {
  const { data } = useApp()
  const choices = choicesFor(field,data,row)
  const required = field === 'name' || field === 'project_id' || field === 'category_id' || (field === 'completed_date' && done)
  const type = field.endsWith('_date') ? 'date' : field.endsWith('_minutes') ? 'number' : 'text'
  const defaultValue = initialValue ?? (row ? raw(row,field) : field === 'priority' ? '4' : '')
  const props = {
    name: field, defaultValue, required, 'data-focus': focus || undefined,
    onBlur: (e: React.FocusEvent<Controls>) => { if (!choices) onCommit?.(field,e.currentTarget) }
  }
  return <label>{field === 'completed' ? '完成状态' : labels[field]}{required && <b className="req"> *</b>}
    {choices ? <select {...props} disabled={field === 'project_id' && !!row && isItem(row) && !!row.workout_id}
      onChange={e => onCommit?.(field,e.currentTarget)}>
      {field === 'project_id' && <option value="">请选择项目</option>}
      {field === 'category_id' && !choices.length && <option value="">暂无分类</option>}
      {choices.map(([k,v]) => <option key={k} value={k}>{v}</option>)}
    </select> : field.endsWith('note') ? <textarea {...props} rows={3}/> :
      <input {...props} type={type} min={type === 'number' ? 0 : undefined} step={type === 'number' ? 1 : undefined}
        pattern={field === 'name' ? '.*\\S.*' : undefined}/>}
  </label>
}

function Editor({title, submit, onClose, kind = 'dialog', action, children}: Close & {
  title:string, submit:(form:FormData)=>void | Promise<void>, kind?:'dialog'|'sheet', action:string, children:ReactNode
}) {
  const [busy,setBusy] = useState(false)
  return <Modal title={title} kind={kind} onClose={onClose} footer={<>
    <button className="outline" onClick={onClose}>取消</button>
    <button className="primary" form="entry" disabled={busy}>{busy ? '保存中…' : action}</button>
  </>}>
    <form id="entry" onSubmit={async e => {
      e.preventDefault()
      if (busy) return
      setBusy(true)
      try {
        await submit(new FormData(e.currentTarget))
        onClose()
      } catch { setBusy(false) }
    }}>{children}</form>
  </Modal>
}

function Create({project,onClose}: Close & {project:boolean}) {
  const { data, mutate, toast } = useApp()
  const [done,setDone] = useState(false)
  const fields: FieldKey[] = project ? ['name','category_id','note'] : done
    ? ['name','project_id','completed_date','completion_note'] : ['name','project_id','planned_date','priority','note']
  return <Editor title={project ? '新建项目' : '新建事项'} onClose={onClose} action={done ? '登记' : '创建'}
    submit={async form => {
      const values = Object.fromEntries(fields.map(k => [k,parse(k,String(form.get(k)))]))
      if (done) Object.assign(values,{completed:true,planned_date:values.completed_date,priority:4})
      await mutate(project ? '/projects' : '/items','POST',values)
      toast(project ? '已创建项目' : done ? '已登记完成事项' : values.planned_date ? '已添加待办事项' : '已加入待排期')
    }}>
    {!project && <div className="switch">
      <button type="button" className={!done?'chosen':''} onClick={()=>setDone(false)}>创建新待办</button>
      <button type="button" className={done?'chosen':''} onClick={()=>setDone(true)}>登记已完成</button>
    </div>}
    {fields.map(k => <Field key={k} field={k} initialValue={k === 'completed_date' ? data.today : undefined} done={done} focus={k === 'name'}/>)}
  </Editor>
}

function DeleteDialog({name,onClose,remove}: Close & {name:string,remove:()=>Promise<void>}) {
  return <Editor title="删除确认" onClose={onClose} submit={remove} action="确认删除">
    <p>确认删除「{name}」？</p>
  </Editor>
}

export function ItemDetail({item,onClose}: Close & {item:Item}) {
  return <Detail entry={item} onClose={onClose}/>
}

function Detail({entry,onClose}: Close & {entry:Entry}) {
  const { mutate, toast, data, openWorkout } = useApp()
  const [deleting,setDeleting] = useState(false)
  const [record,setRecord] = useState(entry)
  const [pending,setPending] = useState(0)
  const [saved,setSaved] = useState(false)
  const [failed,setFailed] = useState<Partial<Record<FieldKey,string>>>({})
  const queue = useRef(Promise.resolve())
  const confirmed = useRef(entry)
  const submitted = useRef<Partial<Record<FieldKey,string>>>({})
  const delayed = useRef<number | undefined>(undefined)
  const form = useRef<HTMLFormElement>(null)
  const workout = isItem(entry) && entry.workout_id
  const fields = isItem(entry) ? itemFields : projectFields
  useEffect(()=>()=>window.clearTimeout(delayed.current),[])

  function save(key: FieldKey, value: string) {
    submitted.current[key] = value
    setPending(n=>n+1)
    queue.current = queue.current.then(async () => {
      const parsed = parse(key,value)
      const change = { [key]: parsed }
      try {
        await mutate(pathFor(entry),'PATCH',change)
        if (key === 'completed') Object.assign(change,{completed_date:parsed ? data.today : null})
        if (key === 'completed_date' && parsed) Object.assign(change,{completed:true})
        confirmed.current = {...confirmed.current,...change}
        setRecord(confirmed.current)
        setSaved(true)
        setFailed(old => {
          const next = {...old}
          delete next[key]
          return next
        })
        // Keep the other completion control in sync without discarding unfinished text.
        const related = key === 'completed' ? 'completed_date' : key === 'completed_date' ? 'completed' : undefined
        if (related) {
          const field = form.current?.elements.namedItem(related) as Controls | null
          if (field && field !== document.activeElement) field.value = raw(confirmed.current,related)
        }
      } catch {
        setFailed(old=>({...old,[key]:value}))
      } finally {
        if (submitted.current[key] === value) delete submitted.current[key]
        setPending(n=>n-1)
      }
    })
  }

  function commit(key: FieldKey, input: Controls) {
    window.clearTimeout(delayed.current)
    if (!input.checkValidity() || (input.required && !input.value.trim())) {
      input.value = raw(confirmed.current,key)
      toast('输入无效，已恢复原值')
    } else if (input.value !== (submitted.current[key] ?? raw(confirmed.current,key)) || key in failed) {
      save(key,input.value)
    }
  }

  function debounceText(e: React.FormEvent<HTMLFormElement>) {
    const input = e.target
    if (!(input instanceof HTMLTextAreaElement || (input instanceof HTMLInputElement && input.type === 'text'))) return
    window.clearTimeout(delayed.current)
    if ((e.nativeEvent as InputEvent).isComposing) return
    delayed.current = window.setTimeout(()=>{
      if (input.isConnected && input.checkValidity()) commit(input.name as FieldKey,input)
    },600)
  }

  function close() {
    if (document.activeElement instanceof HTMLElement && form.current?.contains(document.activeElement)) {
      document.activeElement.blur()
    }
    onClose()
  }
  if (deleting) return <DeleteDialog name={record.name} onClose={()=>setDeleting(false)} remove={async()=>{
    await queue.current
    await mutate(pathFor(entry),'DELETE')
    toast('已删除')
    onClose()
  }}/>
  return <Modal title={isItem(entry)?'事项详情':'项目详情'} kind="drawer" onClose={close} footer={<>
    {!workout && <button className="danger" onClick={()=>setDeleting(true)}><Icon name="trash"/>删除</button>}
    <div className="push"/>
    {pending ? <small>保存中…</small> : Object.keys(failed).length ?
      <button className="danger" onClick={()=>Object.entries(failed).forEach(([key,value])=>save(key as FieldKey,value))}>保存失败 · 重试</button>
      : <small>{saved ? '已保存' : '更改自动保存'}</small>}
  </>}>
    <form id="entry" className="details" ref={form} onInput={debounceText} onSubmit={e=>{
      e.preventDefault()
      if (document.activeElement instanceof HTMLElement) document.activeElement.blur()
    }}>
      {fields.map(k=><Field key={k} field={k} row={record} done={isItem(record) && record.completed} onCommit={commit}/>)}
    </form>
    {!!workout && <button className="outline blue" onClick={async()=>{
      await queue.current
      onClose()
      openWorkout(workout)
    }}><Icon name="gym"/>查看关联训练</button>}
  </Modal>
}

function Inline({row,field,onClose}: Close & {row:Entry,field:FieldKey}) {
  const { mutate,toast } = useApp()
  const form = useRef<HTMLFormElement>(null)
  const finished = useRef(false)
  const [failed,setFailed] = useState(false)
  useLayoutEffect(()=>{
    const input = form.current!.elements[0] as Controls
    input.focus({preventScroll:true})
    if (input instanceof HTMLInputElement && input.type === 'text') input.select()
    if ('showPicker' in input && ['date','select-one'].includes(input.type)) {
      try { input.showPicker() } catch { /* Native pickers may require a second click. */ }
    }
  },[])
  async function finish(save: boolean) {
    if (finished.current) return
    finished.current = true
    const input = form.current!.elements[0] as Controls
    if (save && input.value !== raw(row,field)) {
      if (!input.checkValidity() || (input.required && !input.value.trim())) {
        toast('输入无效，已恢复原值')
      } else {
        try {
          await mutate(pathFor(row),'PATCH',{[field]:parse(field,input.value)})
        } catch {
          finished.current = false
          setFailed(true)
          return
        }
      }
    }
    onClose()
  }
  return <form ref={form} className="inline" onBlur={e=>{
    if (!e.currentTarget.contains(e.relatedTarget)) void finish(true)
  }} onSubmit={e=>{e.preventDefault();void finish(true)}} onKeyDown={e=>{
    if (e.key === 'Escape') {e.stopPropagation();void finish(false)}
    if (e.key === 'Enter' && !e.nativeEvent.isComposing && !e.shiftKey) {e.preventDefault();void finish(true)}
  }}>
    <Field field={field} row={row} done={isItem(row) && row.completed} onCommit={()=>void finish(true)}/>
    {failed && <button type="submit" className="danger">重试</button>}
  </form>
}

function ProjectName({project}: {project?:Project}) {
  return <span className="project-link" style={{'--color':colors[((project?.id || 1)-1)%6]} as CSSProperties}>
    <Icon name="projects" size={15}/><span>{project?.name || '—'}</span>
  </span>
}
function Priority({level,catalog}: {level:number,catalog:Catalog}) {
  return <span className={'tag c'+[0,1,2,4,0,3,5][level]}>
    <i className="bars"><i/><i style={{opacity:level<5?1:.3}}/><i style={{opacity:level<4?1:.3}}/></i>
    {catalog.priorities[level-1]}
  </span>
}
function Status({project}: {project:Project}) {
  return project.status === 'done' ? <span className="tag c3">已完成</span> : <span className="tag c0">进行中</span>
}

function Tick({item}: {item:Item}) {
  const { mutate, toast } = useApp()
  const [pending,setPending] = useState(false)
  const completed = pending ? !item.completed : item.completed
  const label = (completed?'取消完成 ':'完成 ')+item.name
  async function toggle() {
    setPending(true)
    try {
      await mutate(pathFor(item),'PATCH',{completed:!item.completed})
      toast(item.completed ? '已取消完成' : '已完成「'+item.name+'」',()=>{
        const {completed,completed_date,completed_at} = item
        void mutate(pathFor(item),'PATCH',{completed,completed_date,completed_at}).catch(()=>{})
      })
    } catch { /* The shared mutation handler reports the error. */ }
    finally { setPending(false) }
  }
  return <button className={'tick'+(completed?' checked':'')} disabled={pending}
    aria-label={label} title={label} aria-pressed={completed} onClick={e=>{e.stopPropagation();void toggle()}}>
    {completed && <Icon name="check"/>}
  </button>
}

function Cell({row,field,catalog}: {row:Entry,field:FieldKey,catalog:Catalog}) {
  const [editing,setEditing] = useState(false)
  const { toast } = useApp()
  if (field === 'completed' && isItem(row)) return <Tick item={row}/>
  if (editing) return <Inline row={row} field={field} onClose={()=>setEditing(false)}/>
  let text = raw(row,field)
  if (field === 'category_id') text = catalog.categories.get(row.category_id) ?? ''
  if (field === 'category_id' && isItem(row)) return <span className="cut" title={text}>{text}</span>
  let tag: ReactNode
  if (field === 'project_id' && isItem(row)) {
    const project = catalog.projects.get(row.project_id)
    text = project?.name ?? ''
    tag = <ProjectName project={project}/>
  } else if (field === 'priority' && isItem(row)) {
    text = catalog.priorities[row.priority-1]
    tag = <Priority level={row.priority} catalog={catalog}/>
  } else if (field === 'status' && !isItem(row)) {
    text = row.status === 'done' ? '已完成' : '进行中'
    tag = <Status project={row}/>
  }
  const label = labels[field]+' · '+(text || '点击编辑')
  return <button className="cellbtn" aria-label={label} title={label} onClick={()=>{
    if (field === 'project_id' && isItem(row) && row.workout_id) toast('已关联训练，需保留健身项目')
    else setEditing(true)
  }}>
    <span className="cut">{tag || text || <span className="mute">—</span>}</span>
  </button>
}

function Card({row,catalog,detail}: {row:Entry,catalog:Catalog,detail:()=>void}) {
  return <article className="card" onClick={detail}>
    {isItem(row) && <Tick item={row}/>}
    <div className="cardbody">
      <strong>{row.name}</strong>
      <div className="meta">{isItem(row)
        ? <><ProjectName project={catalog.projects.get(row.project_id)}/><Priority level={row.priority} catalog={catalog}/></>
        : <><Status project={row}/>{catalog.categories.get(row.category_id)}</>}</div>
      {row.note && <p>{row.note}</p>}
    </div>
    <button className="icon" aria-label={'打开详情 · '+row.name}><Icon name="right"/></button>
  </article>
}

type Header = {value:string,count:number,index:number}
type Segment = {id:string, first:boolean, last:boolean} & ({header:Header} | {row:Row<Entry>, index:number})

function segments(rows: Row<Entry>[], group: Group, folded: Set<string>, today: string, tab: string) {
  const result: Segment[] = []
  let header: Header | undefined
  let ordinal = 0
  for (const row of rows) {
    const entry = row.original
    if (group !== 'none') {
      let value = raw(entry,group)
      if (tab === 'todo' && value < today) value = today
      if (!header || header.value !== value) {
        if (result.length) result[result.length-1].last = true
        header = {value,count:isItem(entry) ? entry.group_count ?? 0 : 0,index:header ? header.index+1 : 0}
        result.push({id:'g-'+value,first:true,last:false,header})
        ordinal = 0
      }
      if (!isItem(entry)) header.count++
      if (folded.has(value)) continue
    }
    result.push({id:row.id,first:!result.length,last:false,row,index:++ordinal})
  }
  if (result.length) result[result.length-1].last = true
  return result
}

function GroupLabel({header,group,today,catalog}: {header:Header,group:Group,today:string,catalog:Catalog}) {
  const {value,index} = header
  if (group === 'project_id') return <ProjectName project={catalog.projects.get(+value)}/>
  if (group === 'priority') return <Priority level={+value} catalog={catalog}/>
  if (group === 'category_id') return <span className={'tag c'+index%5}>{catalog.categories.get(+value)}</span>
  return <><span className={'tag c'+[0,3,4,2,5][index%5]}>{value ? fmt(value) : '日期为空'}</span>
    {value === today && <span className="today">今天</span>}</>
}

function Grid({rows,tab,group,columns,catalog,detail,total,loadMore,loading,error}: {
  rows:Entry[], tab:string, group:Group, columns:Column[], catalog:Catalog,
  detail:(entry:Entry)=>void, total:number, loadMore?:()=>void, loading:boolean, error:boolean
}) {
  const { data, mobile } = useApp()
  const [folded,setFolded] = useState(new Set<string>())
  const scroller = useRef<HTMLDivElement>(null)
  const definitions = useMemo(()=>columns.map(col=>({id:col.key,accessorKey:col.key})),[columns])
  const table = useReactTable({
    data:rows, columns:definitions, getCoreRowModel:getCoreRowModel(), getRowId:row=>String(row.id)
  })
  const rowModel = table.getRowModel().rows
  const list = useMemo(()=>segments(rowModel,group,folded,data.today,tab),[rowModel,group,folded,data.today,tab])
  const layout = columns.map(c=>c.width ? c.width+'px' : widths[c.key] || '145px')
  const min = layout.reduce((n,w)=>n+parseInt(w.replace('minmax(','')),46)
  const style = {'--cols':'46px '+layout.join(' '),'--min':min+'px'} as CSSProperties
  const margin = mobile ? 0 : 38
  const virtual = useVirtualizer({
    count:list.length, getScrollElement:()=>scroller.current, getItemKey:i=>list[i].id,
    scrollMargin:margin, overscan:12,
    estimateSize:i=>('header' in list[i] ? (mobile ? 46 : 43) : (mobile ? 107 : 42)) + (list[i].first ? 13 : 0) + Number(list[i].last)
  })
  const visible = virtual.getVirtualItems()
  const end = visible.at(-1)?.index ?? -1
  // The last collapsed group can span many pages. Its count already covers
  // the remaining rows, so wait for expansion before requesting those pages.
  const last = list.at(-1)
  const covered = !!last && 'header' in last && list.reduce((sum,s)=>sum+('header' in s?s.header.count:0),0)>=total
  useEffect(()=>{
    if (!covered && !loading && !error && end >= list.length-15) loadMore?.()
  },[covered,loadMore,loading,error,end,list.length])
  function toggle(value:string) {
    const next = new Set(folded)
    if (next.has(value)) next.delete(value)
    else next.add(value)
    setFolded(next)
  }
  return <div className="scroll results" ref={scroller}>
    <div className="table" style={style}>
      {!mobile && <div className="grid head"><div>#</div>
        {columns.map(({key})=><div key={key} className={classes[key]||key}><Icon name={icons[key]||'text'} size={14}/>{labels[key]}</div>)}
      </div>}
      <div className="table-body" style={{height:virtual.getTotalSize()}}>
        {visible.map(v=>{
          const segment = list[v.index]
          let content
          if ('header' in segment) {
            const {header} = segment
            const closed = folded.has(header.value)
            content = <button className="ghead" aria-expanded={!closed} onClick={()=>toggle(header.value)}>
              <Icon name={closed?'right':'down'} size={15}/>
              <GroupLabel header={header} group={group} today={data.today} catalog={catalog}/>
              <small>{header.count} 条</small>
            </button>
          } else {
            const row = segment.row.original
            const label = '打开详情 · '+row.name
            content = mobile ? <Card row={row} catalog={catalog} detail={()=>detail(row)}/> :
              <div className="grid row">
                <button className="index" title={label} aria-label={label} onClick={()=>detail(row)}>
                  <span>{segment.index}</span><Icon name="open" size={15}/>
                </button>
                {segment.row.getVisibleCells().map(cell=>{
                  const key = cell.column.id as FieldKey
                  return <div key={key} className={classes[key]||key}><Cell row={row} field={key} catalog={catalog}/></div>
                })}
              </div>
          }
          return <div key={v.key} ref={virtual.measureElement} data-index={v.index}
            className={'table-segment'+(segment.first?' first':'')+(segment.last?' last':'')}
            style={{transform:'translateY('+(v.start-margin)+'px)'}}>
            <div className="block">{content}</div>
          </div>
        })}
      </div>
      {loadMore && !covered && <button className="table-next blue" disabled={loading} onClick={loadMore}>
        {loading ? '加载中…' : error ? '加载失败 · 重试' : '加载更多'}
      </button>}
    </div>
  </div>
}

function Filters({project,config,fixed,apply,clear,onClose}: Close & {
  project:boolean, config:Config, fixed:boolean, apply:(config:Config)=>void, clear:()=>void
}) {
  const { data } = useApp()
  const [period,setPeriod] = useState(config.period)
  const [from,setFrom] = useState(config.from)
  return <Editor title="筛选" action="应用" kind="sheet" onClose={onClose} submit={form=>{
    apply({...config,...Object.fromEntries(form)})
  }}>
    {!project && <>
      <Select name="project_id" label="项目" choices={data.projects.map(p=>[p.id,p.name])} value={config.project_id}/>
      <Select name="priority" label="优先级" choices={choicesFor('priority',data)!} value={config.priority}/>
    </>}
    <Select name="category_id" label="分类" choices={choicesFor('category_id',data)!} value={config.category_id}/>
    {!fixed && <Select name="status" label="状态" choices={choicesFor(project?'status':'completed',data)!} value={config.status}/>}
    {!project && <>
      <label>日期字段<select name="date_field" defaultValue={config.date_field}>
        <option value="planned_date">计划日期</option><option value="completed_date">完成日期</option>
      </select></label>
      <label>日期范围<select name="period" value={period} onChange={e=>setPeriod(e.target.value)}>
        <option value="">不限</option>
        {periods.map(([key,label])=><option key={key} value={key}>{label}</option>)}
      </select></label>
      {period === 'custom' && <>
        <label>起始日期<input type="date" name="from" value={from} onChange={e=>setFrom(e.target.value)} required/></label>
        <label>结束日期<input type="date" name="to" min={from} defaultValue={config.to} required/></label>
      </>}
    </>}
    <button type="button" className="blue" onClick={clear}><Icon name="reset"/>清空筛选</button>
  </Editor>
}

function Columns({page,columns,apply,onClose}: Close & {
  page:Page,columns:Column[],apply:(columns:Column[])=>void
}) {
  const [order,setOrder] = useState([...columns.map(c=>c.key),...allCols[page].filter(k=>!columns.some(c=>c.key===k))])
  function move(i:number,direction:number) {
    const copy = [...order]
    const [moved] = copy.splice(i,1)
    copy.splice(i+direction,0,moved)
    setOrder(copy)
  }
  return <Editor title="字段配置" action="应用" kind="sheet" onClose={onClose} submit={form=>{
    apply(order.filter(key=>key==='name' || form.has(key)).map(key=>({key,width:Number(form.get('width-'+key))||undefined})))
  }}>
    <p className="help">勾选显示字段，用箭头调整顺序。列宽留空时自动适应。</p>
    {order.map((key,i)=>{
      const column = columns.find(c=>c.key===key)
      return <div key={key} className="column-option">
        <label className="checkline"><input type="checkbox" name={key} disabled={key==='name'} defaultChecked={!!column}/>{labels[key]}</label>
        <input type="number" min={80} max={1200} name={'width-'+key} placeholder="自动" defaultValue={column?.width} aria-label={labels[key]+'列宽'}/>
        <button type="button" className="icon" title="上移" aria-label={'上移'+labels[key]} disabled={!i} onClick={()=>move(i,-1)}>↑</button>
        <button type="button" className="icon" title="下移" aria-label={'下移'+labels[key]} disabled={i===order.length-1} onClick={()=>move(i,1)}>↓</button>
      </div>
    })}
  </Editor>
}

type Panel = 'new'|'filter'|'sort'|'group'|'columns'|'save'|'options'|'views'|'delete'
type Tab = {key:string, label:string, count?:number, view?:View}

function Menu({panel,page,config,apply,tab,tabs,changeTab,clear,open,onClose}: Close & {
  panel:Panel, page:Page, config:Config, apply:(config:Config)=>void, tab:Tab,
  tabs:Tab[], changeTab:(key:string,settings?:Config)=>void, clear:()=>void, open:(panel:Panel)=>void
}) {
  const { mutate,toast } = useApp()
  const project = page === 'projects'
  const fixed = tab.key !== 'all' && !tab.view
  const config_json = JSON.stringify(config)
  const dataset_key = project ? 'projects' : 'items'
  const view = tab.view
  const columns = config.columns || (fixedCols[tab.key] || allCols[page]).map(key=>({key}))
  if (panel === 'new') return <Create project={project} onClose={onClose}/>
  if (panel === 'filter') return <Filters {...{project,config,fixed,apply,clear,onClose}}/>
  if (panel === 'columns') return <Columns {...{page,columns,onClose}} apply={columns=>apply({...config,columns})}/>
  if (panel === 'sort' || panel === 'group' || panel === 'views') {
    const sorting = panel === 'sort'
    const switching = panel === 'views'
    const choices: Choice[] = switching ? tabs.map(t=>[t.key,t.label]) : sorting ?
      [['','默认排序'],['-created_at','创建时间 · 从新到旧'],['created_at','创建时间 · 从旧到新'],['name','名称 · 升序']] :
      [['','默认分组'],['none','不分组'],['category_id','分类']]
    if (!project && !switching) {
      if (sorting) choices.push(['priority','优先级 · 从高到低'],['planned_date','计划日期 · 从早到晚'],['completed_date','完成日期 · 从晚到早'])
      else choices.push(['project_id','项目'],['priority','优先级'],['planned_date','计划日期'],['completed_date','完成日期'])
    }
    return <Modal title={switching ? '切换视图' : sorting ? '排序' : '分组'} kind="sheet" onClose={onClose}>
      {choices.map(([value,label])=>{
        const active = value === (switching ? tab.key : config[panel])
        return <button key={value} className={'menuitem'+(active?' blue':'')} onClick={()=>{
          if (switching) changeTab(String(value))
          else apply({...config,[panel]:value})
        }}>{label}{active && <Icon name="check"/>}</button>
      })}
    </Modal>
  }
  if (panel === 'save') return <Editor title="另存为视图" action="保存" onClose={onClose} submit={async form=>{
    const name = String(form.get('name')).trim()
    const result = await mutate('/views','POST',{name,dataset_key,config_json})
    changeTab('view-'+result.id,config)
    toast('已保存为新视图')
  }}>
    <label>视图名称<b className="req"> *</b><input name="name" required data-focus pattern={'.*\\S.*'}/></label>
  </Editor>
  if (panel === 'delete' && view) return <DeleteDialog name={view.name} onClose={onClose} remove={async()=>{
    await mutate('/views/'+view.id,'DELETE')
    changeTab('all')
    toast('已移除视图')
  }}/>
  return <Modal title="更多操作" kind="sheet" onClose={onClose}>
    {!fixed && <button className="menuitem" onClick={()=>open('columns')}><Icon name="columns"/>字段配置</button>}
    <button className="menuitem" onClick={()=>changeTab(tab.key)}><Icon name="reset"/>恢复默认设置</button>
    {!fixed && <button className="menuitem" onClick={()=>open('save')}><Icon name="save"/>另存为视图</button>}
    {view && <>
      <button className="menuitem" onClick={async()=>{
        try {
          await mutate('/views/'+view.id,'PATCH',{name:view.name,dataset_key,config_json})
          toast('已更新视图')
          onClose()
        } catch { /* Keep the menu open to retry. */ }
      }}><Icon name="save"/>保存当前视图</button>
      <button className="menuitem danger" onClick={()=>open('delete')}><Icon name="trash"/>移除视图</button>
    </>}
  </Modal>
}

export default function Tables({page}: {page:Page}) {
  return <TablePage key={page} page={page}/>
}

function TablePage({page}: {page:Page}) {
  const {data,mobile,toast} = useApp()
  const project = page === 'projects'
  const [active,setActive] = useState(project?'active':'todo')
  const [config,setConfig] = useState(()=>initial(active))
  const [panel,open] = useState<Panel>()
  const [entry,detail] = useState<Entry>()
  const [search,setSearch] = useState(false)
  const [term,setTerm] = useState('')
  const current = useRef<HTMLButtonElement>(null)
  const catalog = useMemo(()=>catalogFor(data),[data])
  const views = data.views.filter(view=>view.dataset_key===(project?'projects':'items'))
  const counts = useQueries({queries:views.map(view=>{
    const path = itemPath('all',{...initial('all',view),group:'none',sort:''},data.today)
    return {
      queryKey:['view-count',view.id,path], enabled:!project && !mobile,
      queryFn:async()=> (await api<ItemPage>(path+'&limit=1')).total
    }
  })})
  const tabs: Tab[] = Object.entries(builtins[page]).map(([key,label])=>({
    key,label,count:project ? key==='active' ? data.projects.filter(p=>p.status==='active').length : data.projects.length
      : data.counts[key as keyof Bootstrap['counts']]
  }))
  views.forEach((view,i)=>tabs.push({
    key:'view-'+view.id,label:view.name,view,
    count:project ? filterProjects(data,catalog,'all',initial('all',view)).length : counts[i].data
  }))
  const tab = tabs.find(t=>t.key===active) || tabs[0]
  const fixed = active !== 'all' && !tab.view
  const group = config.group || defaultGroup[active] || 'none'
  const columns = useMemo(()=>config.columns || (fixedCols[active] || allCols[page]).map(key=>({key})),[config.columns,active,page])
  const filters = [config.project_id,config.priority,config.category_id,config.status,config.period].filter(Boolean).length
  const filtered = filters > 0 || !!term
  const selected = useMemo(()=>({...config,q:term}),[config,term])
  const path = itemPath(active,selected,data.today)
  const items = useInfiniteQuery({
    queryKey:['items',data.today,path], enabled:!project,
    initialPageParam:0,
    queryFn:({pageParam,signal})=>api<ItemPage>(path+'&limit=100&offset='+pageParam,{signal}),
    getNextPageParam:(last,_pages,offset)=>last.rows.length && offset+last.rows.length<last.total ? offset+last.rows.length : undefined
  })
  const rows = useMemo(()=>project ? filterProjects(data,catalog,active,selected)
    : items.data?.pages.flatMap(p=>p.rows) ?? [],[project,data,catalog,active,selected,items.data])

  const onClose = ()=>open(undefined)
  function apply(next: Config) {
    setConfig(next)
    setTerm(next.q)
    onClose()
  }
  function changeTab(key:string,settings?:Config) {
    const next = settings || initial(key,tabs.find(t=>t.key===key)?.view)
    setActive(key)
    setSearch(!!next.q)
    apply(next)
  }
  function clear() {
    const {columns,group,sort} = config
    apply({...initial(active),columns,group,sort})
    setSearch(false)
  }
  function toggleSearch() {
    if (search) apply({...config,q:''})
    setSearch(!search)
  }
  useEffect(()=>{
    const timer = setTimeout(()=>setTerm(config.q),200)
    return ()=>clearTimeout(timer)
  },[config.q])
  useEffect(()=>{
    document.addEventListener('table-search',toggleSearch)
    return ()=>document.removeEventListener('table-search',toggleSearch)
  })
  useEffect(()=>{
    current.current?.scrollIntoView({block:'nearest',inline:'nearest'})
  },[tab.key])
  function configure(panel:Panel) {
    if (fixed) toast('固定视图保留默认设置，请在全部'+(project?'项目':'事项')+'中配置')
    else open(panel)
  }

  return <>
    <div className="tabs">
      <div className="tabscroll">{tabs.map(t=><button key={t.key} ref={active===t.key?current:undefined}
        className={active===t.key?'current':''} onClick={()=>changeTab(t.key)}>
        {t.label}{!mobile && <small>{t.count ?? '…'}</small>}
      </button>)}</div>
      {mobile ? <button className="icon" aria-label="显示全部视图" onClick={()=>open('views')}><Icon name="down"/></button> :
        <button className="primary" onClick={()=>open('new')}><Icon name="plus"/>新建</button>}
    </div>
    <div className="tools">
      <button className={filters?'lit':''} onClick={()=>open('filter')}><Icon name="filter"/>筛选{filters?' · '+filters:''}</button>
      <button className={config.sort?'lit':''} onClick={()=>configure('sort')}><Icon name="sort"/>排序</button>
      <button className={group!=='none'?'lit':''} onClick={()=>configure('group')}><Icon name="group"/>分组{group!=='none'?' · '+labels[group]:''}</button>
      {!mobile && <button className={config.columns?'lit':''} onClick={()=>configure('columns')}><Icon name="columns"/>字段配置</button>}
      <div className="push"/>
      {!mobile && <button className={'icon'+(search?' lit':'')} aria-label="查找" title="查找" onClick={toggleSearch}><Icon name="search"/></button>}
      {!fixed && !mobile && <button className="outline blue" onClick={()=>open('save')}><Icon name="save"/>另存为视图</button>}
      <button className="icon" aria-label="更多操作" title="更多操作" onClick={()=>open('options')}><Icon name="more"/></button>
    </div>
    {search && <div className="searchbar">
      <Icon name="search"/>
      <input id="query" aria-label="查找" placeholder={project?'查找名称、分类或备注':'查找名称、项目或备注'}
        autoFocus value={config.q} onChange={e=>setConfig({...config,q:e.target.value})}
        onKeyDown={e=>{if(e.key==='Escape' && !e.nativeEvent.isComposing) toggleSearch()}}/>
      <button className="icon" aria-label="清除并关闭" onClick={toggleSearch}><Icon name="close"/></button>
    </div>}
    {rows.length ? <Grid key={active+path} {...{rows,group,columns,catalog,detail}} tab={active} total={items.data?.pages[0]?.total ?? rows.length}
      loadMore={items.hasNextPage ? ()=>void items.fetchNextPage() : undefined}
      loading={items.isFetching} error={items.isFetchNextPageError}/> :
      <div className="scroll results"><div className="empty">
        <Icon name="group" size={34}/>
        {!project && items.isPending ? <b>加载中…</b> : !project && items.isError ?
          <><b>加载失败</b><button className="outline" onClick={()=>void items.refetch()}>重试</button></> :
          filtered ? <><b>暂无匹配的记录</b><button className="outline" onClick={clear}>清除筛选</button></> :
          <><b>还没有记录</b><button className="outline" onClick={()=>open('new')}>新建</button></>}
      </div></div>}
    {mobile && <button className="icon fab" aria-label="新建" onClick={()=>open('new')}><Icon name="plus"/></button>}
    {panel && <Menu key={panel} {...{panel,page,config,apply,tab,tabs,changeTab,clear,open,onClose}}/>}
    {entry && <Detail entry={entry} onClose={()=>detail(undefined)}/>}
  </>
}
