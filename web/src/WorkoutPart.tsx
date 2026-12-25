import './WorkoutPart.css'

const labels:Record<string,string> = {
  练背:'背部', 练胸:'胸部', 练肩:'肩部', 练手臂:'手臂', 练核心:'核心', 练下肢:'下肢', 有氧训练:'有氧'
}

export default function WorkoutPart({name,short=false}:{name?:string;short?:boolean}){
  return <span className={short?'wc-part workout-part':'tag workout-part'} data-part={name}>
    {short&&name?labels[name]||name:name}
  </span>
}
