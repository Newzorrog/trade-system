<template>
  <div class="p-6 space-y-6">
    <h1 class="text-2xl font-bold text-slate-900">资金核算仪表盘</h1>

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
        <!-- Cash Flow -->
        <div class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm">
          <h3 class="text-base font-semibold text-slate-900 mb-4">资金流向</h3>
          <div class="space-y-4">
            <div class="flex items-center justify-between p-3 bg-green-50 rounded-xl">
              <div class="flex items-center gap-2">
                <ArrowDownLeft class="w-5 h-5 text-green-600" />
                <span class="text-sm font-medium text-green-800">收款总额</span>
              </div>
              <span class="text-lg font-bold text-green-700">{{ formatAmount(data.totalCollection) }}</span>
            </div>
            <div class="flex items-center justify-between p-3 bg-red-50 rounded-xl">
              <div class="flex items-center gap-2">
                <ArrowUpRight class="w-5 h-5 text-red-600" />
                <span class="text-sm font-medium text-red-800">付款总额</span>
              </div>
              <span class="text-lg font-bold text-red-700">{{ formatAmount(data.totalPayment) }}</span>
            </div>
            <div class="flex items-center justify-between p-3 bg-blue-50 rounded-xl">
              <div class="flex items-center gap-2">
                <Wallet class="w-5 h-5 text-blue-600" />
                <span class="text-sm font-medium text-blue-800">净流入</span>
              </div>
              <span class="text-lg font-bold text-blue-700">{{ formatAmount(netFlow) }}</span>
            </div>
          </div>
        </div>

        <!-- Pending Items -->
        <div class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm">
          <h3 class="text-base font-semibold text-slate-900 mb-4">待处理事项</h3>
          <div class="space-y-3">
            <router-link to="/finance/collections" class="flex items-center justify-between py-3 border-b border-slate-50 last:border-0 hover:bg-slate-50 -mx-2 px-2 rounded-lg transition-colors">
              <div class="flex items-center gap-3">
                <div class="w-2 h-2 rounded-full bg-amber-500"></div>
                <div>
                  <p class="text-sm text-slate-700">待确认收款</p>
                  <p class="text-xs text-slate-400">{{ data.pendingCollection || 0 }} 笔需核实</p>
                </div>
              </div>
              <ChevronRight class="w-4 h-4 text-slate-400" />
            </router-link>
            <router-link to="/finance/payments" class="flex items-center justify-between py-3 border-b border-slate-50 last:border-0 hover:bg-slate-50 -mx-2 px-2 rounded-lg transition-colors">
              <div class="flex items-center gap-3">
                <div class="w-2 h-2 rounded-full bg-red-500"></div>
                <div>
                  <p class="text-sm text-slate-700">待审批付款</p>
                  <p class="text-xs text-slate-400">{{ data.pendingPayment || 0 }} 笔待审批</p>
                </div>
              </div>
              <ChevronRight class="w-4 h-4 text-slate-400" />
            </router-link>
            <router-link to="/finance/invoices" class="flex items-center justify-between py-3 border-b border-slate-50 last:border-0 hover:bg-slate-50 -mx-2 px-2 rounded-lg transition-colors">
              <div class="flex items-center gap-3">
                <div class="w-2 h-2 rounded-full bg-blue-500"></div>
                <div>
                  <p class="text-sm text-slate-700">发票管理</p>
                  <p class="text-xs text-slate-400">已开票 {{ formatAmount(data.totalInvoice) }}</p>
                </div>
              </div>
              <ChevronRight class="w-4 h-4 text-slate-400" />
            </router-link>
            <router-link to="/tax-refund/declarations" class="flex items-center justify-between py-3 hover:bg-slate-50 -mx-2 px-2 rounded-lg transition-colors">
              <div class="flex items-center gap-3">
                <div class="w-2 h-2 rounded-full bg-emerald-500"></div>
                <div>
                  <p class="text-sm text-slate-700">退税申报</p>
                  <p class="text-xs text-slate-400">4 笔待提交</p>
                </div>
              </div>
              <ChevronRight class="w-4 h-4 text-slate-400" />
            </router-link>
          </div>
        </div>
      </div>

      <!-- Reconciliation -->
      <div class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm">
        <h3 class="text-base font-semibold text-slate-900 mb-4">对账核销情况</h3>
        <div class="grid grid-cols-1 md:grid-cols-4 gap-6">
          <div class="text-center p-4 bg-slate-50 rounded-xl">
            <p class="text-sm text-slate-500">已对账</p>
            <p class="text-xl font-bold text-slate-900 mt-1">156笔</p>
            <p class="text-xs text-slate-400 mt-1">金额 ¥3,200万</p>
          </div>
          <div class="text-center p-4 bg-slate-50 rounded-xl">
            <p class="text-sm text-slate-500">待对账</p>
            <p class="text-xl font-bold text-slate-900 mt-1">23笔</p>
            <p class="text-xs text-slate-400 mt-1">金额 ¥580万</p>
          </div>
          <div class="text-center p-4 bg-slate-50 rounded-xl">
            <p class="text-sm text-slate-500">差异项</p>
            <p class="text-xl font-bold text-slate-900 mt-1">5笔</p>
            <p class="text-xs text-slate-400 mt-1">金额 ¥12万</p>
          </div>
          <div class="text-center p-4 bg-slate-50 rounded-xl">
            <p class="text-sm text-slate-500">核销率</p>
            <p class="text-xl font-bold text-indigo-600 mt-1">87%</p>
            <p class="text-xs text-slate-400 mt-1">目标 ≥ 90%</p>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { ArrowDownLeft, ArrowUpRight, Wallet, ChevronRight } from 'lucide-vue-next'
import { getFinanceDashboard } from '@/api/modules'

const loading = ref(false)
const data = ref({})

const netFlow = computed(() => {
  const collection = data.value.totalCollection || 0
  const payment = data.value.totalPayment || 0
  return collection - payment
})

const kpis = computed(() => [
  { label: '收款总额', value: formatAmount(data.value.totalCollection), desc: `${data.value.pendingCollection || 0} 笔待确认` },
  { label: '付款总额', value: formatAmount(data.value.totalPayment), desc: `${data.value.pendingPayment || 0} 笔待审批` },
  { label: '发票总额', value: formatAmount(data.value.totalInvoice), desc: '已开票金额' },
  { label: '净流入', value: formatAmount(netFlow.value), desc: netFlow.value >= 0 ? '资金盈余' : '资金缺口' },
])

const formatAmount = (val) => {
  if (!val && val !== 0) return '-'
  return '¥' + Number(val).toLocaleString('zh-CN')
}

const fetchData = async () => {
  loading.value = true
  try {
    const res = await getFinanceDashboard()
    data.value = res.data || res
  } catch (e) {
    console.error('Failed to fetch finance dashboard:', e)
  } finally {
    loading.value = false
  }
}

onMounted(() => fetchData())
</script>
