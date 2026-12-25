<template>
  <header class="page-heading">
    <div>
      <h1 class="page-title">登录日志</h1>
      <p class="page-subtitle">查看账号登录时间与来源 IP，最近的记录排在最前。</p>
    </div>
    <el-button :loading="loading" @click="refresh"><RefreshCw :size="16" />刷新</el-button>
  </header>
  <section class="panel">
    <el-table v-loading="loading" :data="rows" row-key="id">
      <el-table-column v-if="!compact" label="ID" width="100">
        <template #default="{ row }"><span class="muted">#{{ row.id }}</span></template>
      </el-table-column>
      <el-table-column label="用户名" min-width="120">
        <template #default="{ row }">
          <strong>{{ row.username }}</strong>
          <template v-if="compact">
            <small class="muted"> #{{ row.id }}</small>
            <div class="muted">{{ row.ip }}</div>
          </template>
        </template>
      </el-table-column>
      <el-table-column v-if="!compact" label="登录 IP" min-width="160">
        <template #default="{ row }"><code>{{ row.ip }}</code></template>
      </el-table-column>
      <el-table-column label="登录时间" :min-width="compact ? 136 : 182">
        <template #default="{ row }">{{ $formatTime(row.created) }}</template>
      </el-table-column>
      <template #empty><span v-if="!loading">暂无登录记录</span></template>
    </el-table>
    <ListPager :page="page" :size="pageSize" :total="total" @change="load" />
  </section>
</template>

<script setup>
import { ElButton, ElTable, ElTableColumn } from 'element-plus'
import { RefreshCw } from '@lucide/vue'
import systemService from '../../api/system'
import ListPager from '../../components/common/ListPager.vue'
import { useCompactTable, usePagedList } from '../../composables/usePagedList'

const compact = useCompactTable()
const { rows, loading, total, page, pageSize, load, refresh } = usePagedList(systemService.loginLogList)
</script>
