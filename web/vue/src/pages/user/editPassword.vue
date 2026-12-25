<template>
  <header class="page-heading">
    <div>
      <h1 class="page-title">修改密码</h1>
      <p class="page-subtitle" v-if="own">保存后，请使用新密码重新登录。</p>
      <p class="page-subtitle" v-else-if="username">为用户「{{ username }}」设置新密码，原有登录将失效。</p>
    </div>
  </header>
  <el-form
    ref="editor" v-loading="loading" class="panel form-panel" label-position="top"
    :model="form" :rules="rules" :disabled="saving || !username" @submit.prevent="submit"
  >
    <el-form-item v-if="own" label="原密码" prop="old_password">
      <el-input v-model="form.old_password" type="password" show-password autocomplete="current-password" />
    </el-form-item>
    <el-form-item label="新密码" prop="new_password">
      <el-input v-model="form.new_password" type="password" show-password autocomplete="new-password" />
    </el-form-item>
    <el-form-item label="确认新密码" prop="confirm_new_password">
      <el-input v-model="form.confirm_new_password" type="password" show-password autocomplete="new-password" />
    </el-form-item>
    <el-button type="primary" native-type="submit" :loading="saving">保存</el-button>
    <el-button @click="cancel">取消</el-button>
  </el-form>
</template>

<script setup>
import { ElButton, ElForm, ElFormItem, ElInput, ElMessage } from 'element-plus'
import { onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useStore } from 'vuex'
import userService from '../../api/user'

const props = defineProps({ own: Boolean })
const { params: { id }, fullPath } = useRoute()
const router = useRouter()
const store = useStore()
const editor = ref()
const username = ref(props.own ? store.getters.user.username : '')
const loading = ref(!props.own)
const saving = ref(false)
const form = reactive({ old_password: '', new_password: '', confirm_new_password: '' })
const rules = {
  old_password: [{ required: true, message: '请输入原密码', trigger: 'blur' }],
  new_password: [{ required: true, message: '请输入新密码', trigger: 'blur' }],
  confirm_new_password: [
    { required: true, message: '请再次输入新密码', trigger: 'blur' },
    { validator: (_, value) => form.new_password === value, message: '两次密码输入不一致', trigger: 'blur' }
  ]
}

onMounted(async () => {
  if (props.own) return
  try {
    await userService.detail(id, user => {
      if (String(user?.id) === id) username.value = user.name
      else ElMessage.error('用户不存在')
    })
  } finally {
    loading.value = false
    if (!username.value && router.currentRoute.value.fullPath === fullPath) router.replace('/user')
  }
})

function cancel () {
  if (props.own && router.options.history.state.back) router.back()
  else router.push(props.own ? '/task' : '/user')
}

async function submit () {
  if (saving.value || !username.value) return
  saving.value = true
  try {
    if (!await editor.value.validate().catch(() => false)) return
    const update = props.own ? userService.editMyPassword : userService.editPassword
    await update({ ...form, id }, () => {
      if (props.own || store.getters.isCurrentUser(id)) {
        ElMessage.success('密码已修改，请重新登录')
        store.commit('logout')
        router.replace('/user/login')
      } else {
        ElMessage.success('密码已修改')
        router.push('/user')
      }
    })
  } finally {
    saving.value = false
  }
}
</script>
