<template>
  <header class="page-heading">
    <h1 class="page-title">定时任务</h1>
    <div class="commands">
      <el-button :loading="loading" aria-label="刷新" title="刷新" @click="refresh">
        <RefreshCw v-if="!loading" :size="16" /><span class="refresh-label">刷新</span>
      </el-button>
      <el-button v-if="isAdmin" type="primary" @click="router.push('/task/create')"><Plus :size="17"/>新建任务</el-button>
    </div>
  </header>
  <section class="panel metrics" aria-label="任务概览">
    <div v-for="metric in metrics" :key="metric.key" class="metric">
      <span class="tile" :class="metric.key"><component :is="metric.icon" :size="21" /></span>
      <div>
        <div class="muted">{{ metric.label }}</div>
        <strong>{{ overview?.[metric.key]?.toLocaleString() ?? '—' }}</strong>
      </div>
    </div>
  </section>

  <section class="panel board" v-loading="loading && !loaded">
    <div v-if="!rows.length && !filtered && !overview?.total && loaded" class="empty">
      <div class="illustration" aria-hidden="true">
        <div class="paper"><span v-for="n in 3" :key="n"><Check :size="13" /></span></div>
        <Clock3 class="clock" :size="55" />
      </div>
      <h2>{{ isAdmin ? '创建你的第一个任务' : '还没有定时任务' }}</h2>
      <template v-if="isAdmin">
        <p class="muted">HTTP 任务可直接发起请求。运行 Shell 命令时，再连接执行节点。</p>
        <div class="new-options">
          <el-button type="primary" @click="create(1)"><Globe :size="16" />HTTP 任务</el-button>
          <el-button @click="create(2)"><Terminal :size="16" />Shell 任务</el-button>
        </div>
      </template>
    </div>
    <template v-else>
      <form class="toolbar" @submit.prevent="search">
        <el-input class="keyword" v-model.trim="filters.name" placeholder="搜索任务名称" aria-label="搜索任务名称" clearable @clear="search">
          <template #prefix><Search :size="16" /></template>
        </el-input>
        <el-select v-model="filters.status" aria-label="任务状态" placeholder="全部状态" clearable @change="search">
          <el-option label="已启用" :value="2" />
          <el-option label="已暂停" :value="1" />
        </el-select>
        <el-button native-type="submit">搜索</el-button>
        <el-button :class="{active: more || extra}" :aria-expanded="more" @click="more = !more">
          <SlidersHorizontal :size="15" />筛选{{ extra ? ' · ' + extra : '' }}
        </el-button>
        <el-button v-if="filtered" text @click="reset">重置</el-button>
        <div v-if="more" class="filters">
          <el-input v-model.trim="filters.id" placeholder="任务 ID" inputmode="numeric" pattern="[1-9][0-9]*" aria-label="任务 ID" clearable @clear="search" />
          <el-input v-model.trim="filters.tag" placeholder="标签" aria-label="标签" clearable @clear="search" />
          <el-select v-model="filters.protocol" placeholder="执行方式" aria-label="执行方式" clearable @change="search">
            <el-option label="HTTP" :value="1" /><el-option label="Shell" :value="2" />
          </el-select>
          <el-select v-model="filters.host_id" placeholder="任务节点" aria-label="任务节点" clearable filterable @change="search">
            <el-option v-for="host in hosts" :key="host.id" :value="host.id" :label="host.alias + ' · ' + host.name + ':' + host.port" />
          </el-select>
        </div>
      </form>
      <div v-if="rows.length" class="tasks">
        <div class="row headings">
          <span>任务名称</span><span>执行计划</span><span>最近执行</span><span>下次执行</span><span>启用</span><span>操作</span>
        </div>
        <article class="row" v-for="row in rows" :key="row.id">
          <button type="button" class="task" @click="detail = row">
            <span class="protocol" :class="{shell: row.protocol === 2}">
              <Globe v-if="row.protocol === 1" :size="18"/><Terminal v-else :size="18"/>
            </span>
            <span class="task-label">
              <strong :title="row.name">{{ row.name }}</strong>
              <small>#{{ row.id }} · {{ row.protocol === 2 ? 'Shell' : row.http_method === 1 ? 'HTTP GET' : 'HTTP POST' }}{{ row.tag && ' · ' + row.tag }}</small>
            </span>
          </button>
          <div class="plan">
            <span>{{ row.level === 2 ? '由主任务触发' : describePlan(readPlan(row.spec)) }}</span>
            <code v-if="row.level === 1" :title="row.spec">{{ row.spec }}</code>
          </div>
          <div class="latest">
            <template v-if="row.last_run">
              <span class="badge" :class="'state-' + row.last_run.status">{{ states[row.last_run.status] }}</span>
              <small :title="$formatTime(row.last_run.time)">{{ shortTime(row.last_run.time) }}</small>
            </template>
            <span v-else class="muted">尚未执行</span>
          </div>
          <div class="next">
            <template v-if="row.status && row.level === 1 && $formatTime(row.next_run_time)">
              <time :datetime="row.next_run_time">{{ $formatTime(row.next_run_time).slice(11) }}</time>
              <small>{{ $formatTime(row.next_run_time).slice(0, 10) }}</small>
            </template>
            <span v-else class="muted">{{ row.status ? '—' : '已暂停' }}</span>
          </div>
          <el-switch :model-value="row.status" :active-value="1" :inactive-value="0"
                     :aria-label="'启用 ' + row.name" :loading="row.updating" :disabled="!isAdmin"
                     @change="setStatus(row, $event)" />
          <div class="actions">
            <button v-if="isAdmin" class="icon-btn run" title="手动执行" aria-label="手动执行" @click="run(row)"><Play :size="16" /></button>
            <router-link v-if="isAdmin" class="icon-btn" title="编辑" aria-label="编辑" :to="'/task/edit/' + row.id"><Pencil :size="16" /></router-link>
            <router-link class="icon-btn" title="查看日志" aria-label="查看日志" :to="'/task/log?task_id=' + row.id"><ScrollText :size="17" /></router-link>
            <el-dropdown v-if="isAdmin" trigger="click" @command="action => action === 'delete' ? remove(row) : detail = row">
              <button class="icon-btn" aria-label="更多操作" title="更多操作"><Ellipsis :size="18" /></button>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item command="detail"><Info :size="15" />任务详情</el-dropdown-item>
                  <el-dropdown-item command="delete" divided class="remove"><Trash2 :size="15" />删除任务</el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
          </div>
        </article>
      </div>
      <div v-else-if="!loading" class="no-results">
        <Search :size="26" />
        <p>{{ loaded ? '没有匹配的任务' : '任务列表加载失败' }}</p>
        <el-button link type="primary" @click="reset">{{ filtered ? '重置筛选' : '重新加载' }}</el-button>
      </div>
      <ListPager :page="page" :size="pageSize" :total="total" @change="load" />
    </template>
  </section>
  <p v-if="overview" class="time-hint">
    <Clock3 :size="14" />{{ serverTime }} 更新 · 列表时间按浏览器时区显示
  </p>
  <TaskDetail :task="detail" @close="detail = null" />
