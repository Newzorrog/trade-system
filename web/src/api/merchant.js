import api from './index'

export const getList = (params) => api.get('/merchants', { params })
export const getById = (id) => api.get(`/merchants/${id}`)
export const create = (data) => api.post('/merchants', data)
export const update = (id, data) => api.put(`/merchants/${id}`, data)
export const remove = (id) => api.delete(`/merchants/${id}`)
