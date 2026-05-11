import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const routes = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/Login.vue'),
    meta: { requiresAuth: false }
  },
  {
    path: '/',
    component: () => import('@/layouts/MainLayout.vue'),
    meta: { requiresAuth: true },
    children: [
      { path: '', redirect: '/dashboard' },
      { path: 'dashboard', name: 'Dashboard', component: () => import('@/views/Dashboard.vue') },
      // 仪表盘
      { path: 'dashboards/management', name: 'ManagementDashboard', component: () => import('@/views/dashboard/ManagementDashboard.vue') },
      { path: 'dashboards/sales', name: 'SalesDashboard', component: () => import('@/views/dashboard/SalesDashboard.vue') },
      { path: 'dashboards/risk', name: 'RiskDashboard', component: () => import('@/views/dashboard/RiskDashboard.vue') },
      { path: 'dashboards/finance', name: 'FinanceDashboard', component: () => import('@/views/dashboard/FinanceDashboard.vue') },
      // 客户管理
      { path: 'customers', name: 'CustomerList', component: () => import('@/views/customer/CustomerList.vue') },
      { path: 'overseas-customers', name: 'OverseasCustomerList', component: () => import('@/views/customer/OverseasCustomerList.vue') },
      { path: 'domestic-suppliers', name: 'SupplierList', component: () => import('@/views/customer/SupplierList.vue') },
      { path: 'factories', name: 'FactoryList', component: () => import('@/views/customer/FactoryList.vue') },
      { path: 'agency-management', name: 'AgencyList', component: () => import('@/views/customer/AgencyList.vue') },
      { path: 'merchant-management', name: 'MerchantList', component: () => import('@/views/customer/MerchantList.vue') },
      { path: 'freight-forwarder-management', name: 'FreightForwarderList', component: () => import('@/views/customer/FreightForwarderList.vue') },
      { path: 'products', name: 'ProductList', component: () => import('@/views/customer/ProductList.vue') },
      // 合同管理
      { path: 'export-sales-contracts', name: 'ExportContractList', component: () => import('@/views/contract/ExportContractList.vue') },
      { path: 'export-sales-contracts/create', name: 'ExportContractCreate', component: () => import('@/views/contract/ExportContractForm.vue') },
      { path: 'export-sales-contracts/:id', name: 'ExportContractEdit', component: () => import('@/views/contract/ExportContractForm.vue') },
      { path: 'agency-export-agreements', name: 'AgencyAgreementList', component: () => import('@/views/contract/AgencyAgreementList.vue') },
      { path: 'agency-export-agreements/create', name: 'AgencyAgreementCreate', component: () => import('@/views/contract/AgencyAgreementForm.vue') },
      { path: 'agency-export-agreements/:id', name: 'AgencyAgreementEdit', component: () => import('@/views/contract/AgencyAgreementForm.vue') },
      { path: 'purchase-contracts', name: 'PurchaseContractList', component: () => import('@/views/contract/PurchaseContractList.vue') },
      { path: 'purchase-contracts/create', name: 'PurchaseContractCreate', component: () => import('@/views/contract/PurchaseContractForm.vue') },
      { path: 'purchase-contracts/:id', name: 'PurchaseContractEdit', component: () => import('@/views/contract/PurchaseContractForm.vue') },
      { path: 'freight-forwarder-agreements', name: 'FreightAgreementList', component: () => import('@/views/contract/FreightAgreementList.vue') },
      { path: 'freight-forwarder-agreements/:id', name: 'FreightAgreementEdit', component: () => import('@/views/contract/FreightAgreementForm.vue') },
      // 订单管理
      { path: 'orders', name: 'OrderList', component: () => import('@/views/order/OrderList.vue') },
      { path: 'orders/:id', name: 'OrderDetail', component: () => import('@/views/order/OrderDetail.vue') },
      // 采购管理
      { path: 'purchase/applications', name: 'PurchaseApplicationList', component: () => import('@/views/purchase/PurchaseApplicationList.vue') },
      { path: 'purchase/fulfillment', name: 'PurchaseFulfillmentList', component: () => import('@/views/purchase/PurchaseFulfillmentList.vue') },
      // 审批
      { path: 'approvals', name: 'ApprovalList', component: () => import('@/views/approval/ApprovalList.vue') },
      { path: 'approvals/config', name: 'ApprovalConfig', component: () => import('@/views/approval/ApprovalConfig.vue') },
      // 财务管理
      { path: 'finance/collections', name: 'CollectionList', component: () => import('@/views/finance/CollectionList.vue') },
      { path: 'finance/payments', name: 'PaymentList', component: () => import('@/views/finance/PaymentList.vue') },
      { path: 'finance/invoices', name: 'InvoiceList', component: () => import('@/views/finance/InvoiceList.vue') },
      { path: 'finance/reports', name: 'FinanceReport', component: () => import('@/views/finance/FinanceReport.vue') },
      // 垫资管理
      { path: 'advances', name: 'AdvanceList', component: () => import('@/views/advance/AdvanceList.vue') },
      { path: 'advances/capital', name: 'AdvanceCapital', component: () => import('@/views/advance/AdvanceCapital.vue') },
      { path: 'advances/risk', name: 'AdvanceRisk', component: () => import('@/views/advance/AdvanceRisk.vue') },
      { path: 'advances/ledger', name: 'AdvanceLedger', component: () => import('@/views/advance/AdvanceLedger.vue') },
      // 结算管理
      { path: 'settlements', name: 'SettlementList', component: () => import('@/views/settlement/SettlementList.vue') },
      { path: 'settlements/records', name: 'SettlementRecordList', component: () => import('@/views/settlement/SettlementRecordList.vue') },
      { path: 'settlements/reconciliation', name: 'Reconciliation', component: () => import('@/views/settlement/Reconciliation.vue') },
      { path: 'settlements/statistics', name: 'SettlementStatistics', component: () => import('@/views/settlement/SettlementStatistics.vue') },
      // 退税管理
      { path: 'tax-refund/declarations', name: 'TaxRefundList', component: () => import('@/views/tax/TaxRefundList.vue') },
      { path: 'tax-refund/subjects', name: 'TaxSubjectList', component: () => import('@/views/tax/TaxSubjectList.vue') },
      // 物流运输
      { path: 'logistics/entrustments', name: 'LogisticsEntrustList', component: () => import('@/views/logistics/LogisticsEntrustList.vue') },
      { path: 'logistics/bookings', name: 'BookingList', component: () => import('@/views/logistics/BookingList.vue') },
      { path: 'logistics/packing-lists', name: 'PackingListPage', component: () => import('@/views/logistics/PackingListPage.vue') },
      { path: 'logistics/tracking', name: 'TrackingList', component: () => import('@/views/logistics/TrackingList.vue') },
      // 报关报检
      { path: 'customs/entrustments', name: 'CustomsEntrustList', component: () => import('@/views/customs/CustomsEntrustList.vue') },
      { path: 'customs/declarations', name: 'CustomsDeclList', component: () => import('@/views/customs/CustomsDeclList.vue') },
      { path: 'customs/declarations/create', name: 'CustomsDeclCreate', component: () => import('@/views/customs/CustomsDeclForm.vue') },
      { path: 'customs/declarations/:id', name: 'CustomsDeclEdit', component: () => import('@/views/customs/CustomsDeclForm.vue') },
      // 系统管理
      { path: 'users', name: 'UserList', component: () => import('@/views/system/UserList.vue') },
      { path: 'roles', name: 'RoleList', component: () => import('@/views/system/RoleList.vue') },
      { path: 'system/menu-config', name: 'MenuConfig', component: () => import('@/views/system/MenuConfig.vue') },
      { path: 'system-logs', name: 'SystemLogList', component: () => import('@/views/system/SystemLogList.vue') },
      { path: 'dictionary', name: 'DictionaryList', component: () => import('@/views/system/DictionaryList.vue') },
      { path: 'parameters', name: 'ParameterList', component: () => import('@/views/system/ParameterList.vue') },
      { path: 'templates', name: 'TemplateList', component: () => import('@/views/system/TemplateList.vue') },
      { path: 'documents', name: 'DocumentList', component: () => import('@/views/system/DocumentList.vue') },
      { path: 'followups', name: 'FollowupList', component: () => import('@/views/system/FollowupList.vue') },
      { path: 'credit', name: 'CreditList', component: () => import('@/views/system/CreditList.vue') },
      { path: 'evaluations', name: 'EvaluationList', component: () => import('@/views/system/EvaluationList.vue') },
      { path: 'profile', name: 'Profile', component: () => import('@/views/system/Profile.vue') },
    ]
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

router.beforeEach((to, from, next) => {
  const auth = useAuthStore()
  if (to.meta.requiresAuth !== false && !auth.isLoggedIn) {
    next('/login')
  } else if (to.path === '/login' && auth.isLoggedIn) {
    next('/dashboard')
  } else {
    next()
  }
})

export default router
