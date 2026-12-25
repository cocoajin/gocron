<template>
  <section class="recipients">
    <header>
      <h2>{{ label }}</h2>
      <el-button @click="open"><Plus :size="15" />添加{{ label }}</el-button>
    </header>
    <p v-if="!items.length" class="muted">尚未添加{{ label }}</p>
    <ul v-else>
      <li v-for="item in items" :key="item.id">
        <span>{{ email ? item.username : item.name }} <span v-if="email" class="muted">{{ item.email }}</span></span>
        <button class="icon-btn" title="移除" aria-label="移除" :disabled="busy" @click="remove(item)">
          <Trash2 :size="16" />
        </button>
      </li>
    </ul>
  </section>

  <el-dialog v-model="visible" :title="'添加' + label" width="min(420px, 94vw)" destroy-on-close>
    <el-form label-position="top" :disabled="busy" @submit.prevent="add">
      <el-form-item :label="email ? '姓名' : '频道名称'">
        <el-input v-model.trim="name" required />
      </el-form-item>
      <el-form-item v-if="email" label="邮箱地址">
        <el-input v-model.trim="address" type="email" required />
      </el-form-item>
      <footer>
        <el-button @click="visible = false">取消</el-button>
        <el-button type="primary" native-type="submit" :loading="busy">添加</el-button>
      </footer>
    </el-form>
  </el-dialog>
</template>

<script setup>
import { ElButton, ElDialog, ElForm, ElFormItem, ElInput, ElMessage, ElMessageBox } from 'element-plus'
import { computed, ref } from 'vue'
import { Plus, Trash2 } from '@lucide/vue'
import service from '../../../api/notification'

const props = defineProps({ email: Boolean, items: { type: Array, required: true } })
const emit = defineEmits(['change'])
const label = computed(() => props.email ? '收件人' : '频道')
const name = ref('')
const address = ref('')
const visible = ref(false)
const busy = ref(false)

function open () {
  name.value = address.value = ''
  visible.value = true
}

async function add () {
  if (busy.value || !name.value) return
  busy.value = true
  const done = () => {
    visible.value = false
    emit('change')
    ElMessage.success('已添加' + label.value)
  }
  try {
    if (props.email) await service.createMailUser({ username: name.value, email: address.value }, done)
    else await service.createSlackChannel(name.value, done)
  } finally {
    busy.value = false
  }
}

async function remove (item) {
  const confirmed = await ElMessageBox.confirm('确定移除「' + (item.email || item.name) + '」？', '移除' + label.value, {
    confirmButtonText: '移除', cancelButtonText: '取消', type: 'warning'
  }).then(() => true, () => false)
  if (!confirmed) return
  busy.value = true
  try {
    const action = props.email ? service.removeMailUser : service.removeSlackChannel
    await action(item.id, () => {
      emit('change')
      ElMessage.success('已移除' + label.value)
    })
  } finally {
    busy.value = false
  }
}
</script>

<style scoped>
.recipients { border-top: 1px solid var(--line); margin-top: 24px; padding-top: 20px; font-size: 14px; }
header, li { display: flex; gap: 12px; justify-content: space-between; align-items: center; }
h2 { font-size: 16px; margin: 0; }
ul { padding: 0; margin: 12px 0 0; }
li { padding: 6px 0; overflow-wrap: anywhere; }
li + li { border-top: 1px solid var(--line); }
.icon-btn { flex-shrink: 0; }
.icon-btn:hover { color: var(--el-color-danger); }
footer { text-align: right; }
</style>
