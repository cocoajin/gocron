<template>
  <header class="page-heading">
    <div>
      <h1 class="page-title">通知设置</h1>
      <p class="page-subtitle">按需配置通知渠道，在任务的高级选项中选择何时发送。</p>
    </div>
  </header>

  <section v-loading="loading" class="panel form-panel notification">
    <nav aria-label="通知渠道">
      <router-link v-for="tab in tabs" :key="tab.key" :to="'/system/notification/' + tab.key">
        <component :is="tab.icon" :size="16" />{{ tab.label }}
      </router-link>
    </nav>
    <template v-if="ready">
      <el-form label-position="top" :disabled="saving" @submit.prevent="save">
        <slot />
        <el-form-item label="通知模板">
          <el-input v-model="form.template" type="textarea" :rows="7" spellcheck="false" required />
        </el-form-item>
        <details>
          <summary>可用的模板变量</summary>
          <ul>
            <li v-for="(label, key) in variables" :key="key"><code v-text="'{{.' + key + '}}'" />{{ label }}</li>
          </ul>
        </details>
        <el-button native-type="submit" type="primary" :loading="saving">保存设置</el-button>
      </el-form>
      <Recipients v-if="recipients" :email="recipients === 'mail_users'" :items="items" @change="loadItems" />
    </template>
    <div v-else-if="!loading" class="retry">
      <span class="muted">无法加载通知设置</span>
      <el-button @click="load">重试</el-button>
    </div>
  </section>
</template>

<script setup>
import { ElButton, ElForm, ElFormItem, ElInput, ElMessage } from 'element-plus'
import { onMounted, ref } from 'vue'
import { Hash, Mail, Webhook } from '@lucide/vue'
import Recipients from './Recipients.vue'

const props = defineProps({
  form: {type: Object, required: true},
  fetch: {type: Function, required: true},
  update: {type: Function, required: true},
  recipients: String
})
const emit = defineEmits(['loaded'])
const tabs = [
  { key: 'webhook', label: 'Webhook', icon: Webhook },
  { key: 'slack', label: 'Slack', icon: Hash },
  { key: 'email', label: '邮件', icon: Mail }
]
const variables = { TaskId: '任务 ID', TaskName: '任务名称', Status: '执行状态', Result: '执行输出', Remark: '备注' }
const loading = ref(false)
const ready = ref(false)
const saving = ref(false)
const items = ref([])

async function load () {
  loading.value = true
  try {
    await props.fetch(data => {
      items.value = data[props.recipients] || []
      emit('loaded', data)
      ready.value = true
    })
  } finally {
    loading.value = false
  }
}

let latest = 0
function loadItems () {
  // 收件人列表独立更新，避免覆盖用户正在编辑的服务器和模板。
  const request = ++latest
  props.fetch(data => {
    if (request === latest) items.value = data[props.recipients] || []
  })
}

async function save () {
  if (saving.value) return
  if (!props.form.template.trim()) {
    ElMessage.error('请输入通知模板')
    return
  }
  saving.value = true
  try {
    await props.update(props.form, () => {
      ElMessage.success('通知设置已保存')
      load()
    })
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

<style scoped>
.notification { max-width: 740px; }
nav { display: flex; gap: 26px; border-bottom: 1px solid var(--line); margin-bottom: 24px; }
nav a { display: inline-flex; align-items: center; gap: 7px; padding: 0 2px 14px; color: var(--muted); text-decoration: none; font-size: 14px; }
nav .router-link-active { border-bottom: 2px solid var(--accent); margin-bottom: -1px; color: var(--accent); font-weight: 600; }
details { font-size: 13px; color: var(--muted); margin: -4px 0 22px; }
summary { cursor: pointer; }
ul { list-style: none; padding: 12px; margin: 10px 0 0; display: grid; gap: 8px; background: var(--canvas); border-radius: 8px; }
code { color: var(--ink); display: inline-block; min-width: 128px; }
:deep(.el-textarea__inner) { font-family: ui-monospace, monospace; line-height: 1.65; }
:deep(.hint) { font-size: 13px; color: var(--muted); line-height: 1.6; margin: -6px 0 16px; }
.retry { display: flex; align-items: center; gap: 12px; }
@media (max-width: 500px) {
  nav { gap: 0; justify-content: space-between; }
  nav a { font-size: 13px; gap: 4px; }
}
</style>
