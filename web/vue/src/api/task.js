import httpClient from '../utils/httpClient'

export default {
  // 任务列表
  list (query, callback) {
    httpClient.batchGet([
      {
        uri: '/task',
        params: query
      },
      {
        uri: '/host/all'
      }
    ], callback)
  },

  detail (id, callback) {
    if (!id) {
      httpClient.get('/host/all', {}, hosts => callback(null, hosts))
      return
    }
    httpClient.batchGet([
      {
        uri: `/task/${id}`
      },
      {
        uri: '/host/all'
      }
    ], callback)
  },

  update (data, callback) {
    httpClient.post('/task/store', data, callback)
  },

  remove (id, callback) {
    httpClient.post(`/task/remove/${id}`, {}, callback)
  },

  setStatus (id, status, callback) {
    const action = status === 1 ? 'enable' : 'disable'
    return httpClient.post(`/task/${action}/${id}`, {}, callback)
  },

  run (id, callback) {
    httpClient.get(`/task/run/${id}`, {}, callback)
  }
}