</template>

<script setup>
import { ElButton, ElDropdown, ElDropdownItem, ElDropdownMenu, ElInput, ElMessage, ElMessageBox, ElOption, ElSelect, ElSwitch } from 'element-plus'
import { computed, onUnmounted, reactive, ref, watch } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useStore } from 'vuex'
import {
  Activity, Check, CircleAlert, CirclePlay, Clock3, Ellipsis, Globe, Info, ListChecks, Pencil,
  Play, Plus, RefreshCw, ScrollText, Search, SlidersHorizontal, Terminal, Trash2
} from '@lucide/vue'
import taskService from '../../api/task'
import hostService from '../../api/host'
import { usePagedList } from '../../composables/usePagedList'
import ListPager from '../../components/common/ListPager.vue'
import { describePlan, readPlan } from './schedule'
import TaskDetail from './TaskDetail.vue'

const router = useRouter()
const route = useRoute()
const store = useStore()
const isAdmin = computed(() => store.getters.user.isAdmin)
const detail = ref(null)
const overview = ref(null)
const states = ['失败', '执行中', '成功', '已取消']
const metrics = [
  {key: 'total', label: '全部任务', icon: ListChecks},
  {key: 'enabled', label: '已启用', icon: CirclePlay},
  {key: 'today', label: '今日执行', icon: Activity},
  {key: 'failures', label: '今日失败', icon: CircleAlert}
]
const serverTime = computed(() => {
  const now = overview.value.now
  const offset = now.endsWith('Z') ? '+00:00' : now.slice(-6)
  return now.slice(11, 19) + ' UTC' + offset
})
const hosts = ref([])
const defaults = {id: '', tag: '', protocol: '', host_id: '', name: '', status: ''}
const filters = reactive({...defaults, host_id: Number(route.query.host_id) || ''})
const extra = computed(() => [filters.id, filters.tag, filters.protocol, filters.host_id].filter(Boolean).length)
const filtered = computed(() => Boolean(extra.value || filters.name || filters.status))
const more = ref(!!filters.host_id)
const loaded = ref(false)

