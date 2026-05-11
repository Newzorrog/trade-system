import api from './index'

export const getList = (params) => api.get('/agencies', { params })
export const getById = (id) => api.get(`/agencies/${id}`)
export const create = (data) => api.post('/agencies', data)
export const update = (id, data) => api.put(`/agencies/${id}`, data)
export const remove = (id) => api.delete(`/agencies/${id}`)
