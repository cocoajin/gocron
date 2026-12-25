<template>
  <header class="page-heading">
    <div>
      <h1 class="page-title">执行日志</h1>
      <p class="page-subtitle">查看每次执行的状态、耗时和输出。</p>
    </div>
    <el-button :loading="loading" @click="refresh"><RefreshCw :size="16" />刷新</el-button>
  </header>

  <section class="panel">
    <form class="toolbar" @submit.prevent="search">
      <el-input
        v-model.trim="filters.task_id" class="task-id" placeholder="任务 ID" aria-label="任务 ID"
        inputmode="numeric" pattern="[1-9][0-9]*" clearable @clear="search"
      >
        <template #prefix><Search :size="16" /></template>
      </el-input>
      <el-select v-model="filters.protocol" clearable placeholder="全部方式" aria-label="执行方式" @change="search">
        <el-option label="HTTP" value="1" />
        <el-option label="Shell" value="2" />
      </el-select>
      <el-select v-model="filters.status" clearable placeholder="全部状态" aria-label="执行状态" @change="search">
        <el-option v-for="(label, i) in statuses" :key="i" :label="label" :value="String(i + 1)" />
      </el-select>
      <el-button native-type="submit">搜索</el-button>
      <el-button v-if="filtered" text @click="reset">重置</el-button>
      <el-button v-if="isAdmin" class="clear" text type="danger" :loading="clearing" :disabled="!total" @click="clearLog">
        <Trash2 :size="15" />清空全部日志
      </el-button>
    </form>

    <el-table v-loading="loading" :data="rows" row-key="id">
      <el-table-column label="任务" :min-width="compact ? 120 : 168">
        <template #default="{ row }">
          <strong>{{ row.name }}</strong> <small class="muted">#{{ row.task_id }}</small>
          <div class="meta muted">{{ row.protocol === 1 ? 'HTTP' : 'Shell' }} · 日志 #{{ row.id }}</div>
          <div v-if="compact" class="meta muted">{{ $formatTime(row.start_time) }}</div>
        </template>
      </el-table-column>
      <el-table-column v-if="!compact" label="任务节点" min-width="128" show-overflow-tooltip>
        <template #default="{ row }"><span class="muted">{{ hosts(row) || '—' }}</span></template>
      </el-table-column>
      <el-table-column v-if="!compact" label="开始时间" width="174">
        <template #default="{ row }">{{ $formatTime(row.start_time) }}</template>
      </el-table-column>
      <el-table-column v-if="!compact" label="耗时" width="92">
        <template #default="{ row }">{{ duration(row) }}</template>
      </el-table-column>
      <el-table-column label="状态" :width="compact ? 78 : 96">
        <template #default="{ row }">
          <span :class="['status', 'state-' + row.status]">{{ statuses[row.status] || '未知' }}</span>
          <div v-if="compact" class="meta muted">{{ duration(row) }}</div>
        </template>
      </el-table-column>
      <el-table-column label="操作" align="right" :width="compact ? 70 : 142">
        <template #default="{ row }">
          <el-button link type="primary" @click="selected = row">
            {{ compact ? '详情' : row.status === 1 ? '查看详情' : '查看结果' }}
          </el-button>
          <button
            v-if="canStop(row) && !compact" class="icon-btn stop" title="停止任务" aria-label="停止任务"
            :disabled="stopping" @click="stop(row)"
          >
            <Square :size="14" />
          </button>
        </template>
      </el-table-column>
      <template #empty>
        <div v-if="!loading" class="empty">
          <ScrollText :size="30" />
          <strong>{{ filtered ? '没有匹配的日志' : '还没有执行记录' }}</strong>
          <el-button v-if="filtered" link type="primary" @click="reset">重置筛选</el-button>
          <router-link v-else to="/task">查看定时任务</router-link>
        </div>
      </template>
    </el-table>
    <ListPager :page="page" :size="pageSize" :total="total" @change="load" />
  </section>

  <el-dialog :model-value="!!selected" title="执行详情" width="min(680px, 94vw)" @close="selected = null">
    <template v-if="selected">
      <header class="summary">
        <strong>{{ selected.name }} <small class="muted">#{{ selected.task_id }}</small></strong>
        <span :class="['status', 'state-' + selected.status]">{{ statuses[selected.status] || '未知' }}</span>
      </header>
      <dl>
        <dt>日志 ID</dt><dd>{{ selected.id }}</dd>
        <dt>开始时间</dt><dd>{{ $formatTime(selected.start_time) }}</dd>
        <dt>结束时间</dt><dd>{{ selected.status === 1 ? '—' : $formatTime(selected.end_time) || '—' }}</dd>
        <dt>耗时</dt><dd>{{ duration(selected) }}</dd>
        <dt>重试次数</dt><dd>{{ selected.retry_times }}</dd>
        <dt>调度规则</dt><dd><code>{{ selected.spec || '—' }}</code></dd>
        <template v-if="selected.protocol === 2">
          <dt>任务节点</dt><dd>{{ hosts(selected) || '—' }}</dd>
        </template>
      </dl>
      <h3>{{ selected.protocol === 1 ? 'HTTP 请求' : 'Shell 命令' }}</h3>
      <pre>{{ selected.command }}</pre>
      <h3>执行结果</h3>
      <pre class="output">{{ selected.result || (selected.status === 1 ? '执行中…' : '无输出') }}</pre>
    </template>
    <template #footer>
      <el-button v-if="selected && canStop(selected)" type="danger" plain :loading="stopping" @click="stop(selected)">
        停止任务
      </el-button>
      <el-button @click="selected = null">关闭</el-button>
    </template>
  </el-dialog>
