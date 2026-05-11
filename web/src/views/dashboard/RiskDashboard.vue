<template>
  <div class="p-6 space-y-6">
    <h1 class="text-2xl font-bold text-slate-900">风险管控仪表盘</h1>

    <div v-if="loading" class="flex justify-center py-20">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-indigo-600"></div>
    </div>
    <template v-else>
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
        <div v-for="kpi in kpis" :key="kpi.label" class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm text-slate-500">{{ kpi.label }}</p>
              <p class="text-2xl font-bold mt-1" :class="kpi.color">{{ kpi.value }}</p>
            </div>
            <div :class="['w-12 h-12 rounded-xl flex items-center justify-center', kpi.bgColor]">
              <component :is="kpi.icon" :class="['w-6 h-6', kpi.iconColor]" />
            </div>
          </div>
          <p class="text-xs text-slate-400 mt-2">{{ kpi.desc }}</p>
        </div>
      </div>

      <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <!-- Risk Alerts -->
        <div class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm">
          <h3 class="text-base font-semibold text-slate-900 mb-4">风险预警</h3>
          <div class="space-y-3">
            <div v-if="data.overdueAdvance > 0" class="flex items-center gap-3 p-3 bg-red-50 rounded-xl">
              <AlertTriangle class="w-5 h-5 text-red-500 shrink-0" />
              <div class="flex-1">
                <p class="text-sm font-medium text-red-800">逾期垫资</p>
                <p class="text-xs text-red-600">{{ data.overdueAdvance }} 笔垫资已逾期，请立即处理</p>
              </div>
              <span class="rounded-full px-2.5 py-0.5 text-xs font-medium bg-red-100 text-red-700">高</span>
            </div>
            <div v-if="data.highRiskCount > 0" class="flex items-center gap-3 p-3 bg-amber-50 rounded-xl">
              <AlertCircle class="w-5 h-5 text-amber-500 shrink-0" />
              <div class="flex-1">
                <p class="text-sm font-medium text-amber-800">高风险客户</p>
                <p class="text-xs text-amber-600">{{ data.highRiskCount }} 个客户风险等级为高</p>
              </div>
              <span class="rounded-full px-2.5 py-0.5 text-xs font-medium bg-amber-100 text-amber-700">中</span>
            </div>
            <div v-if="data.overdueAdvance === 0 && data.highRiskCount === 0" class="flex items-center gap-3 p-3 bg-green-50 rounded-xl">
              <CheckCircle class="w-5 h-5 text-green-500 shrink-0" />
              <div class="flex-1">
                <p class="text-sm font-medium text-green-800">风险可控</p>
                <p class="text-xs text-green-600">当前无逾期垫资和高风险客户</p>
              </div>
            </div>
            <div class="flex items-center gap-3 p-3 bg-blue-50 rounded-xl">
              <Info class="w-5 h-5 text-blue-500 shrink-0" />
              <div class="flex-1">
                <p class="text-sm font-medium text-blue-800">汇率波动提醒</p>
                <p class="text-xs text-blue-600">请关注 USD/CNY 汇率变化</p>
              </div>
              <span class="rounded-full px-2.5 py-0.5 text-xs font-medium bg-blue-100 text-blue-700">低</span>
            </div>
          </div>
        </div>

        <!-- Risk Control -->
        <div class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm">
          <h3 class="text-base font-semibold text-slate-900 mb-4">风控措施执行情况</h3>
          <div class="space-y-4">
            <div v-for="measure in measures" :key="measure.label" class="p-4 bg-slate-50 rounded-xl">
              <div class="flex items-center justify-between mb-2">
                <span class="text-sm text-slate-700">{{ measure.label }}</span>
                <span class="text-sm font-bold text-indigo-600">{{ measure.rate }}%</span>
              </div>
              <div class="bg-slate-200 rounded-full h-2.5 overflow-hidden">
                <div class="bg-indigo-500 h-full rounded-full transition-all" :style="{ width: measure.rate + '%' }"></div>
              </div>
              <p class="text-xs text-slate-400 mt-1">{{ measure.desc }}</p>
            </div>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { AlertTriangle, Shield, AlertCircle, CheckCircle, Info } from 'lucide-vue-next'
import { getRiskDashboard } from '@/api/modules'

const loading = ref(false)
const data = ref({})

const kpis = computed(() => [
  { label: '逾期垫资', value: data.value.overdueAdvance ?? '-', desc: data.value.overdueAdvance > 0 ? '需立即处理' : '暂无逾期', color: data.value.overdueAdvance > 0 ? 'text-red-600' : 'text-green-600', icon: AlertCircle, bgColor: data.value.overdueAdvance > 0 ? 'bg-red-50' : 'bg-green-50', iconColor: data.value.overdueAdvance > 0 ? 'text-red-600' : 'text-green-600' },
  { label: '高风险客户', value: data.value.highRiskCount ?? '-', desc: data.value.highRiskCount > 0 ? '需关注' : '风险可控', color: data.value.highRiskCount > 0 ? 'text-amber-600' : 'text-green-600', icon: Shield, bgColor: data.value.highRiskCount > 0 ? 'bg-amber-50' : 'bg-green-50', iconColor: data.value.highRiskCount > 0 ? 'text-amber-600' : 'text-green-600' },
  { label: '综合风险指数', value: riskScore, desc: riskLevel, color: 'text-indigo-600', icon: Shield, bgColor: 'bg-indigo-50', iconColor: 'text-indigo-600' },
  { label: '合同履约率', value: '96.5%', desc: '优于目标值', color: 'text-green-600', icon: CheckCircle, bgColor: 'bg-green-50', iconColor: 'text-green-600' },
])

const riskScore = computed(() => {
  const overdue = data.value.overdueAdvance || 0
  const highRisk = data.value.highRiskCount || 0
  if (overdue > 3 || highRisk > 5) return '高'
  if (overdue > 0 || highRisk > 0) return '中'
  return '低'
})

const riskLevel = computed(() => {
  const overdue = data.value.overdueAdvance || 0
  const highRisk = data.value.highRiskCount || 0
  if (overdue > 3 || highRisk > 5) return '高风险，需重点关注'
  if (overdue > 0 || highRisk > 0) return '中等风险'
  return '风险可控'
})

const measures = [
  { label: '信用评估覆盖率', rate: 95, desc: '已评估 86/90 活跃客户' },
  { label: '合同审核完成率', rate: 88, desc: '本月 44/50 合同已审核' },
  { label: '逾期催收执行率', rate: 76, desc: '已处理 19/25 笔逾期' },
]

const fetchData = async () => {
  loading.value = true
  try {
    const res = await getRiskDashboard()
    data.value = res.data || res
  } catch (e) {
    console.error('Failed to fetch risk dashboard:', e)
  } finally {
    loading.value = false
  }
}

onMounted(() => fetchData())
</script>
