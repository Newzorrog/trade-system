<template>
  <div class="p-6 space-y-6">
    <div class="flex items-center justify-between">
      <div class="flex items-center gap-3">
        <button @click="$router.back()" class="p-2 rounded-lg hover:bg-slate-100 transition-colors">
          <ArrowLeft class="w-5 h-5 text-slate-600" />
        </button>
        <div>
          <h1 class="text-2xl font-bold text-slate-900">订单详情</h1>
          <p class="text-sm text-slate-500 mt-0.5">{{ order.order_no || '加载中...' }}</p>
        </div>
      </div>
      <div class="flex items-center gap-3">
        <span v-if="order.status" :class="statusClass(order.status)" class="inline-flex px-3 py-1 rounded-full text-sm font-medium">
          {{ statusText(order.status) }}
        </span>
        <router-link v-if="order.contract_id" :to="`/export-sales-contracts/${order.contract_id}`" class="px-4 py-2 rounded-xl border border-slate-200 text-slate-600 hover:bg-slate-50 text-sm flex items-center gap-1">
          <FileText class="w-4 h-4" /> 查看合同
        </router-link>
      </div>
    </div>

    <div v-if="loading" class="flex justify-center py-20">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-indigo-600"></div>
    </div>
    <template v-else>
      <!-- Basic Info -->
      <div class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm">
        <h3 class="text-base font-semibold text-slate-900 mb-4">基本信息</h3>
        <div class="grid grid-cols-1 md:grid-cols-3 gap-y-4 gap-x-8">
          <div><span class="text-sm text-slate-500">订单编号</span><p class="text-sm font-medium text-slate-900 mt-1">{{ order.order_no || '-' }}</p></div>
          <div><span class="text-sm text-slate-500">客户名称</span><p class="text-sm font-medium text-slate-900 mt-1">{{ order.customer_name || '-' }}</p></div>
          <div><span class="text-sm text-slate-500">关联合同</span><p class="text-sm font-medium text-slate-900 mt-1">{{ order.contract_no || '-' }}</p></div>
          <div><span class="text-sm text-slate-500">币种</span><p class="text-sm font-medium text-slate-900 mt-1">{{ order.currency || 'USD' }}</p></div>
          <div><span class="text-sm text-slate-500">贸易条款</span><p class="text-sm font-medium text-slate-900 mt-1">{{ order.trade_terms || '-' }}</p></div>
          <div><span class="text-sm text-slate-500">付款方式</span><p class="text-sm font-medium text-slate-900 mt-1">{{ order.payment_method || '-' }}</p></div>
          <div><span class="text-sm text-slate-500">交货日期</span><p class="text-sm font-medium text-slate-900 mt-1">{{ formatDate(order.delivery_date) }}</p></div>
          <div><span class="text-sm text-slate-500">创建人</span><p class="text-sm font-medium text-slate-900 mt-1">{{ order.created_by || '-' }}</p></div>
          <div><span class="text-sm text-slate-500">创建时间</span><p class="text-sm font-medium text-slate-900 mt-1">{{ formatDate(order.created_at) }}</p></div>
        </div>
      </div>

      <!-- Order Amount -->
      <div class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm">
        <h3 class="text-base font-semibold text-slate-900 mb-4">订单金额</h3>
        <div class="flex items-center gap-8">
          <div class="text-center">
            <p class="text-sm text-slate-500">总金额</p>
            <p class="text-3xl font-bold text-indigo-600 mt-1">{{ formatAmount(order.total_amount) }}</p>
            <p class="text-xs text-slate-400 mt-1">{{ order.currency || 'USD' }}</p>
          </div>
        </div>
      </div>

      <!-- Order Tracking Timeline -->
      <div class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm">
        <h3 class="text-base font-semibold text-slate-900 mb-4">订单跟踪</h3>
        <div class="flex items-center gap-0 w-full mb-6">
          <template v-for="(step, idx) in statusSteps" :key="idx">
            <div class="flex flex-col items-center flex-1">
              <div :class="['w-10 h-10 rounded-full flex items-center justify-center text-sm font-medium border-2', 
                idx <= currentStepIndex ? 'bg-indigo-600 text-white border-indigo-600' : 'bg-white text-slate-400 border-slate-200']">
                <Check v-if="idx < currentStepIndex" class="w-5 h-5" />
                <span v-else>{{ idx + 1 }}</span>
              </div>
              <span class="text-xs mt-2" :class="idx <= currentStepIndex ? 'text-indigo-600 font-medium' : 'text-slate-400'">{{ step }}</span>
            </div>
            <div v-if="idx < statusSteps.length - 1" :class="['flex-1 h-0.5 mb-6', idx < currentStepIndex ? 'bg-indigo-300' : 'bg-slate-200']"></div>
          </template>
        </div>
      </div>

      <!-- Products -->
      <div class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm">
        <h3 class="text-base font-semibold text-slate-900 mb-4">产品明细</h3>
        <table class="w-full">
          <thead class="bg-slate-50">
            <tr>
              <th class="px-4 py-3 text-left text-xs font-medium text-slate-500 uppercase">产品名称</th>
              <th class="px-4 py-3 text-left text-xs font-medium text-slate-500 uppercase">型号</th>
              <th class="px-4 py-3 text-left text-xs font-medium text-slate-500 uppercase">数量</th>
              <th class="px-4 py-3 text-left text-xs font-medium text-slate-500 uppercase">单价</th>
              <th class="px-4 py-3 text-left text-xs font-medium text-slate-500 uppercase">金额</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100">
            <tr v-for="(p, idx) in products" :key="idx" class="hover:bg-slate-50">
              <td class="px-4 py-3 text-sm text-slate-900">{{ p.name || '-' }}</td>
              <td class="px-4 py-3 text-sm text-slate-600">{{ p.model || '-' }}</td>
              <td class="px-4 py-3 text-sm text-slate-600">{{ p.quantity || '-' }}</td>
              <td class="px-4 py-3 text-sm text-slate-600">{{ p.unit_price || '-' }}</td>
              <td class="px-4 py-3 text-sm text-slate-900 font-medium">{{ p.amount || '-' }}</td>
            </tr>
            <tr v-if="products.length === 0"><td colspan="5" class="px-4 py-8 text-center text-slate-400 text-sm">暂无产品明细</td></tr>
          </tbody>
        </table>
      </div>

      <!-- Remark -->
      <div v-if="order.remark" class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm">
        <h3 class="text-base font-semibold text-slate-900 mb-2">备注</h3>
        <p class="text-sm text-slate-600 whitespace-pre-line">{{ order.remark }}</p>
      </div>
    </template>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { ArrowLeft, Check, FileText } from 'lucide-vue-next'
