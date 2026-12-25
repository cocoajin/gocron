<template>
  <div class="task-editor">
    <header class="page-heading">
      <h1 class="page-title">{{ editing ? '编辑任务' : '新建任务' }}</h1>
      <router-link to="/task" class="back"><ArrowLeft :size="16" />任务列表</router-link>
    </header>

    <el-skeleton v-if="loading" class="panel section" :rows="6" animated />
    <div v-else-if="!ready" class="panel section">
      任务加载失败。<el-button link type="primary" @click="loadTask">重新加载</el-button>
    </div>
    <el-form v-else class="editor-form" :model="form" label-position="top" @submit.prevent="save">
      <main class="parts">
        <section class="panel section">
          <div class="section-top">
            <h2><SquareTerminal :size="18" />任务内容</h2>
            <div class="choices" role="group" aria-label="执行方式">
              <button type="button" :aria-pressed="!shell" @click="form.protocol = 1"><Globe :size="15" />HTTP</button>
              <button type="button" :aria-pressed="shell" @click="form.protocol = 2"><Terminal :size="15" />Shell</button>
            </div>
          </div>
          <el-form-item label="任务名称">
            <el-input ref="nameInput" v-model="form.name" placeholder="例如，每日数据同步" />
          </el-form-item>
          <el-form-item v-if="!shell" label="请求地址">
            <div class="url">
              <el-select v-model="form.http_method" aria-label="请求方法">
                <el-option :value="1" label="GET" /><el-option :value="2" label="POST" />
              </el-select>
              <el-input ref="commandInput" v-model="commands[1]" aria-label="请求地址" placeholder="https://example.com/api/sync" />
            </div>
            <div v-if="form.http_method === 2" class="hint muted">地址中 ? 后的参数会作为表单内容提交。</div>
          </el-form-item>
          <template v-else>
            <el-form-item label="Shell 命令">
              <el-input ref="commandInput" v-model="commands[2]" class="mono" type="textarea" :rows="3" placeholder="例如，/usr/local/bin/backup.sh" />
            </el-form-item>
            <el-form-item label="执行节点">
              <div class="host-row">
                <el-select ref="hostInput" v-model="selectedHosts" multiple filterable :loading="loadingHosts"
                           aria-label="执行节点" placeholder="选择一个或多个节点" @visible-change="open => open && loadHosts()">
                  <el-option v-for="host in hosts" :key="host.id" :value="host.id"
                             :label="(host.alias ? host.alias + ' · ' : '') + host.name + ':' + host.port" />
                </el-select>
                <el-button :loading="connecting" :disabled="loadingHosts" @click="connectLocal">
                  <Monitor :size="15" />连接本机
                </el-button>
              </div>
              <div class="node-links">
                <span v-if="connectionFailed || !hosts.length" class="muted">
                  在调度服务器上启动 <code>gocron-node -s 127.0.0.1:5921</code> 后连接本机。
                </span>
                <router-link to="/host/create" target="_blank" rel="noopener">添加其他节点 <ExternalLink :size="12" /></router-link>
              </div>
            </el-form-item>
          </template>
        </section>

        <section v-if="scheduled" class="panel section">
          <h2><Clock3 :size="18" />执行计划</h2>
          <div class="choices modes" role="group" aria-label="执行频率">
            <button v-for="(label, mode) in frequencies" :key="mode" type="button"
                    :aria-pressed="mode === plan.mode" @click="chooseMode(mode)">{{ label }}</button>
          </div>
          <div v-if="plan.mode === 'custom'">
            <el-input ref="cronInput" v-model="plan.custom" class="mono" aria-label="Cron 表达式" placeholder="0 0 9 * * 1-5" />
            <div class="hint muted">建议使用六段「秒 分 时 日 月 星期」，也支持 @every 30s。五段写法省略星期，首位仍为秒。</div>
          </div>
          <div v-else-if="plan.mode === 'interval'" class="time-row">
            <span>每隔</span>
            <el-input-number v-model="plan.interval" aria-label="执行间隔" :min="1" :max="999" :precision="0" />
            <el-select v-model="plan.unit" aria-label="间隔单位">
              <el-option value="m" label="分钟" /><el-option value="h" label="小时" />
            </el-select>
          </div>
          <div v-else class="time-row">
            <label for="run-time">执行时间</label>
            <el-select v-if="plan.mode === 'weekly'" v-model="plan.day" aria-label="星期">
              <el-option v-for="d in [1,2,3,4,5,6,0]" :key="d" :value="d" :label="weekdays[d]" />
            </el-select>
            <el-time-picker id="run-time" v-model="plan.time" format="HH:mm" value-format="HH:mm" :clearable="false" placeholder="选择时间" />
          </div>
        </section>

        <section class="panel options-panel">
          <button class="toggle" type="button" :aria-expanded="advanced" @click="advanced = !advanced">
            <SlidersHorizontal :size="18" />高级设置
            <span v-if="!advanced" class="muted">重试、依赖、通知等</span>
            <ChevronDown :size="18" class="arrow" />
          </button>
          <TaskOptions v-if="advanced" v-model="form" v-model:receivers="receivers" class="option-body" />
        </section>
      </main>
      <SchedulePreview class="sidebar" :scheduled="scheduled" :spec="spec" :summary="describePlan(plan)" @edit="editCron">
        <div class="actions">
          <el-button type="primary" size="large" native-type="submit" :loading="saving" :disabled="connecting">
            <Check :size="17" />{{ editing ? '保存修改' : '创建任务' }}
          </el-button>
          <el-button size="large" @click="router.push('/task')">取消</el-button>
        </div>
        <div v-if="paused" class="hint muted">保存后仍保持暂停。</div>
      </SchedulePreview>
    </el-form>
  </div>
