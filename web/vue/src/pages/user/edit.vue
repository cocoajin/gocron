<template>
  <header class="page-heading">
    <div>
      <h1 class="page-title">{{ id ? '编辑用户' : '添加用户' }}</h1>
      <p class="page-subtitle">使用用户名和密码登录。普通用户可以查看任务、节点和执行日志。</p>
    </div>
    <el-button @click="router.push('/user')"><ArrowLeft :size="16" />返回用户列表</el-button>
  </header>
  <el-form
    ref="editor" v-loading="loading" class="panel form-panel" label-position="top"
    :model="form" :rules="rules" :disabled="saving || !ready" @submit.prevent="submit"
  >
    <el-form-item label="用户名" prop="name">
      <el-input v-model.trim="form.name" maxlength="32" autocomplete="off" placeholder="输入登录用户名" />
    </el-form-item>
    <template v-if="!id">
      <el-form-item label="密码" prop="password">
        <el-input v-model="form.password" type="password" show-password autocomplete="new-password" />
      </el-form-item>
      <el-form-item label="确认密码" prop="confirm_password">
        <el-input v-model="form.confirm_password" type="password" show-password autocomplete="new-password" />
      </el-form-item>
    </template>
    <el-form-item label="角色" prop="is_admin">
      <el-radio-group v-model="form.is_admin">
        <el-radio :value="0">普通用户</el-radio>
        <el-radio :value="1">管理员</el-radio>
      </el-radio-group>
    </el-form-item>
    <el-form-item label="账号状态" prop="status">
      <el-switch v-model="form.status" :active-value="1" :inactive-value="0" />
      <span class="muted state-label">{{ form.status ? '启用' : '禁用' }}</span>
    </el-form-item>
    <details ref="optional" class="optional">
      <summary>备用登录邮箱（选填）</summary>
      <el-form-item label="邮箱" prop="email">
        <el-input v-model.trim="form.email" maxlength="50" autocomplete="off" placeholder="可用此邮箱代替用户名登录" />
      </el-form-item>
    </details>
    <el-button type="primary" native-type="submit" :loading="saving">保存</el-button>
    <el-button @click="router.push('/user')">取消</el-button>
  </el-form>
</template>

<script setup>
import { ElButton, ElForm, ElFormItem, ElInput, ElMessage, ElMessageBox, ElRadio, ElRadioGroup, ElSwitch } from 'element-plus'
import { onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useStore } from 'vuex'
import { ArrowLeft } from '@lucide/vue'
import userService from '../../api/user'

const { params: { id }, fullPath } = useRoute()
const router = useRouter()
const store = useStore()
const editor = ref()
const optional = ref()
const saving = ref(false)
const loading = ref(Boolean(id))
const ready = ref(!id)
const form = reactive({
  name: '', email: '', is_admin: 0, status: 1, password: '', confirm_password: ''
})
const rules = {
  name: [{ required: true, message: '请输入用户名', trigger: 'blur' }],
  email: [{ type: 'email', message: '请输入有效邮箱或留空', trigger: 'blur' }],
  password: [{ required: true, message: '请输入密码', trigger: 'blur' }],
  confirm_password: [
    { required: true, message: '请再次输入密码', trigger: 'blur' },
    { validator: (_, value) => form.password === value, message: '两次密码输入不一致', trigger: 'blur' }
  ]
}

onMounted(async () => {
  if (!id) return
  try {
    await userService.detail(id, user => {
      if (router.currentRoute.value.fullPath !== fullPath) return
      if (String(user?.id) !== id) {
        ElMessage.error('用户不存在')
        return
      }
      for (const key of ['name', 'email', 'is_admin', 'status']) form[key] = user[key]
      optional.value.open = Boolean(user.email)
      ready.value = true
    })
  } finally {
    loading.value = false
    if (!ready.value && router.currentRoute.value.fullPath === fullPath) router.replace('/user')
  }
})

async function submit () {
  if (saving.value || !ready.value) return
  saving.value = true
  try {
    if (!await editor.value.validate().catch(fields => {
      if (fields.email) optional.value.open = true
      return false
    })) return
    const current = store.getters.isCurrentUser(id)
    if (current && (!form.status || !form.is_admin)) {
      const message = !form.status ? '禁用当前账号后将立即退出登录。' : '改为普通用户后将失去管理权限。'
      const confirmed = await ElMessageBox.confirm(message, '修改当前账号', {
        confirmButtonText: '继续保存', cancelButtonText: '取消', type: 'warning'
      }).then(() => true, () => false)
      if (!confirmed) return
    }
    await userService.update({ ...form, id }, () => {
      ElMessage.success('用户已保存')
      if (current) {
        if (!form.status) {
          store.commit('logout')
          router.replace('/user/login')
          return
        }
        store.commit('setUser', { ...store.getters.user, username: form.name, isAdmin: form.is_admin })
        if (!form.is_admin) {
          router.replace('/task')
          return
        }
      }
      router.push('/user')
    })
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.state-label { margin-left: 10px; }
.optional { margin: 0 0 24px; font-size: 14px; color: var(--muted); }
.optional summary { cursor: pointer; }
.optional[open] summary { margin-bottom: 14px; }
</style>
