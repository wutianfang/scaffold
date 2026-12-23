import {createContext, useContext, useLayoutEffect, useRef, type ReactNode} from 'react'
import {createPortal} from 'react-dom'
import {paths} from './icons'

type RecordBase = {id:number; created_at:string; updated_at:string}
type Category = {id:number; name:string}
export type Item = RecordBase & {
  name:string; project_id:number; category_id:number; completed:boolean; priority:number
  note:string|null; completion_note:string|null; estimated_minutes:number|null; actual_minutes:number|null
  planned_date:string|null; completed_date:string|null; completed_at:string|null
  workout_id?:number|null; group_count?:number
}
export type Project = RecordBase & {
  name:string; category_id:number; status:'active'|'done'; note:string|null
}
export type View = RecordBase & {
  name:string; dataset_key:'items'|'projects'; config_json:string; sort_order:number
}
export type Bootstrap = {
  today:string; categories:Category[]; projects:Project[]; workout_categories:Category[]
  views:View[]; counts:{todo:number; done:number; unscheduled:number; all:number}; priorities:string[]
}
type AppState = {
  data:Bootstrap; mobile:boolean
  toast:(message:string, undo?:()=>void)=>void
  openWorkout:(id:number)=>void
  mutate:(path:string, method:'POST'|'PATCH'|'DELETE', body?:object)=>Promise<{id:number}>
}
export const AppContext=createContext<AppState|null>(null)
export function useApp() {
  const ctx=useContext(AppContext)
  if(!ctx)throw new Error('缺少应用上下文')
  return ctx
}
export async function api<T>(path:string, options?:RequestInit):Promise<T> {
  const res=await fetch('/api'+path,{signal:AbortSignal.timeout(25000),...options})
  if(!res.ok) {
    const data=await res.json().catch(()=>null)
    throw new Error(data?.message || '服务请求失败 ('+res.status+')')
  }
  return res.json()
}
export const shift=(n:number,base:string)=>new Date(Date.parse(base)+n*86400000).toISOString().slice(0,10)
export const fmt=(d:string)=>d?d.replaceAll('-','/')+' 星期'+'日一二三四五六'[new Date(d).getUTCDay()]:'未排期'
export function Icon({name,size=16}:{name:string;size?:number}) {
  return <svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor"
    strokeWidth={name==='more'?3.6:1.8} strokeLinejoin="round" strokeLinecap="round" aria-hidden>
    <path d={paths[name]||paths.stats}/>
  </svg>
}
export function Modal({title,children,onClose,kind='dialog',footer}:{
  title:string; children:ReactNode; onClose:()=>void; kind?:'drawer'|'dialog'|'sheet';footer?:ReactNode
}){
  const ref=useRef<HTMLElement>(null)
  useLayoutEffect(()=>{
    const prev=document.activeElement as HTMLElement|null
    const dialog=ref.current!
    const focus=dialog.querySelector<HTMLElement>('[data-focus]')||dialog.querySelector('button')
    focus?.focus({preventScroll:true})
    return ()=>{if(prev?.isConnected)prev.focus({preventScroll:true})}
  },[])
  return createPortal(<div className="overlay">
    <div className="shade" onClick={onClose}/>
    <section ref={ref} role="dialog" aria-modal aria-label={title} className={'layer '+kind}
      onKeyDown={e=>{
        if(e.key==='Escape'&&!e.nativeEvent.isComposing){e.stopPropagation();onClose()}
        if(e.key!=='Tab')return
        const controls=ref.current!.querySelectorAll<HTMLElement>('button:enabled,input:enabled:not([type=hidden]),select:enabled,textarea:enabled')
        const first=controls[0],last=controls[controls.length-1]
        if(document.activeElement===(e.shiftKey?first:last)){
          e.preventDefault();(e.shiftKey?last:first).focus()
        }
      }}>
      <div className="ltitle"><h2>{title}</h2><button type="button" className="icon" aria-label="关闭" onClick={onClose}><Icon name="close"/></button></div>
      <div className="inside">{children}</div>
      {footer&&<div className="actions">{footer}</div>}
    </section>
  </div>,document.getElementById('overlays')!)
}