</template>
<script setup>
import { ElButton, ElForm, ElFormItem, ElInput, ElInputNumber, ElMessage, ElOption, ElSelect, ElSkeleton, ElTimePicker } from 'element-plus'
import { computed, nextTick, onMounted, reactive, ref, watch } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { ArrowLeft, Check, ChevronDown, Clock3, ExternalLink, Globe, Monitor, SlidersHorizontal, SquareTerminal, Terminal } from '@lucide/vue'
import taskService from '../../api/task'
import hostService from '../../api/host'
import TaskOptions from './TaskOptions.vue'
import SchedulePreview from './SchedulePreview.vue'
import { describePlan, frequencies, readPlan, toSpec, weekdays } from './schedule'

const router = useRouter()
const route = useRoute()
const editing = Boolean(route.params.id)
const ready = ref(!editing)
const loading = ref(editing)
const loadingHosts = ref(false)
const saving = ref(false)
const advanced = ref(false)
const paused = ref(false)
const connecting = ref(false)
const connectionFailed = ref(false)
const nameInput = ref()
const cronInput = ref()
const commandInput = ref()
const hostInput = ref()
const hosts = ref([])
const selectedHosts = ref([])
const receivers = ref({2: [], 3: []})
const commands = reactive({1: '', 2: ''})
const form = ref({
  id: 0, name: '', tag: '', level: 1, dependency_status: 1, dependency_task_id: '',
  protocol: route.query.protocol === '2' ? 2 : 1, http_method: 1,
  timeout: 0, multi: 2, retry_times: 0, retry_interval: 0, remark: '',
  notify_status: 1, notify_type: 4, notify_keyword: ''
})
const plan = reactive(readPlan())
const shell = computed(() => form.value.protocol === 2)
const scheduled = computed(() => form.value.level === 1)
const spec = computed(() => scheduled.value ? toSpec(plan) : '')

function chooseMode (mode) {
  if (mode === 'custom' && plan.mode !== mode) plan.custom = spec.value
  plan.mode = mode
}
function editCron () {
  chooseMode('custom')
  nextTick(() => cronInput.value?.focus())
}

async function loadHosts () {
  if (loadingHosts.value || connecting.value) return
  loadingHosts.value = true
  try {
    await hostService.all({}, data => { hosts.value = data || [] })
  } finally {
    loadingHosts.value = false
  }
}

async function connectLocal () {
  if (connecting.value || saving.value) return
  connecting.value = true
  connectionFailed.value = false
  let connected = false
  try {
    await hostService.local(host => {
      connected = true
      if (!hosts.value.some(h => h.id === host.id)) hosts.value.push(host)
      if (!selectedHosts.value.includes(host.id)) selectedHosts.value.push(host.id)
      ElMessage.success('本机节点已连接')
    })
    connectionFailed.value = !connected
  } finally {
    connecting.value = false
  }
}

async function loadTask () {
  loading.value = true
  try {
    await taskService.detail(route.params.id, (task, nodes) => {
      if (!task?.id) return
      hosts.value = nodes || []
      for (const field of Object.keys(form.value)) form.value[field] = task[field]
      form.value.multi = task.multi ? 1 : 2
      form.value.notify_status = task.notify_status + 1
      form.value.notify_type = task.notify_type ? task.notify_type + 1 : 4
      if (task.notify_type === 1 || task.notify_type === 2) {
        receivers.value[task.notify_type + 1] = task.notify_receiver_id.split(',').map(Number).filter(Boolean)
      }
      commands[task.protocol] = task.command
      selectedHosts.value = (task.hosts || []).map(h => h.host_id)
      Object.assign(plan, readPlan(task.spec))
      paused.value = !task.status
      advanced.value = task.level === 2
      ready.value = true
    })
  } finally {
    loading.value = false
  }
}

