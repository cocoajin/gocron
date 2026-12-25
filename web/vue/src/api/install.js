import httpClient from '../utils/httpClient'

export default {
  store (data, callback) {
    return httpClient.post('/install/store', data, callback)
  },
  status (callback) {
    return httpClient.get('/install/status', {}, callback)
  }
}
