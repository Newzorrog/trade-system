import api from './index'

// 出口销售合同
export const getExportContracts = (params) => api.get('/export-sales-contracts', { params })
export const getExportContract = (id) => api.get(`/export-sales-contracts/${id}`)
export const createExportContract = (data) => api.post('/export-sales-contracts', data)
export const updateExportContract = (id, data) => api.put(`/export-sales-contracts/${id}`, data)
export const deleteExportContract = (id) => api.delete(`/export-sales-contracts/${id}`)
export const submitExportContract = (id) => api.post(`/export-sales-contracts/${id}/submit`)
export const approveExportContract = (id) => api.post(`/export-sales-contracts/${id}/approve`)
export const rejectExportContract = (id) => api.post(`/export-sales-contracts/${id}/reject`)

// 代理出口协议
export const getAgencyAgreements = (params) => api.get('/agency-export-agreements', { params })
export const getAgencyAgreement = (id) => api.get(`/agency-export-agreements/${id}`)
export const createAgencyAgreement = (data) => api.post('/agency-export-agreements', data)
export const updateAgencyAgreement = (id, data) => api.put(`/agency-export-agreements/${id}`, data)
export const deleteAgencyAgreement = (id) => api.delete(`/agency-export-agreements/${id}`)

// 采购合同
export const getPurchaseContracts = (params) => api.get('/purchase-contracts', { params })
export const getPurchaseContract = (id) => api.get(`/purchase-contracts/${id}`)
export const createPurchaseContract = (data) => api.post('/purchase-contracts', data)
export const updatePurchaseContract = (id, data) => api.put(`/purchase-contracts/${id}`, data)
export const deletePurchaseContract = (id) => api.delete(`/purchase-contracts/${id}`)

// 货代协议
export const getFreightAgreements = (params) => api.get('/freight-forwarder-agreements', { params })
export const getFreightAgreement = (id) => api.get(`/freight-forwarder-agreements/${id}`)
export const createFreightAgreement = (data) => api.post('/freight-forwarder-agreements', data)
export const updateFreightAgreement = (id, data) => api.put(`/freight-forwarder-agreements/${id}`, data)
export const deleteFreightAgreement = (id) => api.delete(`/freight-forwarder-agreements/${id}`)