watch(shell, active => { if (active && !loading.value) loadHosts() })
onMounted(() => {
  if (editing) loadTask()
  else if (shell.value) loadHosts()
})

function warn (message, field) {
  ElMessage.warning(message)
  field?.value?.focus()
}

async function save () {
  if (saving.value || !ready.value || connecting.value) return
  const data = form.value
  const name = data.name.trim()
  const command = commands[data.protocol].trim()
  if (!name || [...name].length > 32) return warn('请输入任务名称，最多 32 个字符', nameInput)
  if (!command || [...command].length > 256) return warn('请填写请求地址或命令，最多 256 个字符', commandInput)
  if (shell.value && !selectedHosts.value.length) return warn('请选择执行节点', hostInput)
  if (!shell.value && data.timeout > 300) {
    advanced.value = true
    return warn('HTTP 任务的超时时间不能超过 300 秒')
  }
  if (scheduled.value && !spec.value) return warn('请设置执行计划', cronInput)
  const receiver = receivers.value[data.notify_type]?.join(',') || ''
  if (data.notify_status > 1 && data.notify_type !== 4 && !receiver) {
    advanced.value = true
    return warn('请先选择通知接收人或频道')
  }
  if (data.notify_status === 4 && !data.notify_keyword.trim()) {
    advanced.value = true
    return warn('请填写输出关键词')
  }

  saving.value = true
  try {
    await taskService.update({
      ...data, name, command, spec: spec.value, host_id: shell.value ? selectedHosts.value.join(',') : '',
      notify_receiver_id: receiver, dependency_task_id: scheduled.value ? data.dependency_task_id : ''
    }, () => {
      ElMessage.success(editing ? '修改已保存' : '任务已创建')
      router.push('/task')
    })
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.task-editor { max-width: 1150px; }
.editor-form { display: grid; grid-template-columns: minmax(0,1fr) 318px; gap: 22px; }
.parts { min-width: 0; display: grid; gap: 18px; }
.section { padding: 24px; min-width: 0; }
.section-top, .back, h2, .choices, .choices button, .toggle, .time-row, .host-row, .url, .node-links, .actions {
  display: flex; align-items: center; gap: 10px;
}
.back, .node-links a { font-size: 13px; color: var(--accent); }
.section-top, .node-links { justify-content: space-between; flex-wrap: wrap; }
h2 { font-size: 16px; margin: 0; }
h2 svg, .toggle > svg:first-child { color: var(--accent); }
.choices { padding: 4px; gap: 3px; border-radius: 10px; background: #f2f5f6; }
.choices button {
  border: 0; background: transparent; color: #576770; font-size: 13px; padding: 8px 14px; gap: 6px;
  border-radius: 7px; justify-content: center; white-space: nowrap;
}
.choices button:hover { color: var(--accent); }
.choices button[aria-pressed="true"] { color: var(--accent); background: white; box-shadow: 0 1px 4px #172c2a1c; font-weight: 600; }
.modes { margin: 18px 0; }
.modes button { flex: 1; }
.section :deep(.el-form-item) { margin: 18px 0 0; }
.option-body :deep(.el-form-item) { margin: 0; }
.option-body :deep(.el-input-number) { width: 100%; }
.url, .host-row, .node-links { width: 100%; }
.host-row .el-select, .url .el-input { flex: 1; min-width: 0; }
.url .el-select { width: 100px; }
.mono :deep(input), .mono :deep(textarea) { font-family: var(--mono); }
.hint, .node-links { font-size: 12px; color: var(--muted); margin-top: 8px; line-height: 1.6; }
.time-row { flex-wrap: wrap; }
.time-row .el-select { width: 96px; }
.time-row .el-input-number { width: 132px; }
.time-row :deep(.el-date-editor) { width: 140px; }
.toggle { border: 0; background: none; padding: 20px 24px; width: 100%; font-weight: 600; }
.toggle .muted { font-size: 12px; font-weight: 400; }
.arrow { margin-left: auto; }
.toggle[aria-expanded=true] .arrow { transform: rotate(180deg); }
.option-body { padding: 0 24px 24px; }
.sidebar { position: sticky; top: 24px; }
.actions { margin-top: 26px; }
.actions .el-button:first-child { flex: 1; }
.actions .el-button + .el-button { margin-left: 0; }
@media (max-width: 1090px) {
  .editor-form { grid-template-columns: 100%; }
  .sidebar { position: static; }
}
@media (max-width: 640px) {
  .section, .toggle { padding: 16px; }
  .option-body { padding: 0 16px 16px; }
  .choices button { padding: 8px; }
  .modes button { padding: 8px 2px; font-size: 12px; }
  .time-row { gap: 7px; }
  .time-row .el-input-number { width: 120px; }
  .url .el-select { width: 90px; }
}
</style>
