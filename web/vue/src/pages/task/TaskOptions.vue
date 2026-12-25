<template>
  <section class="options">
    <div class="fields">
      <el-form-item label="标签">
        <el-input v-model="form.tag" placeholder="按标签分组" />
      </el-form-item>
      <el-form-item label="并发策略">
        <el-select v-model="form.multi">
          <el-option :value="2" label="仍在执行时跳过" />
          <el-option :value="1" label="允许同时执行" />
        </el-select>
      </el-form-item>
      <el-form-item label="超时时间（秒）">
        <el-input-number v-model="form.timeout" :min="0" :max="form.protocol === 1 ? 300 : 86400" :precision="0" controls-position="right" />
        <small class="muted">0 使用默认值 {{ form.protocol === 1 ? 300 : 86400 }} 秒</small>
      </el-form-item>
      <el-form-item label="失败重试次数">
        <el-input-number v-model="form.retry_times" :min="0" :max="10" :precision="0" controls-position="right" />
        <small class="muted">0 表示不重试</small>
      </el-form-item>
      <el-form-item v-if="form.retry_times" label="重试间隔（秒）">
        <el-input-number v-model="form.retry_interval" :min="0" :max="3600" :precision="0" controls-position="right" />
        <small class="muted">0 表示间隔从 1 分钟起，每次递增 1 分钟</small>
      </el-form-item>
    </div>
    <div class="fields">
      <el-form-item label="任务类型">
        <el-select v-model="form.level" :disabled="!!form.id">
          <el-option :value="1" label="主任务 · 定时触发" />
          <el-option :value="2" label="子任务 · 由主任务触发" />
        </el-select>
        <small class="muted">创建后不可更改类型</small>
      </el-form-item>
      <template v-if="form.level === 1">
        <el-form-item label="子任务 ID">
          <el-input v-model="form.dependency_task_id" placeholder="多个 ID 用逗号分隔" />
        </el-form-item>
        <el-form-item v-if="form.dependency_task_id" label="依赖关系" class="wide">
          <el-select v-model="form.dependency_status">
            <el-option :value="1" label="强依赖 · 主任务成功后执行" />
            <el-option :value="2" label="弱依赖 · 主任务结束后执行" />
          </el-select>
        </el-form-item>
      </template>
    </div>
    <div class="fields">
      <el-form-item label="任务通知">
        <el-select v-model="form.notify_status">
          <el-option :value="1" label="不通知" />
          <el-option :value="2" label="仅失败时通知" />
          <el-option :value="3" label="每次执行后通知" />
          <el-option :value="4" label="输出包含关键词时通知" />
        </el-select>
      </el-form-item>
      <template v-if="form.notify_status !== 1">
        <el-form-item label="通知方式">
          <el-select v-model="form.notify_type">
            <el-option :value="4" label="Webhook" />
            <el-option :value="2" label="邮件" />
            <el-option :value="3" label="Slack" />
          </el-select>
          <router-link :to="'/system/notification/' + channel" target="_blank" rel="noopener">
            配置通知服务 <ExternalLink :size="12"/>
          </router-link>
        </el-form-item>
        <el-form-item v-if="form.notify_status === 4" label="输出关键词" class="wide">
          <el-input v-model="form.notify_keyword" placeholder="输出包含此内容时发送通知" />
        </el-form-item>
        <el-form-item v-if="form.notify_type !== 4" class="wide"
                      :label="channel === 'email' ? '邮件接收人' : 'Slack 频道'">
          <el-select v-model="receivers[form.notify_type]" multiple filterable placeholder="请选择"
                     @visible-change="open => open && loadRecipients()">
            <el-option v-for="item in recipients[form.notify_type]" :key="item.id" :value="item.id"
                       :label="item.name || (item.username + ' · ' + item.email)" />
          </el-select>
        </el-form-item>
      </template>
      <el-form-item label="备注" class="wide">
        <el-input v-model="form.remark" type="textarea" :rows="2" placeholder="记录用途或维护说明" />
      </el-form-item>
    </div>
  </section>
</template>

<script setup>
import { ElFormItem, ElInput, ElInputNumber, ElOption, ElSelect } from 'element-plus'
import { computed, reactive, watch } from 'vue'
import { ExternalLink } from '@lucide/vue'
import notificationService from '../../api/notification'

const form = defineModel({required: true})
const receivers = defineModel('receivers', {required: true})
const recipients = reactive({2: [], 3: []})
const channel = computed(() => ({2: 'email', 3: 'slack', 4: 'webhook'})[form.value.notify_type])

// 只有展开高级选项并启用对应通知时才加载，打开下拉框可刷新新配置的接收人。
function loadRecipients () {
  if (channel.value === 'email') {
    notificationService.mail(data => { recipients[2] = data.mail_users || [] })
  } else if (channel.value === 'slack') {
    notificationService.slack(data => { recipients[3] = data.channels || [] })
  }
}
watch(() => form.value.notify_status !== 1 && channel.value, active => {
  if (active) loadRecipients()
}, {immediate: true})
</script>

<style scoped>
.fields { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 18px; padding-top: 18px; border-top: 1px solid var(--line); }
.fields + .fields { margin-top: 20px; }
.wide { grid-column: 1 / -1; }
small, a { font-size: 12px; margin-top: 6px; line-height: 1.5; }
a { display: inline-flex; align-items: center; gap: 5px; color: var(--accent); }
@media (max-width: 640px) { .fields { grid-template-columns: minmax(0, 1fr); } }
</style>
