import httpClient from '../utils/httpClient'

export default {
  list (query, callback) {
    return httpClient.get('/task/log', query, callback)
  },

  clear (callback) {
    return httpClient.post('/task/log/clear', {}, callback)
  },

  stop (id, taskId, callback) {
    return httpClient.post('/task/log/stop', {id, task_id: taskId}, callback)
  }
}
