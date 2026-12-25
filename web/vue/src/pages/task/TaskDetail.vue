<template>
  <el-drawer :model-value="!!task" title="任务详情" size="min(448px, 100vw)" @close="$emit('close')">
    <template v-if="task">
      <h2>{{ task.name }}</h2>
      <p class="muted">#{{ task.id }} · {{ task.status ? '已启用' : '已暂停' }} · {{ task.level === 1 ? '主任务' : '子任务' }}</p>
      <h3>{{ task.protocol === 2 ? 'Shell 命令' : task.http_method === 1 ? 'HTTP GET' : 'HTTP POST' }}</h3>
      <pre>{{ task.command }}</pre>
      <dl>
        <template v-if="task.protocol === 2">
          <dt>执行节点</dt><dd><div v-for="host in task.hosts" :key="host.host_id">{{ host.alias }} · {{ host.name }}:{{ host.port }}</div></dd>
        </template>
        <dt>执行计划</dt><dd><code>{{ task.level === 1 ? task.spec : '由主任务触发' }}</code></dd>
        <dt>下次执行</dt><dd>{{ $formatTime(task.next_run_time) || '—' }}</dd>
        <dt>最近执行</dt><dd>{{ task.last_run ? $formatTime(task.last_run.time) : '尚未执行' }}</dd>
        <dt>创建时间</dt><dd>{{ $formatTime(task.created) }}</dd>
        <dt>并发策略</dt><dd>{{ task.multi ? '允许同时执行' : '仍在执行时跳过' }}</dd>
        <dt>超时时间</dt><dd>{{ task.timeout ? task.timeout + ' 秒' : '系统默认' }}</dd>
        <dt>失败重试</dt><dd>{{ task.retry_times }} 次</dd>
        <dt>重试间隔</dt><dd>{{ task.retry_interval ? task.retry_interval + ' 秒' : '系统默认' }}</dd>
        <template v-if="task.dependency_task_id">
          <dt>子任务 ID</dt><dd>{{ task.dependency_task_id }} · {{ task.dependency_status === 1 ? '成功后执行' : '结束后执行' }}</dd>
        </template>
        <dt>标签</dt><dd>{{ task.tag || '—' }}</dd>
        <dt>备注</dt><dd>{{ task.remark || '—' }}</dd>
      </dl>
      <el-button type="primary" @click="$router.push('/task/log?task_id=' + task.id)">查看日志</el-button>
      <el-button v-if="$store.getters.user.isAdmin" @click="$router.push('/task/edit/' + task.id)">编辑任务</el-button>
    </template>
  </el-drawer>
</template>

<script setup>
import { ElButton, ElDrawer } from 'element-plus'
defineProps({ task: Object })
defineEmits(['close'])
</script>

<style scoped>
h2 { font-size: 21px; margin: 0; overflow-wrap: anywhere; }
h3 { font-size: 14px; margin: 26px 0 10px; }
pre { background: var(--canvas); padding: 15px; border-radius: 10px; font: 13px/1.65 var(--mono); white-space: pre-wrap; overflow-wrap: anywhere; }
dl { display: grid; grid-template-columns: 84px 1fr; line-height: 1.7; gap: 10px; margin: 20px 0 28px; }
dt { color: var(--muted); }
dd { margin: 0; overflow-wrap: anywhere; white-space: pre-wrap; }
</style>
