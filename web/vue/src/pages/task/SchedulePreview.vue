<template>
  <aside class="panel preview">
    <h2><CalendarClock :size="18" />执行预览</h2>
    <template v-if="scheduled">
      <strong>{{ summary }}</strong>
      <button type="button" class="expression" title="编辑 Cron 表达式" @click="$emit('edit')">
        <code>{{ spec || '填写 Cron 表达式' }}</code>
        <Pencil :size="14" />
      </button>
      <section aria-live="polite">
        <div class="label">接下来 3 次执行</div>
        <p v-if="!spec" class="muted">请先填写执行计划。</p>
        <p v-else-if="pending" class="muted">正在计算…</p>
        <p v-else-if="error" class="error"><CircleAlert :size="16" />{{ error }}</p>
        <template v-else>
          <ol>
            <li v-for="time in preview.times" :key="time">
              <span>{{ time.slice(0, 10) }}</span>
              <time :datetime="time">{{ time.slice(11, 19) }}</time>
            </li>
          </ol>
          <small class="muted">服务器时区 · {{ preview.timezone }}</small>
          <p v-if="spec.startsWith('@every ')" class="muted">预览从现在起算，实际以任务启用或调度器重启时间为准。</p>
        </template>
      </section>
    </template>
    <template v-else>
      <strong>由主任务触发</strong>
      <p class="muted">保存后，将此任务的 ID 填入主任务的「子任务 ID」。</p>
    </template>
    <slot />
  </aside>
</template>

<script setup>
import { ref, watch } from 'vue'
import { CalendarClock, CircleAlert, Pencil } from '@lucide/vue'
import httpClient from '../../utils/httpClient'

const props = defineProps({ scheduled: Boolean, spec: String, summary: String })
defineEmits(['edit'])
const preview = ref(null)
const pending = ref(false)
const error = ref('')

watch(() => props.spec, (spec, _, onCleanup) => {
  if (!spec) return
  pending.value = true
  error.value = ''
  preview.value = null
  // 切换计划后，忽略前一次请求的迟到响应。预览不可用时仍可保存。
  let stale = false
  const timer = setTimeout(async () => {
    await httpClient.post('/task/preview', {spec}, data => {
      if (!stale) preview.value = data
    })
    if (stale) return
    error.value = preview.value?.error || (!preview.value?.times?.length ? '暂时无法预览，保存时会再次校验。' : '')
    pending.value = false
  }, 300)
  onCleanup(() => {
    stale = true
    clearTimeout(timer)
  })
}, {immediate: true})
</script>

<style scoped>
.preview { padding: 22px; align-self: start; min-width: 0; }
h2, .expression, .error { display: flex; align-items: center; gap: 9px; }
h2 { font-size: 16px; color: var(--ink); margin: 0 0 20px; }
h2 svg { color: var(--accent); }
strong { display: block; font-size: 20px; line-height: 1.45; color: var(--ink); }
.expression {
  border: 0; margin-top: 10px; width: 100%; border-radius: 8px; padding: 10px 12px; text-align: left;
  color: var(--accent); background: #edf8f3; justify-content: space-between; cursor: pointer;
}
.expression:hover { background: #e2f3ec; }
code { white-space: pre-wrap; overflow-wrap: anywhere; font-size: 14px; }
svg { flex-shrink: 0; }
section { margin-top: 24px; }
.label { color: var(--muted); font-size: 13px; }
ol { padding: 0; margin: 12px 0; list-style: none; }
li { position: relative; padding: 7px 0; display: flex; align-items: center; gap: 12px; font-size: 14px; font-variant-numeric: tabular-nums; }
li::before { content: ''; width: 7px; height: 7px; background: #c6d6d0; border-radius: 50%; }
li:first-child::before { background: var(--accent); box-shadow: 0 0 0 4px #e1f4eb; }
li + li::after { content: ''; position: absolute; left: 3px; bottom: calc(50% + 6px); border-left: 1px solid var(--line); height: calc(100% - 12px); }
time { margin-left: auto; color: var(--ink); font-weight: 600; }
small { font-size: 12px; }
p { font-size: 13px; line-height: 1.65; overflow-wrap: anywhere; }
.error { color: var(--el-color-danger); align-items: flex-start; }
.error svg { margin-top: 3px; }
</style>
