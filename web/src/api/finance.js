import api from './index'

// 收款管理
export const getCollections = (params) => api.get('/finance/collections', { params })
export const getCollection = (id) => api.get(`/finance/collections/${id}`)
export const createCollection = (data) => api.post('/finance/collections', data)
export const updateCollection = (id, data) => api.put(`/finance/collections/${id}`, data)
export const deleteCollection = (id) => api.delete(`/finance/collections/${id}`)

// 付款管理
export const getPayments = (params) => api.get('/finance/payments', { params })
export const getPayment = (id) => api.get(`/finance/payments/${id}`)
export const createPayment = (data) => api.post('/finance/payments', data)
export const updatePayment = (id, data) => api.put(`/finance/payments/${id}`, data)
export const deletePayment = (id) => api.delete(`/finance/payments/${id}`)

// 发票管理
export const getInvoices = (params) => api.get('/finance/invoices', { params })
export const getInvoice = (id) => api.get(`/finance/invoices/${id}`)
export const createInvoice = (data) => api.post('/finance/invoices', data)
export const updateInvoice = (id, data) => api.put(`/finance/invoices/${id}`, data)
export const deleteInvoice = (id) => api.delete(`/finance/invoices/${id}`)
