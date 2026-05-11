import api from './index'

export const getList = (params) => api.get('/suppliers', { params })
export const getById = (id) => api.get(`/suppliers/${id}`)
export const create = (data) => api.post('/suppliers', data)
export const update = (id, data) => api.put(`/suppliers/${id}`, data)
export const remove = (id) => api.delete(`/suppliers/${id}`)
