export const frequencies = {
  interval: '间隔',
  daily: '每天',
  weekdays: '工作日',
  weekly: '每周',
  custom: '自定义'
}
export const weekdays = ['周日', '周一', '周二', '周三', '周四', '周五', '周六']

export function toSpec (plan) {
  if (plan.mode === 'custom') return plan.custom.trim()
  if (plan.mode === 'interval') {
    const n = plan.interval
    if (!n) return ''
    const hours = plan.unit === 'h'
    // 不能整除时，Cron 步长会在整点或零点产生过短的间隔。
    if ((hours ? 24 : 60) % n !== 0) return '@every ' + n + plan.unit
    const step = n === 1 ? '*' : '*/' + n
    return hours ? '0 0 ' + step + ' * * *' : '0 ' + step + ' * * * *'
  }
  if (!plan.time) return ''
  const [hour, minute] = plan.time.split(':').map(Number)
  const day = {daily: '*', weekdays: '1-5', weekly: plan.day}[plan.mode]
  return ['0', minute, hour, '*', '*', day].join(' ')
}

export function describePlan (plan) {
  if (plan.mode === 'custom') return '自定义 Cron'
  if (plan.mode === 'interval') {
    if (!plan.interval) return '请设置执行间隔'
    return '每 ' + plan.interval + (plan.unit === 'h' ? ' 小时' : ' 分钟') + '执行一次'
  }
  if (!plan.time) return '请设置执行时间'
  const day = {daily: '每天', weekdays: '周一至周五', weekly: '每' + weekdays[plan.day]}
  return day[plan.mode] + ' ' + plan.time
}

export function readPlan (spec = '') {
  const plan = {mode: 'daily', interval: 5, unit: 'm', time: '09:00', day: 1, custom: spec}
  if (!spec) return plan
  const time = /^0 ([0-5]?\d) ([01]?\d|2[0-3]) \* \* (\*|1-5|[0-6])$/.exec(spec)
  const interval = /^0 (0 )?\*(?:\/(\d+))? \* \* \*(?: \*)?$/.exec(spec)
  const fixed = /^@every (\d+)(m|h)$/.exec(spec)
  if (time) {
    const [, minute, hour, day] = time
    plan.mode = day === '*' ? 'daily' : day === '1-5' ? 'weekdays' : 'weekly'
    plan.time = hour.padStart(2, '0') + ':' + minute.padStart(2, '0')
    if (plan.mode === 'weekly') plan.day = Number(day)
  } else if (interval || fixed) {
    plan.mode = 'interval'
    plan.interval = fixed ? Number(fixed[1]) : Number(interval[2] || 1)
    plan.unit = fixed ? fixed[2] : interval[1] ? 'h' : 'm'
  }
  // 仅回填能逐字还原的预设，保留其他已有表达式和原来的执行语义。
  if (toSpec(plan) === spec && plan.interval <= 999) return plan
  return {...readPlan(), mode: 'custom', custom: spec}
}
