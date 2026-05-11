import api from './index'

export const getList = (params) => api.get('/overseas-customers', { params })
export const getById = (id) => api.get(`/overseas-customers/${id}`)
export const create = (data) => api.post('/overseas-customers', data)
export const update = (id, data) => api.put(`/overseas-customers/${id}`, data)
export const remove = (id) => api.delete(`/overseas-customers/${id}`)
