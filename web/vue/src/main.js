import { createApp } from 'vue'
import { ElLoading, provideGlobalConfig } from 'element-plus'
import zhCn from 'element-plus/es/locale/lang/zh-cn'
import 'element-plus/es/components/button/style/css'
import 'element-plus/es/components/dialog/style/css'
import 'element-plus/es/components/drawer/style/css'
import 'element-plus/es/components/dropdown/style/css'
import 'element-plus/es/components/form/style/css'
import 'element-plus/es/components/input/style/css'
import 'element-plus/es/components/input-number/style/css'
import 'element-plus/es/components/loading/style/css'
import 'element-plus/es/components/message/style/css'
import 'element-plus/es/components/message-box/style/css'
import 'element-plus/es/components/pagination/style/css'
import 'element-plus/es/components/radio/style/css'
import 'element-plus/es/components/radio-group/style/css'
import 'element-plus/es/components/select/style/css'
import 'element-plus/es/components/skeleton/style/css'
import 'element-plus/es/components/switch/style/css'
import 'element-plus/es/components/table/style/css'
import 'element-plus/es/components/time-picker/style/css'
import 'element-plus/es/components/form-item/style/css'
import 'element-plus/es/components/dropdown-menu/style/css'
import 'element-plus/es/components/dropdown-item/style/css'
import 'element-plus/es/components/table-column/style/css'
import 'element-plus/es/components/icon/style/css'
import 'element-plus/es/components/option/style/css'
import './styles.css'
import App from './App.vue'
import router from './router'
import store from './store/index'
const app = createApp(App)
provideGlobalConfig({ locale: zhCn }, app, true)
app.use(ElLoading)
app.use(router)
app.use(store)
app.config.globalProperties.$formatTime = function (time) {
  const fillZero = function (num) {
    return num >= 10 ? num : '0' + num
  }
  const date = new Date(time)

  const result = date.getFullYear() + '-' +
  (fillZero(date.getMonth() + 1)) + '-' +
  fillZero(date.getDate()) + ' ' +
  fillZero(date.getHours()) + ':' +
  fillZero(date.getMinutes()) + ':' +
  fillZero(date.getSeconds())

  if (result.indexOf('20') !== 0) {
    return ''
  }

  return result
}

app.mount('#app')
