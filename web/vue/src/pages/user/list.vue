<template>
  <header class="page-heading">
    <div>
      <h1 class="page-title">用户管理</h1>
      <p class="page-subtitle">管理登录账号、角色和访问权限。</p>
    </div>
    <div class="actions">
      <button class="icon-btn" title="刷新" aria-label="刷新" :disabled="loading" @click="refresh">
        <RefreshCw :size="16" />
      </button>
      <el-button v-if="isAdmin" type="primary" @click="router.push('/user/create')">
        <Plus :size="16" />添加用户
      </el-button>
    </div>
  </header>
  <section class="panel">
    <el-table v-loading="loading" :data="rows" row-key="id">
      <el-table-column label="用户名" min-width="120">
        <template #default="{ row }">
          <strong>{{ row.name }}</strong> <small class="muted">#{{ row.id }}</small>
          <small v-if="isCurrentUser(row.id)" class="current">当前账号</small>
          <div v-if="row.email" class="muted">{{ row.email }}</div>
          <div v-if="compact" class="muted">{{ row.is_admin ? '管理员' : '普通用户' }}</div>
        </template>
      </el-table-column>
      <template v-if="!compact">
        <el-table-column label="角色" min-width="116">
          <template #default="{ row }">
            <span class="role">
              <ShieldCheck v-if="row.is_admin" :size="16" color="var(--accent)" />
              <UserRound v-else :size="16" color="var(--muted)" />
              {{ row.is_admin ? '管理员' : '普通用户' }}
            </span>
          </template>
        </el-table-column>
        <el-table-column label="创建时间" min-width="182">
          <template #default="{ row }">{{ $formatTime(row.created) || '—' }}</template>
        </el-table-column>
      </template>
      <el-table-column label="状态" :width="compact ? 68 : 125">
        <template #default="{ row }">
          <el-switch
            :model-value="row.status" :active-value="1" :inactive-value="0"
            :aria-label="row.name + ' 登录权限'" :disabled="!isAdmin" :loading="row.updating"
            @change="changeStatus(row, $event)"
          />
          <span v-if="!compact" class="status muted">{{ row.status ? '启用' : '禁用' }}</span>
        </template>
      </el-table-column>
      <el-table-column v-if="isAdmin" label="操作" align="right" :width="compact ? 124 : 149">
        <template #default="{ row }">
          <div class="actions">
            <button class="icon-btn" title="编辑" aria-label="编辑" @click="router.push('/user/edit/' + row.id)">
              <Pencil :size="16" />
            </button>
            <button
              class="icon-btn" title="修改密码" aria-label="修改密码"
              @click="router.push('/user/edit-password/' + row.id)"
            >
              <KeyRound :size="16" />
            </button>
            <button class="icon-btn remove" title="删除" aria-label="删除" @click="remove(row)">
              <Trash2 :size="16" />
            </button>
          </div>
        </template>
      </el-table-column>
      <template #empty><span v-if="!loading">还没有用户</span></template>
    </el-table>
    <ListPager :page="page" :size="pageSize" :total="total" @change="load" />
  </section>
</template>

<script setup>
import { ElButton, ElMessage, ElMessageBox, ElSwitch, ElTable, ElTableColumn } from 'element-plus'
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { useStore } from 'vuex'
import { KeyRound, Pencil, Plus, RefreshCw, ShieldCheck, Trash2, UserRound } from '@lucide/vue'
import ListPager from '../../components/common/ListPager.vue'
import { useCompactTable, usePagedList } from '../../composables/usePagedList'
import userService from '../../api/user'

const router = useRouter()
const store = useStore()
const isAdmin = computed(() => store.getters.user.isAdmin)
const isCurrentUser = store.getters.isCurrentUser
const compact = useCompactTable()
const { rows, loading, page, pageSize, total, load, refresh } = usePagedList(userService.list)

function logout () {
  store.commit('logout')
  router.replace('/user/login')
}

function confirmAction (action, row) {
  const warning = isCurrentUser(row.id) ? '你将立即退出登录。' : ''
  return ElMessageBox.confirm('确定' + action + '账号「' + row.name + '」？' + warning, action + '用户', {
    confirmButtonText: action, cancelButtonText: '取消', type: 'warning'
  }).then(() => true, () => false)
}

async function changeStatus (row, status) {
  if (status === 0 && isCurrentUser(row.id) && !await confirmAction('禁用', row)) return
  row.updating = true
  try {
    await userService.setStatus(row.id, status, () => {
      row.status = status
      ElMessage.success(status ? '账号已启用' : '账号已禁用')
      if (!status && isCurrentUser(row.id)) logout()
    })
  } finally {
    row.updating = false
  }
}

async function remove (row) {
  if (!await confirmAction('删除', row)) return
  await userService.remove(row.id, () => {
    ElMessage.success('账号已删除')
    if (isCurrentUser(row.id)) logout()
    else refresh()
  })
}
</script>

<style scoped>
.actions, .role { display: flex; align-items: center; gap: 8px; }
.actions { justify-content: flex-end; }
.status { margin-left: 8px; }
.current { display: inline-block; font-size: 12px; padding: 0 6px; border-radius: 5px; margin-left: 6px; background: var(--el-color-primary-light-9); color: var(--accent); }
.remove:hover { color: var(--el-color-danger); }
@media (max-width: 700px) {
  .actions { gap: 0; }
  .current { margin-left: 0; }
}
</style>
