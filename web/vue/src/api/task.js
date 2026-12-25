import httpClient from '../utils/httpClient'

export default {
  // 任务列表
  list (query, callback) {
    return httpClient.get('/task', query, callback)
  },

  overview (callback) {
    return httpClient.get('/task/overview', {}, callback)
  },

  detail (id, callback) {
    return httpClient.batchGet([
      {
        uri: `/task/${id}`
      },
      {
        uri: '/host/all'
      }
    ], callback)
  },

  update (data, callback) {
    return httpClient.post('/task/store', data, callback)
  },

  remove (id, callback) {
    return httpClient.post(`/task/remove/${id}`, {}, callback)
  },

  setStatus (id, status, callback) {
    const action = status === 1 ? 'enable' : 'disable'
    return httpClient.post(`/task/${action}/${id}`, {}, callback)
  },

  run (id, callback) {
    return httpClient.get(`/task/run/${id}`, {}, callback)
  }
}
