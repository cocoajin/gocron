import axios from 'axios'
import { ElMessage as Message } from 'element-plus'
import router from '../router/index'
import store from '../store/index'
import Qs from 'qs'

// 成功状态码
const SUCCESS_CODE = 0
// 认证失败
const AUTH_ERROR_CODE = 401
// 应用未安装
const APP_NOT_INSTALL_CODE = 801

axios.defaults.baseURL = '/api'
axios.defaults.timeout = 10000
axios.defaults.responseType = 'json'
axios.interceptors.request.use(config => {
  config.headers['Auth-Token'] = store.getters.user.token
  return config
})

function handle (promise, next) {
  return promise.then((res) => successCallback(res, next))
    .catch((error) => failureCallback(error))
}

function checkResponseCode (res) {
  // 旧会话的迟到响应不能覆盖新用户的数据或登录状态
  if (res.config.headers['Auth-Token'] !== store.getters.user.token) {
    return false
  }
  const {code, message} = res.data
  if (code === APP_NOT_INSTALL_CODE || code === AUTH_ERROR_CODE) {
    if (code === APP_NOT_INSTALL_CODE) store.commit('setInstalled', false)
    store.commit('logout')
    router.replace(code === APP_NOT_INSTALL_CODE ? '/install' : '/user/login')
    return false
  }
  if (code !== SUCCESS_CODE) {
    Message.error({message})
    return false
  }

  return true
}

function successCallback (res, next) {
  if (!checkResponseCode(res)) {
    return
  }
  if (!next) {
    return
  }
  next(res.data.data, res.data.code, res.data.message)
}

function failureCallback (error) {
  Message.error({
    message: '请求失败 - ' + error
  })
}

export default {
  get (uri, params, next) {
    const promise = axios.get(uri, {params})
    return handle(promise, next)
  },

  batchGet (uriGroup, next) {
    const requests = []
    for (let item of uriGroup) {
      let params = {}
      if (item.params !== undefined) {
        params = item.params
      }
      requests.push(axios.get(item.uri, {params}))
    }

    return axios.all(requests).then(axios.spread(function (...res) {
      const result = []
      for (let item of res) {
        if (!checkResponseCode(item)) {
          return
        }
        result.push(item.data.data)
      }
      next(...result)
    })).catch((error) => failureCallback(error))
  },

  post (uri, data, next) {
    const promise = axios.post(uri, Qs.stringify(data), {
      headers: {
        post: {
          'Content-Type': 'application/x-www-form-urlencoded'
        }
      }
    })
    return handle(promise, next)
  }
}