watch(more, open => {
  if (open) hostService.all({}, data => { hosts.value = data || [] })
}, {immediate: true})

let generation = 0
let lastFilters = null
async function fetchList (query, done) {
  const snapshot = JSON.stringify(filters)
  const id = ++generation
  await Promise.all([
    taskService.list(query, result => {
      if (id !== generation) return
      loaded.value = true
      lastFilters = snapshot
      done(result)
    }),
    taskService.overview(result => { if (id === generation) overview.value = result })
  ])
}

const { rows, loading, total, page, pageSize, load, refresh, search } = usePagedList(fetchList, filters)
const create = protocol => router.push({path: '/task/create', query: {protocol}})
const format = new Intl.DateTimeFormat('zh-CN', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', second: '2-digit', hourCycle: 'h23' })
const shortTime = value => format.format(new Date(value))

function reset () {
  Object.assign(filters, defaults)
  more.value = false
  search()
}

async function setStatus (row, status) {
  row.updating = true
  try {
    await taskService.setStatus(row.id, status, () => {
      row.status = status
      refresh()
    })
  } finally {
    row.updating = false
  }
}

let timer
async function run (row) {
  const confirmed = await ElMessageBox.confirm('立即执行「' + row.name + '」？', '手动执行', {
    confirmButtonText: '立即执行', cancelButtonText: '取消'
  }).then(() => true, () => false)
  if (!confirmed) return
  await taskService.run(row.id, () => {
    ElMessage.success('任务已开始执行，可在执行日志查看结果')
    clearTimeout(timer)
    timer = setTimeout(refresh, 800)
  })
}
// 不打断正在编辑的筛选条件，也不在后台标签页中轮询。
const poll = setInterval(() => {
  if (!document.hidden && !loading.value && !detail.value && lastFilters === JSON.stringify(filters)) refresh()
}, 30000)
onUnmounted(() => {
  clearTimeout(timer)
  clearInterval(poll)
})

async function remove (row) {
  const confirmed = await ElMessageBox.confirm('确定删除任务「' + row.name + '」？', '删除任务', {
    confirmButtonText: '删除', cancelButtonText: '取消', type: 'warning'
  }).then(() => true, () => false)
  if (confirmed) {
    await taskService.remove(row.id, () => {
      ElMessage.success('任务已删除')
      refresh()
    })
  }
}
</script>
<style scoped>
.commands, .metric, .actions, .task, .time-hint, .new-options { display: flex; align-items: center; }
.metrics { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); padding: 24px 0; margin-bottom: 22px; }
.metric { gap: 15px; padding: 0 clamp(16px, 2.3vw, 40px); font-size: 13px; }
.metric + .metric { border-left: 1px solid var(--line); }
.metric strong { display: block; font-size: 27px; font-weight: 620; margin-top: 7px; line-height: 1.1; font-variant-numeric: tabular-nums; }
.tile, .protocol { display: grid; place-items: center; flex-shrink: 0; width: 45px; height: 45px; border-radius: 13px; }
.tile.total { background: #ebf2fb; color: #416fab; }
.tile.enabled, .protocol { background: #e5f6ed; color: #11815a; }
.tile.today { background: #f1eefc; color: #7760b5; }
.tile.failures { background: #fff1eb; color: #c85937; }
.board { min-height: 204px; }
.toolbar .keyword { width: min(28%, 280px); }
.toolbar .el-select { width: 132px; }
.toolbar .active { color: var(--accent); border-color: #b5dfcf; background: #f2faf7; }
.filters { display: grid; grid-template-columns: 118px 160px 145px minmax(150px, 258px); gap: 12px; width: 100%; }
.filters .el-select { width: 100%; }
.row { display: grid; align-items: center; grid-template-columns: minmax(152px, 1.55fr) minmax(125px, 1.15fr) minmax(113px, 1fr) minmax(98px, 1fr) 54px 136px; gap: 12px; padding: 17px 20px; border-bottom: 1px solid #edf1f0; font-size: 13px; }
.row > * { min-width: 0; }
.headings { background: #f7faf9; color: #5a706e; padding-block: 12px; }
.headings span:last-child { text-align: right; padding-right: 10px; }
article:hover { background: #f9fcfa; }
.task { border: none; background: transparent; padding: 0; text-align: left; gap: 11px; }
.task:hover strong { color: var(--accent); }
.task-label { min-width: 0; }
.protocol { width: 36px; height: 36px; border-radius: 10px; }
.protocol.shell { color: #516096; background: #eef0fa; }
.task strong, .row small, .row code { display: block; overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
.task strong { font-size: 14px; font-weight: 600; }
.row small, .row code { color: var(--muted); margin-top: 6px; font-size: 12px; }
.plan, .next, .latest { font-variant-numeric: tabular-nums; }
.next time { font-size: 14px; font-weight: 500; }
.badge { display: inline-flex; align-items: center; gap: 6px; color: var(--muted); }
.badge::before { content: ''; width: 6px; height: 6px; border-radius: 50%; background: currentColor; }
.state-0, .remove { color: var(--el-color-danger); }
.state-1 { color: #3e68ae; }
.state-2, .run { color: var(--accent); }
.actions { justify-content: flex-end; gap: 2px; }
.time-hint { color: var(--muted); justify-content: end; font-size: 12px; gap: 7px; margin-top: 16px; line-height: 1.6; }
.no-results, .empty { display: grid; align-content: center; justify-items: center; text-align: center; padding: 60px 22px; }
.no-results { color: var(--muted); }
.empty { min-height: clamp(355px, 49vh, 520px); }
.empty h2 { font-size: 19px; margin: 20px 0 0; }
.empty p { margin: 10px 0 22px; line-height: 1.65; font-size: 13px; }
.illustration {
  display: grid; place-items: center; width: 168px; height: 116px; position: relative;
  background: radial-gradient(circle at center, #e5f5ed 55px, transparent 56px), radial-gradient(#bfd7d2 1px, transparent 1.4px) center / 12px 12px;
}
.paper { width: 81px; background: white; box-shadow: 0 7px 15px #206d5720; border: 1px solid #bbd9cd; border-radius: 12px; padding: 13px; transform: rotate(-9deg) translate(-6px,-3px); }
.paper span { display: flex; gap: 8px; align-items: center; color: var(--accent); padding-block: 3px; }
.paper span::after { content: ''; height: 5px; flex: 1; border-radius: 6px; background: #b1d7c7; }
.clock { position: absolute; bottom: 6px; right: 23px; background: #ffcf8b; color: #175449; border-radius: 50%; stroke-width: 1.4; box-shadow: 0 5px 8px #206d571c; }
@media (max-width: 1100px) {
  .row { grid-template-columns: minmax(145px, 1.3fr) minmax(110px, 1fr) 109px 94px 44px 136px; padding-inline: 14px; gap: 8px; }
}
@media (max-width: 820px) {
  .metrics { grid-template-columns: 1fr 1fr; row-gap: 20px; padding: 18px 0; margin-bottom: 16px; }
  .metric { gap: 11px; font-size: 12px; }
  .metric:nth-child(3) { border-left: none; }
  .metric strong { font-size: 22px; margin-top: 4px; }
  .tile { width: 38px; height: 38px; border-radius: 10px; }
  .headings { display: none; }
  .row { grid-template-columns: minmax(0,1fr) minmax(0,1fr) auto; gap: 14px 8px; }
  .task { grid-column: 1/3; }
  .row .el-switch { grid-area: 1 / 3; justify-self: end; }
  .row .actions { grid-column: 1/-1; justify-content: start; gap: 10px; }
  .actions .icon-btn { background: var(--canvas); }
  .plan::before, .latest::before, .next::before { display: block; margin-bottom: 6px; font-size: 12px; color: var(--muted); }
  .plan::before { content: '执行计划'; }
  .latest::before { content: '最近执行'; }
  .next::before { content: '下次执行'; }
  .next time { font-size: 13px; }
  .plan, .latest, .next { align-self: start; }
  .filters { grid-template-columns: repeat(2, minmax(0,1fr)); gap: 8px; }
  .toolbar { border-bottom: 1px solid var(--line); }
  .time-hint { justify-content: start; }
}
@media (max-width: 540px) {
  .refresh-label { display: none; }
  .commands .el-button { padding: 10px; }
  .toolbar .keyword { width: 100%; }
  .toolbar > .el-select { width: 108px; }
  .toolbar .el-button { padding: 8px; }
  .new-options .el-button { padding: 9px; }
  .empty { padding-inline: 14px; }
  .time-hint { font-size: 11px; }
}
</style>
