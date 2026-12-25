import { test } from 'node:test'
import assert from 'node:assert/strict'
import { describePlan, readPlan, toSpec } from '../src/pages/task/schedule.js'

test('每天、工作日及周日计划使用含秒的六段表达式', () => {
  const daily = readPlan()
  assert.equal(toSpec(daily), '0 0 9 * * *')
  assert.equal(toSpec({...daily, mode: 'weekdays', time: '00:05'}), '0 5 0 * * 1-5')
  const sunday = readPlan('0 5 0 * * 0')
  assert.equal(describePlan(sunday), '每周日 00:05')
  assert.equal(toSpec(sunday), '0 5 0 * * 0')
})

test('间隔不能整除时避免整点或零点的短间隔', () => {
  for (const [interval, unit, spec] of [
    [1, 'm', '0 * * * * *'], [5, 'm', '0 */5 * * * *'], [7, 'm', '@every 7m'],
    [1, 'h', '0 0 * * * *'], [6, 'h', '0 0 */6 * * *'], [25, 'h', '@every 25h']
  ]) {
    assert.equal(toSpec({ mode: 'interval', unit, interval }), spec)
    assert.equal(readPlan(spec).mode, 'interval')
    assert.equal(toSpec(readPlan(spec)), spec)
  }
})

test('自定义规则在编辑保存时不改变原有触发语义', () => {
  for (const spec of ['@every 5m', '0 */7 * * * *', '30 0 12 * * 1,3', '@daily', '*/15 * * * *']) {
    const plan = readPlan(spec)
    assert.equal(plan.mode, 'custom')
    assert.equal(toSpec(plan), spec)
  }
  assert.equal(toSpec({mode: 'interval', unit: 'm', interval: null}), '')
})
