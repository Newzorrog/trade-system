import api from './index'

export const getEntrustments = (params) => api.get('/customs/entrustments', { params })
export const getEntrustment = (id) => api.get(`/customs/entrustments/${id}`)
export const createEntrustment = (data) => api.post('/customs/entrustments', data)
export const updateEntrustment = (id, data) => api.put(`/customs/entrustments/${id}`, data)
export const deleteEntrustment = (id) => api.delete(`/customs/entrustments/${id}`)

export const getDeclarations = (params) => api.get('/customs/declarations', { params })
export const getDeclaration = (id) => api.get(`/customs/declarations/${id}`)
export const createDeclaration = (data) => api.post('/customs/declarations', data)
export const updateDeclaration = (id, data) => api.put(`/customs/declarations/${id}`, data)
export const deleteDeclaration = (id) => api.delete(`/customs/declarations/${id}`)