import { orderApi } from '@/api/modules'

const route = useRoute()
const loading = ref(false)
const order = ref({})
const products = ref([])

const statusSteps = ['创建', '确认', '执行', '发货', '完成']
const statusOrder = ['Draft', 'Confirmed', 'Executing', 'Shipped', 'Completed']

const currentStepIndex = computed(() => {
  const idx = statusOrder.indexOf(order.value.status)
  return idx >= 0 ? idx : 0
})

const statusMap = {
  Draft: { text: '草稿', class: 'bg-slate-100 text-slate-700' },
  Pending: { text: '待确认', class: 'bg-amber-100 text-amber-700' },
  Confirmed: { text: '已确认', class: 'bg-blue-100 text-blue-700' },
  Executing: { text: '执行中', class: 'bg-indigo-100 text-indigo-700' },
  InTransit: { text: '运输中', class: 'bg-purple-100 text-purple-700' },
  Shipped: { text: '已发货', class: 'bg-cyan-100 text-cyan-700' },
  Completed: { text: '已完成', class: 'bg-emerald-100 text-emerald-700' },
  Cancelled: { text: '已取消', class: 'bg-red-100 text-red-700' },
}
const statusClass = (s) => statusMap[s]?.class || 'bg-slate-100 text-slate-600'
const statusText = (s) => statusMap[s]?.text || s || '-'

const formatAmount = (val) => {
  if (!val && val !== 0) return '-'
  return Number(val).toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
}

const formatDate = (val) => {
  if (!val) return '-'
  return new Date(val).toLocaleDateString('zh-CN')
}

onMounted(async () => {
  loading.value = true
  try {
    const res = await orderApi.getById(route.params.id)
    order.value = res.data || res || {}
    // Parse products from JSON field
    if (order.value.products && typeof order.value.products === 'string') {
      try { products.value = JSON.parse(order.value.products) } catch { products.value = [] }
    } else if (Array.isArray(order.value.products)) {
      products.value = order.value.products
    }
  } catch (e) {
    console.error('Failed to load order:', e)
  } finally {
    loading.value = false
  }
})
</script>
