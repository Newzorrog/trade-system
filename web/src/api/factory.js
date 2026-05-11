import api from './index'

export const getList = (params) => api.get('/factories', { params })
export const getById = (id) => api.get(`/factories/${id}`)
export const create = (data) => api.post('/factories', data)
export const update = (id, data) => api.put(`/factories/${id}`, data)
export const remove = (id) => api.delete(`/factories/${id}`)
