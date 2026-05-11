<template>
  <div class="p-6 space-y-6">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-slate-900">结算统计报表</h1>
      <button class="bg-indigo-600 text-white rounded-xl px-4 py-2 text-sm font-medium hover:bg-indigo-700 transition-colors shadow-lg shadow-indigo-200">导出报表</button>
    </div>

    <!-- Summary -->
    <div class="grid grid-cols-1 md:grid-cols-4 gap-6">
      <div v-for="item in summary" :key="item.label" class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm">
        <p class="text-sm text-slate-500">{{ item.label }}</p>
        <p class="text-2xl font-bold text-slate-900 mt-1">{{ item.value }}</p>
      </div>
    </div>

    <!-- Monthly Chart -->
    <div class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm">
      <h3 class="text-base font-semibold text-slate-900 mb-4">月度结算统计</h3>
      <div class="h-56 flex items-end gap-3">
        <div v-for="(item, idx) in monthlyData" :key="idx" class="flex-1 flex flex-col items-center gap-1">
          <span class="text-xs text-slate-500">{{ item.amount }}万</span>
          <div class="w-full bg-indigo-500 rounded-t-lg transition-all" :style="{ height: (item.amount / maxMonthly) * 180 + 'px' }"></div>
          <span class="text-xs text-slate-400">{{ item.month }}</span>
        </div>
      </div>
    </div>

    <!-- Detail Table -->
    <div class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm">
      <h3 class="text-base font-semibold text-slate-900 mb-4">结算明细</h3>
      <div class="overflow-x-auto">
        <table class="w-full">
          <thead>
            <tr class="border-b border-slate-100">
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">月份</th>
              <th class="text-right px-6 py-3 text-xs font-semibold text-slate-500 uppercase">结算笔数</th>
              <th class="text-right px-6 py-3 text-xs font-semibold text-slate-500 uppercase">结算金额</th>
              <th class="text-right px-6 py-3 text-xs font-semibold text-slate-500 uppercase">手续费</th>
              <th class="text-right px-6 py-3 text-xs font-semibold text-slate-500 uppercase">净额</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="item in monthlyData" :key="item.month" class="border-b border-slate-50 hover:bg-slate-50/50">
              <td class="px-6 py-3 text-sm text-slate-900 font-medium">{{ item.month }}</td>
              <td class="px-6 py-3 text-sm text-slate-600 text-right">{{ item.count }}</td>
              <td class="px-6 py-3 text-sm text-slate-900 text-right">¥{{ item.amount }}万</td>
              <td class="px-6 py-3 text-sm text-red-600 text-right">¥{{ item.fee }}万</td>
              <td class="px-6 py-3 text-sm font-medium text-emerald-600 text-right">¥{{ (item.amount - item.fee).toFixed(1) }}万</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'

const summary = ref([
  { label: '总结算额', value: '¥856.0万' },
  { label: '已结算', value: '¥720.0万' },
  { label: '待结算', value: '¥136.0万' },
  { label: '结算笔数', value: '168' },
])

const monthlyData = ref([
  { month: '1月', count: 25, amount: 120, fee: 1.2 },
  { month: '2月', count: 18, amount: 95, fee: 1.0 },
  { month: '3月', count: 30, amount: 156, fee: 1.6 },
  { month: '4月', count: 22, amount: 134, fee: 1.3 },
  { month: '5月', count: 35, amount: 178, fee: 1.8 },
  { month: '6月', count: 38, amount: 173, fee: 1.7 },
])

const maxMonthly = computed(() => Math.max(...monthlyData.value.map(d => d.amount)))
</script>