</template>

<script setup>
import { ElButton, ElDialog, ElInput, ElMessage, ElMessageBox, ElOption, ElSelect, ElTable, ElTableColumn } from 'element-plus'
import { computed, reactive, ref } from 'vue'
import { useRoute } from 'vue-router'
import { useStore } from 'vuex'
import { RefreshCw, ScrollText, Search, Square, Trash2 } from '@lucide/vue'
import taskLogService from '../../api/taskLog'
import ListPager from '../../components/common/ListPager.vue'
import { useCompactTable, usePagedList } from '../../composables/usePagedList'

const store = useStore()
const isAdmin = computed(() => store.getters.user.isAdmin)
const compact = useCompactTable()
const query = useRoute().query
// 接口查询参数从 1 开始，返回的日志状态从 0 开始。
const statuses = ['失败', '执行中', '成功', '取消']
const filters = reactive({
  task_id: typeof query.task_id === 'string' && /^[1-9]\d*$/.test(query.task_id) ? query.task_id : '',
  status: ['1', '2', '3', '4'].includes(query.status) ? query.status : '',
  protocol: ['1', '2'].includes(query.protocol) ? query.protocol : ''
})
const filtered = computed(() => !!(filters.task_id || filters.protocol || filters.status))
const { rows, loading, total, page, pageSize, load, refresh, search } = usePagedList(taskLogService.list, filters)
const selected = ref(null)
const clearing = ref(false)
const stopping = ref(false)

function reset () {
  filters.task_id = filters.protocol = filters.status = ''
  search()
}

function hosts (row) {
  return (row.hostname || '').replace(/<br\s*\/?\s*>/gi, '\n').trim()
}

function duration (row) {
  if (row.status === 3 && !row.total_time) return '—'
  return row.total_time > 0 ? row.total_time + ' 秒' : '< 1 秒'
}

function canStop (row) {
  return isAdmin.value && row.status === 1 && row.protocol === 2
}

async function stop (row) {
  const confirmed = await ElMessageBox.confirm('确定停止「' + row.name + '」的本次执行？', '停止任务', {
    confirmButtonText: '停止', cancelButtonText: '取消', type: 'warning'
  }).then(() => true, () => false)
  if (!confirmed) return
  stopping.value = true
  try {
    await taskLogService.stop(row.id, row.task_id, () => {
      ElMessage.success('已请求停止，请等待任务退出')
      selected.value = null
      refresh()
    })
  } finally {
    stopping.value = false
  }
}

async function clearLog () {
  const confirmed = await ElMessageBox.confirm('将删除所有任务的执行日志，包括当前筛选范围以外的记录。此操作无法撤销。', '清空全部日志', {
    confirmButtonText: '全部清空', cancelButtonText: '取消', type: 'warning', confirmButtonClass: 'el-button--danger'
  }).then(() => true, () => false)
  if (!confirmed) return
  clearing.value = true
  try {
    await taskLogService.clear(() => {
      ElMessage.success('已清空全部执行日志')
      search()
    })
  } finally {
    clearing.value = false
  }
}
</script>

<style scoped>
.task-id { max-width: 158px; }
.toolbar .el-select { width: 132px; }
.toolbar .el-button + .el-button { margin-left: 0; }
.toolbar .el-button.clear { margin-left: auto; }
.meta { font-size: 12px; line-height: 1.6; }
.status { display: inline-flex; align-items: center; gap: 6px; color: var(--muted); font-size: 13px; white-space: nowrap; }
.status::before { content: ''; background: currentColor; height: 6px; width: 6px; border-radius: 50%; }
.state-0, .stop { color: #bb4242; }
.state-1 { color: #2864b8; }
.state-2, .empty a { color: var(--accent); }
.stop { vertical-align: middle; margin-left: 3px; }
.stop:enabled:hover { color: var(--el-color-danger); background: #fff1f0; }
.empty { display: grid; justify-items: center; line-height: 1.6; gap: 10px; padding: 48px 12px; color: var(--muted); }
.empty strong, .summary strong { color: var(--ink); }
.summary { display: flex; align-items: center; justify-content: space-between; gap: 12px; overflow-wrap: anywhere; }
dl { display: grid; grid-template-columns: 98px 1fr; gap: 8px; margin: 16px 0; font-size: 13px; }
dt { color: var(--muted); }
dd { margin: 0; white-space: pre-line; overflow-wrap: anywhere; }
h3 { font-size: 14px; margin: 16px 0 8px; }
pre { white-space: pre-wrap; overflow-wrap: anywhere; overflow: auto; max-height: 30vh; background: var(--canvas); border-radius: 8px; padding: 14px; margin: 0; line-height: 1.7; font-size: 13px; }
.output { color: #eaf9f1; background: #172d2a; }
@media (max-width: 700px) {
  .task-id { max-width: none; }
  .toolbar .el-select { width: calc(50% - 6px); }
  .toolbar .el-button { padding-inline: 7px; }
  .status { gap: 4px; }
}
</style>
