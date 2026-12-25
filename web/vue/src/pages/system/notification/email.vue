<template>
  <NotificationTab
    :form="form" :fetch="service.mail" :update="service.updateMail"
    recipients="mail_users" @loaded="init"
  >
    <div class="server">
      <el-form-item label="SMTP 服务器">
        <el-input v-model.trim="form.host" maxlength="100" placeholder="smtp.example.com" required />
      </el-form-item>
      <el-form-item label="端口">
        <el-input v-model.number="form.port" type="number" min="1" max="65535" required />
      </el-form-item>
    </div>
    <el-form-item label="发件邮箱">
      <el-input v-model.trim="form.user" type="email" autocomplete="off" maxlength="64" required />
    </el-form-item>
    <el-form-item label="密码或授权码">
      <el-input
        v-model="form.password" type="password" autocomplete="new-password" :required="!canReusePassword"
        :placeholder="canReusePassword ? '留空保留原密码' : '请输入密码或授权码'" show-password
      />
    </el-form-item>
    <p class="hint">修改服务器、端口或邮箱后需重新输入密码。邮件模板支持 HTML。</p>
  </NotificationTab>
</template>

<script setup>
import { ElFormItem, ElInput } from 'element-plus'
import { computed, reactive, ref } from 'vue'
import NotificationTab from './tab.vue'
import service from '../../../api/notification'

const form = reactive({ host: '', port: 465, user: '', password: '', template: '' })
const saved = ref(null)
const canReusePassword = computed(() => saved.value?.password_set &&
  ['host', 'port', 'user'].every(key => form[key] === saved.value[key]))

function init (data) {
  saved.value = data
  Object.assign(form, {host: data.host, port: data.port || 465, user: data.user, password: '', template: data.template})
}
</script>

<style scoped>
.server { display: grid; grid-template-columns: minmax(0, 1fr) 104px; gap: 14px; }
@media (max-width: 400px) { .server { grid-template-columns: 1fr; gap: 0; } }
</style>
