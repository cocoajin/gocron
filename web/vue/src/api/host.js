import httpClient from '../utils/httpClient'

export default {
  local (callback) {
    return httpClient.post('/host/local', {}, callback)
  },

  // 节点列表
  list (query, callback) {
    return httpClient.get('/host', query, callback)
  },

  all (query, callback) {
    return httpClient.get('/host/all', {}, callback)
  },

  detail (id, callback) {
    return httpClient.get(`/host/${id}`, {}, callback)
  },

  update (data, callback) {
    return httpClient.post('/host/store', data, callback)
  },

  remove (id, callback) {
    return httpClient.post(`/host/remove/${id}`, {}, callback)
  },

  ping (id, callback) {
    return httpClient.get(`/host/ping/${id}`, {}, callback)
  }
}
