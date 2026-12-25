import { createRouter, createWebHashHistory } from 'vue-router'
import store from '../store/index'
import NotFound from '../components/common/notFound.vue'

const TaskList = () => import('../pages/task/list.vue')
const TaskEdit = () => import('../pages/task/edit.vue')
const TaskLog = () => import('../pages/taskLog/list.vue')

const HostList = () => import('../pages/host/list.vue')
const HostEdit = () => import('../pages/host/edit.vue')

const UserList = () => import('../pages/user/list.vue')
const UserEdit = () => import('../pages/user/edit.vue')
const UserLogin = () => import('../pages/user/login.vue')
const UserEditPassword = () => import('../pages/user/editPassword.vue')
const UserEditMyPassword = () => import('../pages/user/editMyPassword.vue')

const NotificationEmail = () => import('../pages/system/notification/email.vue')
const NotificationSlack = () => import('../pages/system/notification/slack.vue')
const NotificationWebhook = () => import('../pages/system/notification/webhook.vue')

const LoginLog = () => import('../pages/system/loginLog.vue')


const router = createRouter({
  history: createWebHashHistory(),
  routes: [
    {
      path: '/:pathMatch(.*)*',
      component: NotFound,
      meta: {
        noLogin: true,
        noNeedAdmin: true
      }
    },
    {
      path: '/',
      redirect: '/task'
    },
    {
      path: '/install',
      name: 'install',
      component: UserLogin,
      meta: {
        noLogin: true,
        noNeedAdmin: true
      }
    },
    {
      path: '/task',
      name: 'task-list',
      component: TaskList,
      meta: {
        noNeedAdmin: true
      }
    },
    {
      path: '/task/create',
      name: 'task-create',
      component: TaskEdit
    },
    {
      path: '/task/edit/:id',
      name: 'task-edit',
      component: TaskEdit
    },
    {
      path: '/task/log',
      name: 'task-log',
      component: TaskLog,
      meta: {
        noNeedAdmin: true
      }
    },
    {
      path: '/host',
      name: 'host-list',
      component: HostList,
      meta: {
        noNeedAdmin: true
      }
    },
    {
      path: '/host/create',
      name: 'host-create',
      component: HostEdit
    },
    {
      path: '/host/edit/:id',
      name: 'host-edit',
      component: HostEdit
    },
    {
      path: '/user',
      name: 'user-list',
      component: UserList
    },
    {
      path: '/user/create',
      name: 'user-create',
      component: UserEdit
    },
    {
      path: '/user/edit/:id',
      name: 'user-edit',
      component: UserEdit
    },
    {
      path: '/user/login',
      name: 'user-login',
      component: UserLogin,
      meta: {
        noLogin: true
      }
    },
    {
      path: '/user/edit-password/:id',
      name: 'user-edit-password',
      component: UserEditPassword
    },
    {
      path: '/user/edit-my-password',
      name: 'user-edit-my-password',
      component: UserEditMyPassword,
      meta: {
        noNeedAdmin: true
      }
    },
    {
      path: '/system',
      redirect: '/system/login-log'
    },
    {
      path: '/system/notification/email',
      name: 'system-notification-email',
      component: NotificationEmail
    },
    {
      path: '/system/notification/slack',
      name: 'system-notification-slack',
      component: NotificationSlack
    },
    {
      path: '/system/notification/webhook',
      name: 'system-notification-webhook',
      component: NotificationWebhook
    },
    {
      path: '/system/login-log',
      name: 'login-log',
      component: LoginLog
    }
  ]
})

router.beforeEach(to => {
  const { installed } = store.state
  if (installed === false) return to.name === 'install' || '/install'
  if (to.name === 'install' && installed) return '/task'
  if (to.name === 'user-login' && store.getters.login) return '/task'
  if (to.meta.noLogin) return true
  if (!store.getters.login) return { path: '/user/login', query: { redirect: to.fullPath } }
  if (!store.getters.user.isAdmin && !to.meta.noNeedAdmin) return '/task'
})

export default router
