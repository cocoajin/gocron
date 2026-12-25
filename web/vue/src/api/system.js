import httpClient from '../utils/httpClient'

export default {
  loginLogList (query, callback) {
    return httpClient.get('/system/login-log', query, callback)
  }
}
