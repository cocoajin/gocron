<template>
  <header class="page-heading">
    <div>
      <h1 class="page-title">{{ id ? '编辑节点' : '添加节点' }}</h1>
      <p class="page-subtitle">填写运行 gocron-node 的主机地址和监听端口。</p>
    </div>
    <el-button @click="router.push('/host')"><ArrowLeft :size="16" />返回节点列表</el-button>
  </header>
  <el-form
    ref="editor" v-loading="loading" class="panel form-panel" label-position="top"
    :model="form" :rules="rules" :disabled="saving || !ready" @submit.prevent="submit"
  >
    <el-form-item label="节点名称" prop="alias">
      <el-input v-model.trim="form.alias" maxlength="32" placeholder="例如，生产服务器" />
    </el-form-item>
    <div class="address">
      <el-form-item label="主机名或 IP" prop="name">
        <el-input v-model.trim="form.name" maxlength="64" placeholder="例如，127.0.0.1" />
      </el-form-item>
      <el-form-item label="端口" prop="port">
        <el-input v-model.number="form.port" inputmode="numeric" placeholder="5921" />
      </el-form-item>
    </div>
    <el-form-item label="备注（选填）" prop="remark">
      <el-input v-model="form.remark" type="textarea" :rows="3" placeholder="用途或环境说明" />
    </el-form-item>
    <el-button type="primary" native-type="submit" :loading="saving">保存</el-button>
    <el-button @click="router.push('/host')">取消</el-button>
  </el-form>
</template>

<script setup>
import { ElButton, ElForm, ElFormItem, ElInput, ElMessage } from 'element-plus'
import { onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ArrowLeft } from '@lucide/vue'
import hostService from '../../api/host'

const { params: { id }, fullPath } = useRoute()
const router = useRouter()
const editor = ref()
const saving = ref(false)
const loading = ref(Boolean(id))
const ready = ref(!id)
const form = reactive({ alias: '', name: '', port: 5921, remark: '' })
const rules = {
  alias: [{ required: true, message: '请输入节点名称', trigger: 'blur' }],
  name: [{ required: true, message: '请输入主机名或 IP', trigger: 'blur' }],
  port: [{ required: true, type: 'integer', min: 1, max: 65535, message: '端口范围为 1–65535', trigger: 'blur' }]
}

onMounted(async () => {
  if (!id) return
  try {
    await hostService.detail(id, host => {
      if (String(host?.id) !== id) return
      for (const key of Object.keys(form)) form[key] = host[key]
      ready.value = true
    })
  } finally {
    loading.value = false
    if (!ready.value && router.currentRoute.value.fullPath === fullPath) router.replace('/host')
  }
})

async function submit () {
  if (!ready.value || saving.value) return
  saving.value = true
  try {
    if (!await editor.value.validate().catch(() => false)) return
    await hostService.update({ ...form, id }, () => {
      ElMessage.success('节点已保存')
      router.push('/host')
    })
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.address { display: grid; grid-template-columns: 1fr 132px; gap: 16px; }
@media (max-width: 540px) {
  .address { grid-template-columns: 1fr; gap: 0; }
}
</style>
