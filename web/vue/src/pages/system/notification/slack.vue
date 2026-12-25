<template>
  <NotificationTab
    :form="form" :fetch="service.slack" :update="service.updateSlack"
    recipients="channels" @loaded="init"
  >
    <el-form-item label="Slack Webhook URL">
      <el-input v-model.trim="form.url" type="url" pattern="https?://.+" title="请输入 HTTP 或 HTTPS 地址" required />
    </el-form-item>
  </NotificationTab>
</template>

<script setup>
import { ElFormItem, ElInput } from 'element-plus'
import { reactive } from 'vue'
import NotificationTab from './tab.vue'
import service from '../../../api/notification'

const form = reactive({ url: '', template: '' })
function init ({ url, template }) {
  Object.assign(form, { url, template })
}
</script>
