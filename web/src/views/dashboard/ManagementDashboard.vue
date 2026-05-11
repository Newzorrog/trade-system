<template>
  <div class="p-6 space-y-6">
    <h1 class="text-2xl font-bold text-slate-900">经营决策仪表盘</h1>

    <div v-if="loading" class="flex justify-center py-20">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-indigo-600"></div>
    </div>
    <template v-else>
      <!-- KPI Cards -->
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
        <div v-for="kpi in kpis" :key="kpi.label" class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm text-slate-500">{{ kpi.label }}</p>
              <p class="text-2xl font-bold text-slate-900 mt-1">{{ kpi.value }}</p>
            </div>
            <div :class="['w-12 h-12 rounded-xl flex items-center justify-center', kpi.bgColor]">
              <component :is="kpi.icon" :class="['w-6 h-6', kpi.iconColor]" />
            </div>
          </div>
          <p class="text-xs text-slate-400 mt-3">{{ kpi.desc }}</p>
        </div>
      </div>

      <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <!-- Order Analysis -->
        <div class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm">
          <h3 class="text-base font-semibold text-slate-900 mb-4">订单分析</h3>
          <div class="space-y-4">
            <div class="flex items-center justify-between p-3 bg-blue-50 rounded-xl">
              <span class="text-sm font-medium text-blue-800">总订单数</span>
              <span class="text-lg font-bold text-blue-700">{{ data.totalOrders || 0 }}</span>
            </div>
            <div class="flex items-center justify-between p-3 bg-emerald-50 rounded-xl">
              <span class="text-sm font-medium text-emerald-800">已完成订单</span>
              <span class="text-lg font-bold text-emerald-700">{{ data.completedOrders || 0 }}</span>
            </div>
            <div class="flex items-center justify-between p-3 bg-indigo-50 rounded-xl">
              <span class="text-sm font-medium text-indigo-800">执行中订单</span>
              <span class="text-lg font-bold text-indigo-700">{{ data.executingOrders || 0 }}</span>
            </div>
            <div class="bg-slate-50 rounded-xl p-4">
              <div class="flex items-center justify-between mb-2">
                <span class="text-sm text-slate-600">完成率</span>
                <span class="text-sm font-bold text-indigo-600">{{ completionRate }}%</span>
              </div>
              <div class="bg-slate-200 rounded-full h-2.5 overflow-hidden">
                <div class="bg-indigo-500 h-full rounded-full transition-all" :style="{ width: completionRate + '%' }"></div>
              </div>
            </div>
          </div>
        </div>

        <!-- Financial Overview -->
        <div class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm">
          <h3 class="text-base font-semibold text-slate-900 mb-4">财务概览</h3>
          <div class="space-y-4">
            <div class="flex items-center justify-between p-3 bg-green-50 rounded-xl">
              <div class="flex items-center gap-2">
                <ArrowDownLeft class="w-5 h-5 text-green-600" />
                <span class="text-sm font-medium text-green-800">总营收</span>
              </div>
              <span class="text-lg font-bold text-green-700">{{ formatAmount(data.totalRevenue) }}</span>
            </div>
            <div class="flex items-center justify-between p-3 bg-red-50 rounded-xl">
              <div class="flex items-center gap-2">
                <ArrowUpRight class="w-5 h-5 text-red-600" />
                <span class="text-sm font-medium text-red-800">总成本</span>
              </div>
              <span class="text-lg font-bold text-red-700">{{ formatAmount(data.totalCost) }}</span>
            </div>
            <div class="flex items-center justify-between p-3 bg-indigo-50 rounded-xl">
              <div class="flex items-center gap-2">
                <Wallet class="w-5 h-5 text-indigo-600" />
                <span class="text-sm font-medium text-indigo-800">净利润</span>
              </div>
              <span class="text-lg font-bold text-indigo-700">{{ formatAmount(data.totalProfit) }}</span>
            </div>
            <div class="bg-slate-50 rounded-xl p-4">
              <div class="flex items-center justify-between">
                <span class="text-sm text-slate-600">利润率</span>
                <span class="text-sm font-bold text-indigo-600">{{ profitRate }}%</span>
              </div>
              <div class="bg-slate-200 rounded-full h-2.5 overflow-hidden mt-2">
                <div class="bg-indigo-500 h-full rounded-full" :style="{ width: Math.min(profitRate, 100) + '%' }"></div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Key Metrics -->
      <div class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm">
        <h3 class="text-base font-semibold text-slate-900 mb-4">关键经营指标</h3>
        <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
          <div class="text-center p-4 bg-slate-50 rounded-xl">
            <p class="text-sm text-slate-500">应收账款周转天数</p>
            <p class="text-xl font-bold text-slate-900 mt-1">45天</p>
            <p class="text-xs text-slate-400 mt-1">目标 ≤ 60天</p>
          </div>
          <div class="text-center p-4 bg-slate-50 rounded-xl">
            <p class="text-sm text-slate-500">客户满意度</p>
            <p class="text-xl font-bold text-slate-900 mt-1">92%</p>
            <p class="text-xs text-slate-400 mt-1">较上季度 +2%</p>
          </div>
          <div class="text-center p-4 bg-slate-50 rounded-xl">
            <p class="text-sm text-slate-500">合同履约率</p>
            <p class="text-xl font-bold text-slate-900 mt-1">98.5%</p>
            <p class="text-xs text-slate-400 mt-1">目标 ≥ 95%</p>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { DollarSign, Package, Users, Target, ArrowDownLeft, ArrowUpRight, Wallet } from 'lucide-vue-next'
import { getManagementDashboard } from '@/api/modules'

const loading = ref(false)
const data = ref({})

const completionRate = computed(() => {
  if (!data.value.totalOrders) return 0
  return Math.round((data.value.completedOrders / data.value.totalOrders) * 100)
})

const profitRate = computed(() => {
  if (!data.value.totalRevenue) return 0
  return Math.round((data.value.totalProfit / data.value.totalRevenue) * 100)
})

const kpis = computed(() => [
  { label: '总订单数', value: data.value.totalOrders ?? '-', desc: `已完成 ${data.value.completedOrders ?? 0}`, icon: Package, bgColor: 'bg-blue-50', iconColor: 'text-blue-600' },
  { label: '总营收', value: formatAmount(data.value.totalRevenue), desc: '累计收入', icon: DollarSign, bgColor: 'bg-emerald-50', iconColor: 'text-emerald-600' },
  { label: '净利润', value: formatAmount(data.value.totalProfit), desc: `利润率 ${profitRate.value}%`, icon: Target, bgColor: 'bg-amber-50', iconColor: 'text-amber-600' },
  { label: '执行中', value: data.value.executingOrders ?? '-', desc: '进行中的订单', icon: Users, bgColor: 'bg-purple-50', iconColor: 'text-purple-600' },
])

const formatAmount = (val) => {
  if (!val && val !== 0) return '-'
  return '¥' + Number(val).toLocaleString('zh-CN')
}

const fetchData = async () => {
  loading.value = true
  try {
    const res = await getManagementDashboard()
    data.value = res.data || res
  } catch (e) {
    console.error('Failed to fetch management dashboard:', e)
  } finally {
    loading.value = false
  }
}

onMounted(() => fetchData())
</script>
