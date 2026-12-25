import httpClient from '../utils/httpClient'

export default {
  list (query, callback) {
    return httpClient.get('/user', query, callback)
  },

  detail (id, callback) {
    return httpClient.get(`/user/${id}`, {}, callback)
  },

  update (data, callback) {
    return httpClient.post('/user/store', data, callback)
  },

  login (username, password, callback) {
    return httpClient.post('/user/login', {username, password}, callback)
  },

  setStatus (id, status, callback) {
    const action = status === 1 ? 'enable' : 'disable'
    return httpClient.post(`/user/${action}/${id}`, {}, callback)
  },

  remove (id, callback) {
    return httpClient.post(`/user/remove/${id}`, {}, callback)
  },

  editPassword (data, callback) {
    return httpClient.post(`/user/editPassword/${data.id}`, {
      'new_password': data.new_password,
      'confirm_new_password': data.confirm_new_password
    }, callback)
  },

  editMyPassword (data, callback) {
    return httpClient.post(`/user/editMyPassword`, data, callback)
  }
}
