<template>
  <aside
    :class="[
      'h-screen bg-white border-r border-slate-100 flex flex-col transition-all duration-300 shrink-0',
      collapsed ? 'w-16' : 'w-60'
    ]"
  >
    <!-- Logo -->
    <div class="h-16 flex items-center px-4 border-b border-slate-100">
      <div class="flex items-center gap-2 overflow-hidden">
        <div class="w-8 h-8 bg-indigo-600 rounded-lg flex items-center justify-center shrink-0">
          <Globe class="w-5 h-5 text-white" />
        </div>
        <span v-if="!collapsed" class="text-sm font-bold text-slate-900 whitespace-nowrap">贸易管理系统</span>
      </div>
    </div>

    <!-- Menu -->
    <nav class="flex-1 overflow-y-auto py-4">
      <template v-for="item in menuItems" :key="item.id">
        <!-- Has children -->
        <div v-if="item.children" class="mb-1">
          <div
            class="flex items-center px-4 py-2 text-xs font-semibold text-slate-400 uppercase tracking-wider cursor-pointer hover:text-slate-600"
            @click="toggleGroup(item.id)"
          >
            <component :is="item.icon" v-if="item.icon" class="w-4 h-4 mr-3 shrink-0" />
            <span v-if="!collapsed">{{ item.label }}</span>
            <ChevronDown
              v-if="!collapsed"
              :class="['w-4 h-4 ml-auto transition-transform', openGroups[item.id] ? 'rotate-180' : '']"
            />
          </div>
          <div v-show="openGroups[item.id] && !collapsed" class="mt-1">
            <router-link
              v-for="child in item.children"
              :key="child.id"
              :to="child.path"
              class="flex items-center pl-11 pr-4 py-2 text-sm text-slate-600 hover:bg-slate-50 hover:text-indigo-600 transition-colors relative"
              active-class="text-indigo-600 bg-indigo-50 font-medium"
            >
              <div class="absolute left-0 top-1/2 -translate-y-1/2 w-0.5 h-5 bg-indigo-600 rounded-r opacity-0"
                :class="{ 'opacity-100': $route.path === child.path }"
              />
              {{ child.label }}
            </router-link>
          </div>
        </div>
        <!-- No children -->
        <router-link
          v-else
          :to="item.path"
          class="flex items-center px-4 py-2.5 text-sm text-slate-600 hover:bg-slate-50 hover:text-indigo-600 transition-colors relative"
          active-class="text-indigo-600 bg-indigo-50 font-medium"
        >
          <div class="absolute left-0 top-1/2 -translate-y-1/2 w-0.5 h-5 bg-indigo-600 rounded-r opacity-0"
            :class="{ 'opacity-100': $route.path === item.path }"
          />
          <component :is="item.icon" v-if="item.icon" class="w-5 h-5 mr-3 shrink-0" />
          <span v-if="!collapsed">{{ item.label }}</span>
        </router-link>
      </template>
    </nav>

    <!-- Collapse toggle -->
    <div class="p-3 border-t border-slate-100">
      <button
        @click="appStore.toggleSidebar()"
        class="w-full flex items-center justify-center p-2 text-slate-400 hover:text-slate-600 hover:bg-slate-50 rounded-lg transition-colors"
      >
        <PanelLeftClose v-if="!collapsed" class="w-5 h-5" />
        <PanelLeftOpen v-else class="w-5 h-5" />
      </button>
    </div>
  </aside>
</template>

<script setup>
import { computed, reactive } from 'vue'
import { useAppStore } from '@/stores/app'
import {
  Globe, LayoutDashboard, BarChart3, ShieldAlert, Wallet, Users, Building2,
  Truck, Package, FileText, ShoppingCart, ClipboardList, Receipt, DollarSign,
  CreditCard, FileSpreadsheet, ArrowRightLeft, Ship, Container,
  FileCheck, Settings, BookOpen, ScrollText, Star, HeartHandshake, UserCheck,
  ChevronDown, PanelLeftClose, PanelLeftOpen
} from 'lucide-vue-next'

const appStore = useAppStore()
const collapsed = computed(() => appStore.sidebarCollapsed)

const openGroups = reactive({
  dashboards: true,
  customers: true,
  contracts: true,
  purchase: true,
  finance: true,
  advance: true,
  settlement: true,
  tax: true,
  logistics: true,
  customs: true,
  system: true,
})

function toggleGroup(id) {
  openGroups[id] = !openGroups[id]
}

