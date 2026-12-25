<template>
  <header class="page-heading">
    <div>
      <h1 class="page-title">任务节点</h1>
      <p class="page-subtitle">Shell 任务通过 gocron-node 运行。HTTP 任务无需节点。</p>
    </div>
    <div v-if="isAdmin" class="actions">
      <el-button :loading="connecting" @click="connectLocal"><Monitor :size="16" />连接本机</el-button>
      <el-button type="primary" @click="router.push('/host/create')"><Plus :size="16" />添加节点</el-button>
    </div>
  </header>
  <section class="panel">
    <form class="toolbar" @submit.prevent="search">
      <el-input
        v-model.trim="filters.name" class="hostname" placeholder="主机名或 IP" aria-label="主机名或 IP"
        clearable @clear="search"
      >
        <template #prefix><Search :size="16" /></template>
      </el-input>
      <el-input
        v-model.trim="filters.id" class="node-id" placeholder="节点 ID" aria-label="节点 ID"
        inputmode="numeric" pattern="[1-9][0-9]*" clearable @clear="search"
      />
      <el-button native-type="submit">搜索</el-button>
      <el-button v-if="filters.id || filters.name" text @click="reset">重置</el-button>
      <button type="button" class="icon-btn refresh" title="刷新" aria-label="刷新" :disabled="loading" @click="refresh">
        <RefreshCw :size="16" />
      </button>
    </form>
    <el-table v-loading="loading" :data="rows" row-key="id">
      <el-table-column label="节点名称" min-width="140">
        <template #default="{ row }">
          <strong>{{ row.alias }}</strong> <small class="muted">#{{ row.id }}</small>
          <template v-if="compact">
            <div class="muted">{{ row.name }}:{{ row.port }}</div>
            <div v-if="row.remark" class="muted">{{ row.remark }}</div>
          </template>
        </template>
      </el-table-column>
      <template v-if="!compact">
        <el-table-column label="主机地址" min-width="150">
          <template #default="{ row }"><code>{{ row.name }}:{{ row.port }}</code></template>
        </el-table-column>
        <el-table-column label="备注" min-width="100" show-overflow-tooltip>
          <template #default="{ row }"><span class="muted">{{ row.remark || '—' }}</span></template>
        </el-table-column>
      </template>
      <el-table-column label="操作" align="right" :width="isAdmin ? (compact ? 152 : 254) : 100">
        <template #default="{ row }">
          <div class="actions">
            <el-button
              link type="primary" title="查看任务" aria-label="查看任务"
              @click="router.push({ path: '/task', query: { host_id: row.id } })"
            >
              <ListChecks v-if="compact" :size="17" />
              <template v-else>查看任务</template>
            </el-button>
            <template v-if="isAdmin">
              <el-button link title="测试连接" aria-label="测试连接" :loading="row.pinging" @click="ping(row)">
                <Cable v-if="compact" :size="17" />
                <template v-else>测试连接</template>
              </el-button>
              <button class="icon-btn" title="编辑" aria-label="编辑" @click="router.push('/host/edit/' + row.id)">
                <Pencil :size="16" />
              </button>
              <button class="icon-btn remove" title="删除" aria-label="删除" @click="remove(row)">
                <Trash2 :size="16" />
              </button>
            </template>
          </div>
        </template>
      </el-table-column>
      <template #empty>
        <div v-if="!loading" class="empty-host">
          <Server :size="30" />
          <strong>{{ filters.id || filters.name ? '没有匹配的节点' : '还没有任务节点' }}</strong>
          <span v-if="isAdmin && !filters.id && !filters.name">在调度服务器上启动 gocron-node 后，点击「连接本机」。</span>
        </div>
      </template>
    </el-table>
    <ListPager :page="page" :size="pageSize" :total="total" @change="load" />
  </section>
</template>

<script setup>
import { ElButton, ElInput, ElMessage, ElMessageBox, ElTable, ElTableColumn } from 'element-plus'
import { computed, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useStore } from 'vuex'
import { Cable, ListChecks, Monitor, Pencil, Plus, RefreshCw, Search, Server, Trash2 } from '@lucide/vue'
import hostService from '../../api/host'
import ListPager from '../../components/common/ListPager.vue'
import { useCompactTable, usePagedList } from '../../composables/usePagedList'

const router = useRouter()
const store = useStore()
const isAdmin = computed(() => store.getters.user.isAdmin)
const compact = useCompactTable()
const filters = reactive({ id: '', name: '' })
const { rows, loading, total, page, pageSize, load, refresh, search } = usePagedList(hostService.list, filters)
const connecting = ref(false)

function reset () {
  filters.id = filters.name = ''
  search()
}

async function connectLocal () {
  connecting.value = true
  try {
    await hostService.local(() => {
      ElMessage.success('本机节点已连接')
      reset()
    })
  } finally {
    connecting.value = false
  }
}

async function ping (row) {
  row.pinging = true
  try {
    await hostService.ping(row.id, () => ElMessage.success(row.alias + ' 连接成功'))
  } finally {
    row.pinging = false
  }
}

async function remove (row) {
  const confirmed = await ElMessageBox.confirm('确定删除节点「' + row.alias + '」？', '删除节点', {
    confirmButtonText: '删除', cancelButtonText: '取消', type: 'warning'
  }).then(() => true, () => false)
  if (confirmed) {
    await hostService.remove(row.id, () => {
      ElMessage.success('节点已删除')
      refresh()
    })
  }
}
</script>

<style scoped>
.hostname { max-width: 230px; }
.node-id { max-width: 116px; }
.refresh { margin-left: auto; }
.actions { display: flex; justify-content: flex-end; align-items: center; gap: 8px; }
.actions .el-button + .el-button { margin-left: 0; }
.remove:hover { color: var(--el-color-danger); }
.empty-host {
  display: grid;
  justify-items: center;
  line-height: 1.6;
  gap: 8px;
  padding: 48px 16px;
  color: var(--muted);
}
.empty-host strong { color: var(--ink); }
@media (max-width: 700px) {
  .hostname { max-width: none; }
  .node-id { max-width: 86px; }
  .el-table .actions { gap: 2px; }
}
</style>
