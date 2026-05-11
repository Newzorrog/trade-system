<template>
  <div class="p-6 space-y-6">
    <h1 class="text-2xl font-bold text-slate-900">工作台</h1>

    <!-- Stats -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
      <div v-for="stat in stats" :key="stat.label" class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm">
        <div class="flex items-center justify-between">
          <div>
            <p class="text-sm text-slate-500">{{ stat.label }}</p>
            <p class="text-2xl font-bold text-slate-900 mt-1">{{ stat.value }}</p>
          </div>
          <div :class="['w-12 h-12 rounded-xl flex items-center justify-center', stat.bgColor]">
            <component :is="stat.icon" :class="['w-6 h-6', stat.iconColor]" />
          </div>
        </div>
        <p class="text-xs text-slate-400 mt-3">{{ stat.desc }}</p>
      </div>
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
      <!-- Recent orders -->
      <div class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm">
        <div class="flex items-center justify-between mb-4">
          <h3 class="text-base font-semibold text-slate-900">最近订单</h3>
          <router-link to="/orders" class="text-sm text-indigo-600 hover:text-indigo-700">查看全部</router-link>
        </div>
        <div class="space-y-3">
          <div v-if="recentOrders.length === 0" class="py-8 text-center text-slate-400 text-sm">暂无订单数据</div>
          <div v-for="order in recentOrders" :key="order.id" class="flex items-center justify-between py-2 border-b border-slate-50 last:border-0">
            <div>
              <p class="text-sm font-medium text-slate-900">{{ order.order_no }}</p>
              <p class="text-xs text-slate-500">{{ order.customer_name }}</p>
            </div>
            <div class="text-right">
              <p class="text-sm font-medium text-slate-900">{{ formatAmount(order.total_amount) }}</p>
              <span :class="['rounded-full px-2.5 py-0.5 text-xs font-medium', orderStatusClass(order.status)]">{{ orderStatusText(order.status) }}</span>
            </div>
          </div>
        </div>
      </div>

      <!-- Todo / Pending Approvals -->
      <div class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm">
        <div class="flex items-center justify-between mb-4">
          <h3 class="text-base font-semibold text-slate-900">待办事项</h3>
          <router-link to="/approvals" class="text-sm text-indigo-600 hover:text-indigo-700">审批中心</router-link>
        </div>
        <div class="space-y-3">
          <div v-for="todo in todos" :key="todo.id" class="flex items-center gap-3 py-2.5 border-b border-slate-50 last:border-0">
            <div :class="['w-2 h-2 rounded-full shrink-0', todo.color]"></div>
            <span class="text-sm text-slate-700 flex-1">{{ todo.text }}</span>
            <span class="text-xs text-slate-400 whitespace-nowrap">{{ todo.time }}</span>
          </div>
          <div v-if="todos.length === 0" class="py-8 text-center text-slate-400 text-sm">暂无待办事项</div>
        </div>
      </div>
    </div>

    <!-- Quick Actions -->
    <div class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm">
      <h3 class="text-base font-semibold text-slate-900 mb-4">快捷操作</h3>
      <div class="grid grid-cols-2 md:grid-cols-4 lg:grid-cols-6 gap-4">
        <router-link v-for="action in quickActions" :key="action.label" :to="action.path"
          class="flex flex-col items-center gap-2 p-4 rounded-xl hover:bg-slate-50 transition-colors group">
          <div :class="['w-10 h-10 rounded-xl flex items-center justify-center group-hover:scale-110 transition-transform', action.bgColor]">
            <component :is="action.icon" :class="['w-5 h-5', action.iconColor]" />
          </div>
          <span class="text-xs text-slate-600 group-hover:text-indigo-600">{{ action.label }}</span>
        </router-link>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ClipboardList, Users, FileText, Clock, Plus, ShoppingCart, Receipt, Ship, FileCheck, DollarSign, CreditCard, Truck } from 'lucide-vue-next'
import { getDashboardStats } from '@/api/modules'

const loading = ref(false)

const stats = ref([
  { label: '订单数', value: '-', desc: '加载中...', icon: ClipboardList, bgColor: 'bg-blue-50', iconColor: 'text-blue-600' },
  { label: '客户数', value: '-', desc: '加载中...', icon: Users, bgColor: 'bg-emerald-50', iconColor: 'text-emerald-600' },
  { label: '合同数', value: '-', desc: '加载中...', icon: FileText, bgColor: 'bg-amber-50', iconColor: 'text-amber-600' },
  { label: '待审批', value: '-', desc: '加载中...', icon: Clock, bgColor: 'bg-rose-50', iconColor: 'text-rose-600' },
])

