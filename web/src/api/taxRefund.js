import api from './index'

export const getDeclarations = (params) => api.get('/tax-refund/declarations', { params })
export const getDeclaration = (id) => api.get(`/tax-refund/declarations/${id}`)
export const createDeclaration = (data) => api.post('/tax-refund/declarations', data)
export const updateDeclaration = (id, data) => api.put(`/tax-refund/declarations/${id}`, data)
export const deleteDeclaration = (id) => api.delete(`/tax-refund/declarations/${id}`)

export const getSubjects = (params) => api.get('/tax-refund/subjects', { params })
export const getSubject = (id) => api.get(`/tax-refund/subjects/${id}`)
export const createSubject = (data) => api.post('/tax-refund/subjects', data)
export const updateSubject = (id, data) => api.put(`/tax-refund/subjects/${id}`, data)
export const deleteSubject = (id) => api.delete(`/tax-refund/subjects/${id}`)
