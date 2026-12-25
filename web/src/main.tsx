import { lazy, Suspense, useCallback, useEffect, useRef, useState, type CSSProperties } from 'react'
import { createRoot } from 'react-dom/client'
import { QueryClient, QueryClientProvider, useQuery } from '@tanstack/react-query'
import { api, AppContext, fmt, Icon, type Bootstrap } from './shared'
import './base.css'
import './style.css'
import Tables from './Tables'
import Gym from './Gym'

const Dashboard = lazy(()=>import('./Dashboard'))
const client = new QueryClient({defaultOptions:{queries:{retry:1,staleTime:10000,networkMode:'always'}}})
const sections = [
  ['事项',['todo','projects','stats']], ['运动',['gym','run','sportStats']],
  ['账单',['bills','budget','moneyStats']], ['单词',['course','study']]
] as const
const titles = {todo:'待办',projects:'项目',stats:'仪表盘',gym:'健身',run:'跑步',sportStats:'仪表盘',bills:'收支',budget:'预算',moneyStats:'仪表盘',course:'课程',study:'复习'}
type Page = keyof typeof titles
const colors:Partial<Record<Page,string>>={todo:'#4779fa',projects:'#f1a13c',stats:'#8165e8',gym:'#20b28f',run:'#3e9ce6',sportStats:'#8a75e9'}
function Badge({id}:{id:Page}){
  return <span className="badge" style={{'--color':colors[id]||'#afb6c2'} as CSSProperties}><Icon name={id} size={15}/></span>
}
function current():Page{
  const key=location.hash.slice(1)
  return Object.hasOwn(colors,key)?key as Page:'todo'
}
const small=matchMedia('(max-width:720px)')
function App(){
  const [page,setPage]=useState(current)
  const [mobile,setMobile]=useState(small.matches)
  const [collapsed,setCollapsed]=useState(false)
  const [nav,setNav]=useState(false)
  const [folders,setFolders]=useState<string[]>([])
  const [gymCalendar,setGymCalendar]=useState(false)
  const [workout,target]=useState<number>()
  const [notice,setNotice]=useState<{message:string;undo?:()=>void}>()
  const timer=useRef<number>(0)
  const toast=useCallback((message:string,undo?:()=>void)=>{
    clearTimeout(timer.current)
    setNotice({message,undo})
    timer.current=window.setTimeout(()=>setNotice(undefined),5000)
  },[])
  const mutate=useCallback(async(path:string,method:'POST'|'PATCH'|'DELETE',body?:object)=>{
    try {
      const result=await api<{id:number}>(path,{method,headers:{'Content-Type':'application/json'},body:JSON.stringify(body)})
      await client.invalidateQueries()
      return result
    } catch(err) {
      toast(err instanceof Error ? err.message : '保存失败，请重试')
      throw err
    }
  },[toast])
  const {data,error,refetch}=useQuery({queryKey:['bootstrap'], queryFn:()=>api<Bootstrap>('/bootstrap'), refetchOnWindowFocus:'always'})
  useEffect(()=>{
    const resize=()=>{setMobile(small.matches);setNav(false)}
    const route=()=>{setPage(current());setNav(false);if(current()!=='gym')target(undefined)}
    const escape=(e:KeyboardEvent)=>{if(e.key==='Escape')setNav(false)}
    small.addEventListener('change',resize)
    window.addEventListener('hashchange',route)
    window.addEventListener('keydown',escape)
    return ()=>{
      small.removeEventListener('change',resize)
      window.removeEventListener('hashchange',route)
      window.removeEventListener('keydown',escape)
    }
  },[])
  useEffect(()=>{
    // 04:00 Beijing is midnight on the UTC+4 business-day clock.
    const ms=86400000-((Date.now()+14400000)%86400000)+500
    const id=window.setTimeout(()=>void client.invalidateQueries(),ms)
    return ()=>clearTimeout(id)
  },[data?.today])
  useEffect(()=>{document.title=titles[page]+' · 个人助理'},[page])
  if(!data&&!error)return null
  if(!data)return <div id="app"><div className="empty">
    <b>无法读取数据</b><button className="outline" onClick={()=>void refetch()}>重试</button>
  </div></div>
  const go=(id:Page)=>{location.hash=id;setPage(id);setNav(false)}
  const openWorkout=(id:number)=>{setGymCalendar(false);target(id);go('gym')}
  const toggle=()=>mobile?setNav(!nav):setCollapsed(!collapsed)
  return <AppContext.Provider value={{data,mobile,mutate,toast,openWorkout}}>
    <div id="app" className={mobile?(nav?'nav-open':''):(collapsed?'narrow':'')}>
      <aside id="sidebar">
        <div className="brand"><img alt="" src="/logo.svg"/><b>个人助理</b>
          <button className="icon" aria-label="收起导航" onClick={toggle}><Icon name={mobile?'close':'side'}/></button>
        </div>
        <nav>{sections.map(([name,ids],index)=>{
          const hidden=folders.includes(name)
          return <section className="navgroup" key={name}>
            <button className="folder" aria-expanded={!hidden} onClick={()=>setFolders(hidden?folders.filter(n=>n!==name):[...folders,name])}>
              <Icon name={hidden?'right':'down'}/>{name}
            </button>
            {!hidden&&ids.map(id=><button key={id} className={'navitem '+(page===id?'active':'')}
              disabled={index>1} onClick={()=>{target(undefined);go(id)}}>
              <Badge id={id}/>{titles[id]}{id==='todo'&&<small>{data.counts.todo}</small>}
            </button>)}
          </section>
        })}</nav>
      </aside>
      {nav&&<div className="shade nav-shade" onClick={()=>setNav(false)}/>}
      <main>
        <header>
          {(mobile||collapsed)&&<button className="icon" onClick={toggle} aria-label="展开导航"><Icon name="menu"/></button>}
          {mobile?<button className="mobile-title" onClick={toggle}>{titles[page]}</button>:<h1><Badge id={page}/>{titles[page]}</h1>}
          <div className="push"/>
          {!mobile&&<span className="date"><Icon name="date"/>{fmt(data.today)}</span>}
          {mobile&&page==='gym'&&!gymCalendar&&
            <button className="primary" onClick={()=>document.dispatchEvent(new Event('new-workout'))}><Icon name="plus"/>训练</button>}
          {mobile&&page!=='gym'&&
            <button className="icon" aria-label="查找" onClick={()=>document.dispatchEvent(new Event('table-search'))}><Icon name="search"/></button>}
        </header>
        {error&&<button className="danger" onClick={()=>void refetch()}>刷新失败，点击重试</button>}
        {page==='todo'||page==='projects'?<Tables page={page} key={page}/>:
          page==='gym'?<Gym calendar={gymCalendar} setCalendar={setGymCalendar} selected={workout} clear={()=>target(undefined)}/>:
          page==='stats'?<Suspense fallback={<div className="empty">加载图表…</div>}><Dashboard/></Suspense>:
          <div className="empty"><Icon name={page} size={32}/>暂未开放</div>}
      </main>
      <div id="overlays"/>
      {notice&&<div id="notice" role="status">{notice.message}{notice.undo&&<button onClick={()=>{setNotice(undefined);notice.undo?.()}}>撤销</button>}</div>}
    </div>
  </AppContext.Provider>
}
createRoot(document.getElementById('root')!).render(<QueryClientProvider client={client}><App/></QueryClientProvider>)
