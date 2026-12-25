<template>
  <main class="welcome">
    <div class="card">
      <div class="poster">
        <div class="wordmark"><img src="../../assets/mark.svg" alt="" width="38">GoCron</div>
        <ClockArt class="art"/>
        <div class="poster-label">定时任务管理 <span>HTTP &nbsp; / &nbsp; SHELL</span></div>
      </div>
      <form @submit.prevent="submit">
        <h1>{{ installing ? '创建管理员' : '登录 GoCron' }}</h1>
        <p>{{ installing ? '设置一个登录账号，即可开始管理定时任务。' : '使用你的账号和密码进入任务管理。' }}</p>
        <label for="account">账号</label>
        <el-input id="account" v-model="username" autocomplete="username" size="large" required
                  :placeholder="installing ? '设置管理员账号' : '请输入账号'" :maxlength="installing ? 32 : undefined">
          <template #prefix><UserRound :size="17" /></template>
        </el-input>
        <label for="password">密码</label>
        <el-input id="password" v-model="password" type="password" show-password size="large" required
                  :autocomplete="installing ? 'new-password' : 'current-password'" :placeholder="installing ? '设置登录密码' : '请输入密码'">
          <template #prefix><LockKeyhole :size="17" /></template>
        </el-input>
        <el-button type="primary" size="large" native-type="submit" :loading="busy">
          {{ installing ? '创建并进入' : '登录' }}<ArrowRight v-if="!busy" :size="17" />
        </el-button>
        <div v-if="installing" class="hint"><Database :size="15"/>自动创建本地 SQLite 数据库，无需配置</div>
      </form>
    </div>
  </main>
</template>

<script setup>
import { ElButton, ElInput, ElMessage } from 'element-plus'
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useStore } from 'vuex'
import { ArrowRight, Database, LockKeyhole, UserRound } from '@lucide/vue'
import ClockArt from '../../components/ClockArt.vue'
import userService from '../../api/user'
import installService from '../../api/install'

const store = useStore()
const route = useRoute()
const router = useRouter()
const installing = route.name === 'install'
const busy = ref(false)
const username = ref('')
const password = ref('')

function enter (data) {
  store.commit('setInstalled', true)
  store.commit('setUser', {
    token: data.token, uid: data.uid, username: data.username, isAdmin: data.is_admin
  })
  const dest = route.query.redirect
  router.replace(!installing && typeof dest === 'string' && /^\/(task|host|user|system)([/?]|$)/.test(dest) ? dest : '/task')
}

async function submit () {
  if (busy.value) return
  const account = username.value.trim()
  if (!account || !password.value) return ElMessage.warning('请输入账号和密码')
  busy.value = true
  try {
    if (installing) {
      await installService.store({admin_username: account, admin_password: password.value}, enter)
      // 其他标签页已完成安装，或安装成功但响应丢失时，恢复到登录页。
      if (!store.state.installed) {
        await installService.status(installed => {
          if (installed) {
            store.commit('setInstalled', true)
            router.replace('/user/login')
          }
        })
      }
    } else {
      await userService.login(account, password.value, enter)
    }
  } finally {
    busy.value = false
  }
}
</script>

<style scoped>
.welcome {
  display: grid; place-items: center; min-height: 100vh; min-height: 100dvh; padding: 32px;
  background: radial-gradient(ellipse at 16% 6%, #e2f2ec, transparent 55%), radial-gradient(ellipse at 83% 100%, #ebf1e6, transparent 50%), #f4f7f5;
}
.card {
  width: min(100%, 970px); display: grid; grid-template-columns: 48fr 52fr; align-items: center;
  border-radius: 26px; overflow: hidden; box-shadow: 0 25px 90px #274b4220, 0 3px 12px #274b4209;
  background: white;
}
.poster {
  display: flex; align-self: stretch; flex-direction: column; justify-content: space-between; color: white; padding: 36px 0 34px;
  background: radial-gradient(#baffec26 .9px, transparent 1px) 0 0 / 19px 19px, radial-gradient(ellipse at 70% 22%, #23886e, transparent 64%), linear-gradient(150deg, #0a4037, #0c5949);
}
.wordmark, .poster-label { display: flex; align-items: center; margin: 0 36px; }
.wordmark { font-size: 24px; letter-spacing: -.8px; font-weight: 700; gap: 10px; }
.wordmark img { outline: 1px solid #eefffb5e; border-radius: 12px; }
.art { width: 100%; min-height: 0; }
.poster-label { font-size: 13px; letter-spacing: 2px; justify-content: space-between; color: #d6f4ea; }
.poster-label span { font: 11px var(--mono); letter-spacing: 1.5px; }
form { width: min(72%, 346px); margin: 0 auto; padding: 48px 0; }
h1 { margin: 0; font-size: 28px; line-height: 1.4; letter-spacing: -.5px; }
p { margin: 10px 0 32px; color: var(--muted); line-height: 1.7; }
label { display: block; font-weight: 500; margin: 20px 0 9px; }
.el-button { margin-top: 30px; width: 100%; font-size: 15px; height: 46px; }
.hint { margin-top: 20px; display: flex; align-items: center; justify-content: center; gap: 7px; color: var(--muted); font-size: 12px; }
@media (max-width: 760px) {
  .welcome { padding: 18px; }
  .card { grid-template-columns: 100%; max-width: 440px; border-radius: 18px; }
  .poster { padding: 24px 0; position: relative; overflow: hidden; }
  .art { width: 152px; position: absolute; top: -30px; right: -4px; transform: rotate(-12deg); }
  .poster-label { display: none; }
  .wordmark { margin: 0 24px; font-size: 21px; }
  form { width: 100%; padding: 32px 24px; }
  h1 { font-size: 24px; }
  p { margin-bottom: 24px; font-size: 13px; }
}
</style>
