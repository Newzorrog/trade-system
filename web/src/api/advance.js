import api from './index'

export const getList = (params) => api.get('/advances', { params })
export const getById = (id) => api.get(`/advances/${id}`)
export const create = (data) => api.post('/advances', data)
export const update = (id, data) => api.put(`/advances/${id}`, data)
export const approve = (id) => api.post(`/advances/${id}/approve`)
export const getCapital = () => api.get('/advances/capital')
export const getRisk = () => api.get('/advances/risk')
export const getLedger = (params) => api.get('/advances/ledger', { params })
