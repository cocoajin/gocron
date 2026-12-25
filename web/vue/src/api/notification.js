import httpClient from '../utils/httpClient'

export default {
  slack (callback) {
    return httpClient.get('/system/slack', {}, callback)
  },
  updateSlack (data, callback) {
    return httpClient.post('/system/slack/update', data, callback)
  },
  createSlackChannel (channel, callback) {
    return httpClient.post('/system/slack/channel', {channel}, callback)
  },
  removeSlackChannel (channelId, callback) {
    return httpClient.post(`/system/slack/channel/remove/${channelId}`, {}, callback)
  },
  mail (callback) {
    return httpClient.get('/system/mail', {}, callback)
  },
  updateMail (data, callback) {
    return httpClient.post('/system/mail/update', data, callback)
  },
  createMailUser (data, callback) {
    return httpClient.post('/system/mail/user', data, callback)
  },
  removeMailUser (userId, callback) {
    return httpClient.post(`/system/mail/user/remove/${userId}`, {}, callback)
  },
  webhook (callback) {
    return httpClient.get('/system/webhook', {}, callback)
  },
  updateWebHook (data, callback) {
    return httpClient.post('/system/webhook/update', data, callback)
  }
}