const menuItems = [
  { id: 'dashboard', label: '工作台', icon: LayoutDashboard, path: '/dashboard' },
  {
    id: 'dashboards', label: '数据仪表盘', icon: BarChart3,
    children: [
      { id: 'dashboards-management', label: '经营决策仪表盘', path: '/dashboards/management' },
      { id: 'dashboards-sales', label: '业务仪表盘', path: '/dashboards/sales' },
      { id: 'dashboards-risk', label: '风险管控仪表盘', path: '/dashboards/risk' },
      { id: 'dashboards-finance', label: '资金核算仪表盘', path: '/dashboards/finance' },
    ]
  },
  {
    id: 'customers', label: '客户管理', icon: Users,
    children: [
      { id: 'customer-list', label: '客户列表', path: '/customers' },
      { id: 'overseas-customers', label: '海外客户', path: '/overseas-customers' },
      { id: 'suppliers', label: '国内供应商', path: '/domestic-suppliers' },
      { id: 'factories', label: '工厂管理', path: '/factories' },
      { id: 'agency-management', label: '代理管理', path: '/agency-management' },
      { id: 'merchant-management', label: '商户管理', path: '/merchant-management' },
      { id: 'freight-forwarder', label: '货代管理', path: '/freight-forwarder-management' },
      { id: 'products', label: '产品管理', path: '/products' },
    ]
  },
  {
    id: 'contracts', label: '合同管理', icon: FileText,
    children: [
      { id: 'export-contracts', label: '出口销售合同', path: '/export-sales-contracts' },
      { id: 'agency-agreements', label: '代理出口服务协议', path: '/agency-export-agreements' },
      { id: 'purchase-contracts', label: '国内采购合同', path: '/purchase-contracts' },
      { id: 'freight-agreements', label: '货代服务协议', path: '/freight-forwarder-agreements' },
    ]
  },
  {
    id: 'purchase', label: '采购管理', icon: ShoppingCart,
    children: [
      { id: 'purchase-applications', label: '采购申请', path: '/purchase/applications' },
      { id: 'purchase-fulfillment', label: '采购履约管理', path: '/purchase/fulfillment' },
    ]
  },
  { id: 'orders', label: '订单管理', icon: ClipboardList, path: '/orders' },
  { id: 'approvals', label: '审批中心', icon: FileCheck, path: '/approvals' },
  {
    id: 'finance', label: '财务管理', icon: DollarSign,
    children: [
      { id: 'finance-collections', label: '收款管理', path: '/finance/collections' },
      { id: 'finance-payments', label: '付款管理', path: '/finance/payments' },
      { id: 'finance-invoices', label: '发票管理', path: '/finance/invoices' },
      { id: 'finance-reports', label: '财务报表', path: '/finance/reports' },
    ]
  },
  {
    id: 'advance', label: '垫资管理', icon: CreditCard,
    children: [
      { id: 'advance-application', label: '垫资申请', path: '/advances' },
      { id: 'advance-capital', label: '垫资资金管理', path: '/advances/capital' },
      { id: 'advance-risk', label: '风险监控', path: '/advances/risk' },
      { id: 'advance-ledger', label: '垫资台账', path: '/advances/ledger' },
    ]
  },
  {
    id: 'settlement', label: '结算管理', icon: ArrowRightLeft,
    children: [
      { id: 'settlement-application', label: '结算申请', path: '/settlements' },
      { id: 'settlement-records', label: '结算单记录', path: '/settlements/records' },
      { id: 'settlement-reconciliation', label: '对账管理', path: '/settlements/reconciliation' },
      { id: 'settlement-statistics', label: '结算统计报表', path: '/settlements/statistics' },
    ]
  },
  {
    id: 'tax', label: '退税管理', icon: Receipt,
    children: [
      { id: 'tax-declaration', label: '退税申报', path: '/tax-refund/declarations' },
      { id: 'tax-subject', label: '退税主体管理', path: '/tax-refund/subjects' },
    ]
  },
  {
    id: 'logistics', label: '物流运输', icon: Truck,
    children: [
      { id: 'logistics-entrustments', label: '物流委托', path: '/logistics/entrustments' },
      { id: 'logistics-bookings', label: '订舱管理', path: '/logistics/bookings' },
      { id: 'logistics-packing', label: '装箱单管理', path: '/logistics/packing-lists' },
      { id: 'logistics-tracking', label: '物流跟踪', path: '/logistics/tracking' },
    ]
  },
  {
    id: 'customs', label: '报关报检', icon: FileSpreadsheet,
    children: [
      { id: 'customs-entrustments', label: '报关委托', path: '/customs/entrustments' },
      { id: 'customs-declarations', label: '报关单', path: '/customs/declarations' },
    ]
  },
  {
    id: 'system', label: '系统管理', icon: Settings,
    children: [
      { id: 'users', label: '用户管理', path: '/users' },
      { id: 'roles', label: '角色管理', path: '/roles' },
      { id: 'menu-config', label: '菜单配置', path: '/system/menu-config' },
      { id: 'system-logs', label: '系统日志', path: '/system-logs' },
      { id: 'dictionary', label: '数据字典', path: '/dictionary' },
      { id: 'parameters', label: '系统参数', path: '/parameters' },
      { id: 'templates', label: '模板管理', path: '/templates' },
      { id: 'documents', label: '文档管理', path: '/documents' },
      { id: 'followups', label: '跟进记录', path: '/followups' },
      { id: 'credit', label: '信用管理', path: '/credit' },
      { id: 'evaluations', label: '评价管理', path: '/evaluations' },
    ]
  },
]
</script>
