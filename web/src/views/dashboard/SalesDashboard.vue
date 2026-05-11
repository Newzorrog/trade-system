<template>
  <div class="p-6 space-y-6">
    <h1 class="text-2xl font-bold text-slate-900">业务仪表盘</h1>

    <div v-if="loading" class="flex justify-center py-20">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-indigo-600"></div>
    </div>
    <template v-else>
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
        <div v-for="kpi in kpis" :key="kpi.label" class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm">
          <p class="text-sm text-slate-500">{{ kpi.label }}</p>
          <p class="text-2xl font-bold text-slate-900 mt-1">{{ kpi.value }}</p>
          <p class="text-xs text-slate-400 mt-2">{{ kpi.desc }}</p>
        </div>
      </div>

      <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <!-- Contract Status -->
        <div class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm">
          <h3 class="text-base font-semibold text-slate-900 mb-4">合同状态概览</h3>
          <div class="space-y-4">
            <div class="flex items-center justify-between p-3 bg-blue-50 rounded-xl">
              <span class="text-sm font-medium text-blue-800">合同总数</span>
              <span class="text-lg font-bold text-blue-700">{{ data.contractCount || 0 }}</span>
            </div>
            <div class="flex items-center justify-between p-3 bg-amber-50 rounded-xl">
              <span class="text-sm font-medium text-amber-800">待审批合同</span>
              <span class="text-lg font-bold text-amber-700">{{ data.pendingContracts || 0 }}</span>
            </div>
            <div class="flex items-center justify-between p-3 bg-indigo-50 rounded-xl">
              <span class="text-sm font-medium text-indigo-800">合同总金额</span>
              <span class="text-lg font-bold text-indigo-700">{{ formatAmount(data.totalAmount) }}</span>
            </div>
            <div class="bg-slate-50 rounded-xl p-4">
              <div class="flex items-center justify-between mb-2">
                <span class="text-sm text-slate-600">审批完成率</span>
                <span class="text-sm font-bold text-indigo-600">{{ approvalRate }}%</span>
              </div>
              <div class="bg-slate-200 rounded-full h-2.5 overflow-hidden">
                <div class="bg-indigo-500 h-full rounded-full" :style="{ width: approvalRate + '%' }"></div>
              </div>
            </div>
          </div>
        </div>

        <!-- Quick Actions -->
        <div class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm">
          <h3 class="text-base font-semibold text-slate-900 mb-4">快捷操作</h3>
          <div class="grid grid-cols-2 gap-3">
            <router-link to="/export-sales-contracts/create" class="flex items-center gap-3 p-3 rounded-xl hover:bg-slate-50 transition-colors border border-slate-100">
              <div class="w-10 h-10 rounded-lg bg-indigo-50 flex items-center justify-center"><FileText class="w-5 h-5 text-indigo-600" /></div>
              <span class="text-sm text-slate-700">新建合同</span>
            </router-link>
            <router-link to="/orders" class="flex items-center gap-3 p-3 rounded-xl hover:bg-slate-50 transition-colors border border-slate-100">
              <div class="w-10 h-10 rounded-lg bg-blue-50 flex items-center justify-center"><ShoppingCart class="w-5 h-5 text-blue-600" /></div>
              <span class="text-sm text-slate-700">订单管理</span>
            </router-link>
            <router-link to="/approvals" class="flex items-center gap-3 p-3 rounded-xl hover:bg-slate-50 transition-colors border border-slate-100">
              <div class="w-10 h-10 rounded-lg bg-amber-50 flex items-center justify-center"><FileCheck class="w-5 h-5 text-amber-600" /></div>
              <span class="text-sm text-slate-700">审批中心</span>
            </router-link>
            <router-link to="/finance/collections" class="flex items-center gap-3 p-3 rounded-xl hover:bg-slate-50 transition-colors border border-slate-100">
              <div class="w-10 h-10 rounded-lg bg-emerald-50 flex items-center justify-center"><DollarSign class="w-5 h-5 text-emerald-600" /></div>
              <span class="text-sm text-slate-700">收款管理</span>
            </router-link>
            <router-link to="/logistics/entrustments" class="flex items-center gap-3 p-3 rounded-xl hover:bg-slate-50 transition-colors border border-slate-100">
              <div class="w-10 h-10 rounded-lg bg-purple-50 flex items-center justify-center"><Ship class="w-5 h-5 text-purple-600" /></div>
              <span class="text-sm text-slate-700">物流委托</span>
            </router-link>
            <router-link to="/customs/declarations" class="flex items-center gap-3 p-3 rounded-xl hover:bg-slate-50 transition-colors border border-slate-100">
              <div class="w-10 h-10 rounded-lg bg-cyan-50 flex items-center justify-center"><FileSpreadsheet class="w-5 h-5 text-cyan-600" /></div>
              <span class="text-sm text-slate-700">报关申报</span>
            </router-link>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { FileText, ShoppingCart, FileCheck, DollarSign, Ship, FileSpreadsheet } from 'lucide-vue-next'
import { getSalesDashboard } from '@/api/modules'

const loading = ref(false)
const data = ref({})

const approvalRate = computed(() => {
  const total = data.value.contractCount || 0
  if (!total) return 0
  const pending = data.value.pendingContracts || 0
  return Math.round(((total - pending) / total) * 100)
})

const kpis = computed(() => [
  { label: '合同总数', value: data.value.contractCount ?? '-', desc: `待审批 ${data.value.pendingContracts ?? 0} 个` },
  { label: '合同总金额', value: formatAmount(data.value.totalAmount), desc: '已审批/执行中合同' },
  { label: '待审批合同', value: data.value.pendingContracts ?? '-', desc: '需及时处理' },
  { label: '审批完成率', value: approvalRate.value + '%', desc: '本月进度' },
])

const formatAmount = (val) => {
  if (!val && val !== 0) return '-'
  return '¥' + Number(val).toLocaleString('zh-CN')
}

const fetchData = async () => {
  loading.value = true
  try {
    const res = await getSalesDashboard()
    data.value = res.data || res
  } catch (e) {
    console.error('Failed to fetch sales dashboard:', e)
  } finally {
    loading.value = false
  }
}

onMounted(() => fetchData())
</script>
