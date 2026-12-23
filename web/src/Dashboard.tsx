import {useEffect,useRef} from 'react'
import {useQuery} from '@tanstack/react-query'
import {init,use,graphic} from 'echarts/core'
import {LineChart} from 'echarts/charts'
import {GridComponent,TooltipComponent} from 'echarts/components'
import {CanvasRenderer} from 'echarts/renderers'
import {api,Icon,shift,useApp} from './shared'

use([LineChart,GridComponent,TooltipComponent,CanvasRenderer])
type Week={week:string; mindfulness:number; impact:number}

function Plot({weeks,metric,title,color}:{weeks:Week[];metric:'mindfulness'|'impact';title:string;color:string}) {
  const host=useRef<HTMLDivElement>(null)
  const values=weeks.map(w=>w[metric])
  useEffect(()=>{
    const chart=init(host.current!)
    chart.setOption({
      tooltip:{trigger:'axis',confine:true,renderMode:'richText'},
      grid:{left:36,right:30,top:16,bottom:35},
      xAxis:{type:'category',data:weeks.map(w=>w.week),boundaryGap:false,axisLabel:{hideOverlap:true},axisTick:{show:false}},
      yAxis:{type:'value',minInterval:1,splitLine:{lineStyle:{type:'dashed',color:'#e3e6ed'}}},
      series:[{type:'line',name:title,data:weeks.map(w=>w[metric]),symbolSize:7,
        itemStyle:{color},lineStyle:{width:2},
        areaStyle:{color:new graphic.LinearGradient(0,0,0,1,[{offset:0,color:color+'40'},{offset:1,color:color+'00'}])}}]
    })
    const observer=new ResizeObserver(()=>chart.resize())
    observer.observe(host.current!)
    return ()=>{observer.disconnect();chart.dispose()}
  },[weeks,title,metric,color])
  return <section className="graph">
    <h2>{title}</h2>
    <div className="total">共 <b>{values.reduce((a,b)=>a+b,0)}</b> 次 · 本周 {values.at(-1)} 次</div>
    <div className="plot-host" ref={host} role="img" aria-label={weeks.map(w=>w.week+' '+w[metric]+'次').join('，')}/>
  </section>
}

export default function Dashboard(){
  const {data:{today}}=useApp()
  const summary=useQuery({queryKey:['weekly',today], queryFn:()=>api<Week[]>('/dashboard/weekly')})
  const start=shift(-175-((new Date(today).getUTCDay()+6)%7),today)
  if(summary.isError)return <div className="empty"><button onClick={()=>void summary.refetch()}>加载失败，重试</button></div>
  if(!summary.data)return <div className="empty">加载中…</div>
  return <div className="scroll charts">
    <div className="date"><Icon name="date"/>最近 26 周 · {start} 至 {today}</div>
    <Plot weeks={summary.data} metric="mindfulness" title="每周正念数" color="#3370ff"/>
    <Plot weeks={summary.data} metric="impact" title="每周冲击数" color="#13a782"/>
  </div>
}