const recentOrders = ref([])
const todos = ref([])

const quickActions = [
  { label: '新建合同', path: '/export-sales-contracts/create', icon: Plus, bgColor: 'bg-indigo-50', iconColor: 'text-indigo-600' },
  { label: '订单管理', path: '/orders', icon: ShoppingCart, bgColor: 'bg-blue-50', iconColor: 'text-blue-600' },
  { label: '收款管理', path: '/finance/collections', icon: Receipt, bgColor: 'bg-emerald-50', iconColor: 'text-emerald-600' },
  { label: '物流委托', path: '/logistics/entrustments', icon: Ship, bgColor: 'bg-purple-50', iconColor: 'text-purple-600' },
  { label: '审批中心', path: '/approvals', icon: FileCheck, bgColor: 'bg-amber-50', iconColor: 'text-amber-600' },
  { label: '垫资申请', path: '/advances', icon: CreditCard, bgColor: 'bg-rose-50', iconColor: 'text-rose-600' },
]

const formatAmount = (val) => {
  if (!val) return '-'
  return Number(val).toLocaleString('zh-CN', { style: 'currency', currency: 'CNY' })
}

const orderStatusMap = {
  Draft: { text: '草稿', class: 'bg-slate-100 text-slate-600' },
  Pending: { text: '待确认', class: 'bg-amber-100 text-amber-700' },
  Confirmed: { text: '已确认', class: 'bg-blue-100 text-blue-700' },
  Executing: { text: '执行中', class: 'bg-indigo-100 text-indigo-700' },
  InTransit: { text: '运输中', class: 'bg-purple-100 text-purple-700' },
  Shipped: { text: '已发货', class: 'bg-cyan-100 text-cyan-700' },
  Completed: { text: '已完成', class: 'bg-emerald-100 text-emerald-700' },
  Cancelled: { text: '已取消', class: 'bg-red-100 text-red-700' },
}
const orderStatusClass = (s) => orderStatusMap[s]?.class || 'bg-slate-100 text-slate-600'
const orderStatusText = (s) => orderStatusMap[s]?.text || s || '-'

const fetchDashboard = async () => {
  loading.value = true
  try {
    const res = await getDashboardStats()
    const data = res.data || res
    stats.value = [
      { label: '订单数', value: data.orderCount ?? '-', desc: data.orderCount ? `本月新增` : '暂无数据', icon: ClipboardList, bgColor: 'bg-blue-50', iconColor: 'text-blue-600' },
      { label: '客户数', value: data.customerCount ?? '-', desc: data.customerCount ? `累计客户` : '暂无数据', icon: Users, bgColor: 'bg-emerald-50', iconColor: 'text-emerald-600' },
      { label: '合同数', value: data.contractCount ?? '-', desc: `待审批 ${data.pendingApproval ?? 0} 个`, icon: FileText, bgColor: 'bg-amber-50', iconColor: 'text-amber-600' },
      { label: '待审批', value: data.pendingApproval ?? '-', desc: data.pendingApproval > 0 ? '请及时处理' : '无待审批', icon: Clock, bgColor: 'bg-rose-50', iconColor: 'text-rose-600' },
    ]
    recentOrders.value = (data.recentOrders || []).map(o => ({
      ...o,
      total_amount: o.total_amount || o.totalAmount || 0,
      customer_name: o.customer_name || o.customerName || '-',
      order_no: o.order_no || o.orderNo || '-',
    }))
    // Build todo items from pending data
    const pendingCount = data.pendingApproval || 0
    const todosList = []
    if (pendingCount > 0) todosList.push({ id: 1, text: `${pendingCount} 项审批待处理`, time: '待处理', color: 'bg-red-500' })
    if (data.orderCount > 0) todosList.push({ id: 2, text: `查看 ${data.orderCount} 条订单动态`, time: '今日', color: 'bg-blue-500' })
    if (data.contractCount > 0) todosList.push({ id: 3, text: `${data.contractCount} 份合同跟进中`, time: '本周', color: 'bg-amber-500' })
    if (data.totalAdvance > 0) todosList.push({ id: 4, text: `垫资余额 ¥${Number(data.totalAdvance).toLocaleString()}`, time: '实时', color: 'bg-emerald-500' })
    todos.value = todosList
  } catch (e) {
    console.error('Failed to fetch dashboard stats:', e)
    // Fallback: show placeholder data
    stats.value[0].desc = '无法连接服务端'
    stats.value[1].desc = '无法连接服务端'
    stats.value[2].desc = '无法连接服务端'
    stats.value[3].desc = '无法连接服务端'
  } finally {
    loading.value = false
  }
}

onMounted(() => fetchDashboard())
</script>
