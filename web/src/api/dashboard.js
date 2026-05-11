import api from './index'

export const getStats = () => api.get('/dashboard/stats')
export const getManagement = () => api.get('/dashboard/management')
export const getSales = () => api.get('/dashboard/sales')
export const getRisk = () => api.get('/dashboard/risk')
export const getFinance = () => api.get('/dashboard/finance')
