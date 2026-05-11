import api from './index'

// 仪表盘
export const getDashboardStats = () => api.get('/dashboard/stats')
export const getManagementDashboard = () => api.get('/dashboard/management')
export const getSalesDashboard = () => api.get('/dashboard/sales')
export const getRiskDashboard = () => api.get('/dashboard/risk')
export const getFinanceDashboard = () => api.get('/dashboard/finance')

// 通用CRUD工厂
const crud = (baseURL) => ({
  getList: (params) => api.get(baseURL, { params }),
  getById: (id) => api.get(`${baseURL}/${id}`),
  create: (data) => api.post(baseURL, data),
  update: (id, data) => api.put(`${baseURL}/${id}`, data),
  remove: (id) => api.delete(`${baseURL}/${id}`)
})

// 客户管理
export const customerApi = crud('/customers')
export const overseasCustomerApi = crud('/overseas-customers')
export const supplierApi = crud('/suppliers')
export const factoryApi = crud('/factories')
export const agencyApi = crud('/agencies')
export const merchantApi = crud('/merchants')
export const forwarderApi = crud('/freight-forwarder-agreements')
export const productApi = crud('/products')

// 合同管理
export const exportContractApi = {
  ...crud('/export-sales-contracts'),
  submit: (id) => api.post(`/export-sales-contracts/${id}/submit`),
  approve: (id) => api.post(`/export-sales-contracts/${id}/approve`),
  reject: (id) => api.post(`/export-sales-contracts/${id}/reject`)
}
export const agencyAgreementApi = crud('/agency-export-agreements')
export const purchaseContractApi = crud('/purchase-contracts')
export const freightAgreementApi = crud('/freight-forwarder-agreements')

// 订单
export const orderApi = crud('/orders')

// 财务
export const collectionApi = crud('/finance/collections')
export const paymentApi = crud('/finance/payments')
export const invoiceApi = crud('/finance/invoices')

// 垫资
export const advanceApi = {
  ...crud('/advances'),
  approve: (id) => api.post(`/advances/${id}/approve`),
  getCapital: () => api.get('/advances/capital'),
  getRisk: () => api.get('/advances/risk'),
  getLedger: () => api.get('/advances/ledger')
}

// 结算
export const settlementApi = {
  ...crud('/settlements'),
  getRecords: (id) => api.get(`/settlements/${id}/records`)
}

// 退税
export const taxRefundApi = crud('/tax-refund/declarations')
export const taxSubjectApi = crud('/tax-refund/subjects')

// 物流
export const logisticsEntrustApi = crud('/logistics/entrustments')
export const bookingApi = crud('/logistics/bookings')
export const packingListApi = crud('/logistics/packing-lists')

// 报关
export const customsEntrustApi = crud('/customs/entrustments')
export const customsDeclApi = crud('/customs/declarations')

// 审批
export const approvalApi = {
  ...crud('/approvals'),
  approve: (id) => api.post(`/approvals/${id}/approve`),
  reject: (id, data) => api.post(`/approvals/${id}/reject`, data)
}

// 用户/角色
export const userApi = crud('/users')
export const roleApi = crud('/roles')

// 系统
export const getSystemLogs = (params) => api.get('/system/logs', { params })
export const dictionaryApi = crud('/dictionaries')
export const parameterApi = { ...crud('/parameters') }
export const templateApi = crud('/templates')
export const documentApi = crud('/documents')
export const creditApi = crud('/credit')
export const evaluationApi = crud('/evaluations')
export const followupApi = crud('/followups')
