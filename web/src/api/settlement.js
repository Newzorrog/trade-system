import api from './index'

export const getList = (params) => api.get('/settlements', { params })
export const getById = (id) => api.get(`/settlements/${id}`)
export const create = (data) => api.post('/settlements', data)
export const update = (id, data) => api.put(`/settlements/${id}`, data)
export const getRecords = (id, params) => api.get(`/settlements/${id}/records`, { params })
