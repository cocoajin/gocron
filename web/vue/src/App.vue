<template>
  <section v-if="!ready" class="startup">
    <img src="./assets/mark.svg" width="40" alt="GoCron">
    <template v-if="failed">
      暂时无法连接调度服务
      <el-button @click="start">重新连接</el-button>
    </template>
  </section>
  <router-view v-else-if="route.meta.noLogin" :key="route.fullPath" />
  <div v-else class="workspace">
    <header class="mobile-bar">
      <button class="icon-btn" aria-label="打开导航" @click="drawer = true"><Menu :size="21" /></button>
      <router-link class="brand" to="/task"><img src="./assets/mark.svg" width="30" alt="">GoCron</router-link>
    </header>
    <button v-if="drawer" class="scrim" aria-label="收起导航" @click="drawer = false" />
    <aside class="rail" :class="{ open: drawer }" @keydown.esc="drawer = false">
      <router-link class="brand" to="/task" @click="drawer = false">
        <img src="./assets/mark.svg" width="36" alt="">GoCron
      </router-link>
      <nav @click="drawer = false" aria-label="主导航">
        <template v-for="item in links" :key="item.path">
          <template v-if="!item.admin || user.isAdmin">
            <div v-if="item.group" class="group">{{ item.group }}</div>
            <router-link :to="item.path" :class="{ current: active === item.path }">
              <component :is="item.icon" :size="19" />{{ item.name }}
            </router-link>
          </template>
        </template>
      </nav>
      <div class="account">
        <el-dropdown trigger="click" placement="top-start" @command="onCommand">
          <button class="profile" aria-label="账号菜单">
            <span class="avatar">{{ [...user.username][0]?.toUpperCase() }}</span>
            <span class="identity"><b>{{ user.username }}</b><small>{{ user.isAdmin ? '管理员' : '普通用户' }}</small></span>
            <ChevronsUpDown :size="16" />
          </button>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item command="/user/edit-my-password"><KeyRound :size="16" />修改密码</el-dropdown-item>
              <el-dropdown-item v-if="user.isAdmin" command="/system/notification/webhook"><Bell :size="16" />通知设置</el-dropdown-item>
              <el-dropdown-item command="logout" divided><LogOut :size="16" />退出登录</el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </div>
    </aside>
    <main id="main-container">
      <router-view :key="route.fullPath" />
    </main>
  </div>
</template>

<script setup>
import { ElButton, ElDropdown, ElDropdownItem, ElDropdownMenu } from 'element-plus'
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useStore } from 'vuex'
import { Bell, CalendarClock, ChevronsUpDown, History, KeyRound, LogOut, Menu, ScrollText, Server, Users } from '@lucide/vue'
import installService from './api/install'

const store = useStore()
const router = useRouter()
const route = useRoute()
const ready = ref(false)
const failed = ref(false)
const drawer = ref(false)
const user = computed(() => store.getters.user)
const links = [
  { group: '任务调度', name: '定时任务', path: '/task', icon: CalendarClock },
  { name: '执行日志', path: '/task/log', icon: ScrollText },
  { name: '任务节点', path: '/host', icon: Server },
  { group: '系统管理', name: '用户管理', path: '/user', icon: Users, admin: true },
  { name: '登录日志', path: '/system/login-log', icon: History, admin: true }
]
const active = computed(() => {
  if (route.path === '/user/edit-my-password') return ''
  return [...links].reverse().find(item => route.path === item.path || route.path.startsWith(item.path + '/'))?.path
})

async function start () {
  failed.value = false
  await router.isReady()
  await installService.status(installed => store.commit('setInstalled', installed))
  if (store.state.installed === null) {
    failed.value = true
    return
  }
  if (!store.state.installed) {
    store.commit('logout')
    await router.replace('/install')
  } else if (route.name === 'install') {
    await router.replace('/task')
  }
  ready.value = true
}
onMounted(start)

function onCommand (command) {
  drawer.value = false
  if (command === 'logout') {
    store.commit('logout')
    router.replace('/user/login')
  } else {
    router.push(command)
  }
}
</script>

<style scoped>
.startup { display: grid; place-items: center; align-content: center; gap: 15px; min-height: 100vh; }
.workspace { --rail: 216px; min-height: 100vh; padding-left: var(--rail); }
.rail {
  position: fixed; z-index: 20; inset: 0 auto 0 0; width: var(--rail); background: white;
  border-right: 1px solid var(--line); display: flex; flex-direction: column; padding: 30px 16px 16px;
}
.brand { display: flex; align-items: center; gap: 10px; margin: 0 12px; font-weight: 700; font-size: 23px; letter-spacing: -.85px; color: var(--ink); }
nav { flex: 1; overflow: auto; padding-bottom: 20px; }
.group { font-size: 12px; color: #80918f; padding: 36px 15px 10px; letter-spacing: 1px; }
nav a {
  display: flex; align-items: center; gap: 13px; height: 44px; border-radius: 9px;
  padding: 0 15px; margin: 3px 0; font-size: 14px; color: #465c5a; font-weight: 500;
}
nav a:hover, .profile:hover { background: var(--canvas); }
nav .current, nav .current:hover { font-weight: 600; color: var(--accent); background: #e6f5ef; }
.account { border-top: 1px solid var(--line); padding-top: 14px; }
.account .el-dropdown { width: 100%; }
.profile {
  display: flex; gap: 10px; align-items: center; background: none; width: 100%; color: var(--muted);
  padding: 10px; border: 0; border-radius: 10px; text-align: left;
}
.identity { flex: 1; min-width: 0; }
.identity b, .identity small { display: block; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.identity b { font-size: 14px; color: var(--ink); font-weight: 600; }
.identity small { font-size: 12px; margin-top: 5px; }
.avatar { display: grid; place-items: center; background: #def0e9; color: var(--accent); font-size: 17px; font-weight: 600; width: 36px; height: 36px; border-radius: 50%; }
#main-container { padding: 36px clamp(24px, 3.1vw, 56px) 52px; margin: 0 auto; max-width: 1540px; }
.mobile-bar, .scrim { display: none; }
@media (max-width: 960px) {
  .workspace { padding: 0; }
  .mobile-bar { display: flex; padding: 12px 14px; background: white; border-bottom: 1px solid var(--line); }
  .brand { font-size: 20px; gap: 8px; }
  .rail { display: none; }
  .rail.open { display: flex; }
  .scrim { display: block; position: fixed; inset: 0; z-index: 19; background: #0a282760; border: 0; }
  #main-container { padding: 24px 16px 40px; }
}
</style>
