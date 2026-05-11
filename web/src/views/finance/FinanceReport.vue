<template>
  <div class="p-6 space-y-6">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-slate-900">财务报表</h1>
      <button class="bg-indigo-600 text-white rounded-xl px-4 py-2 text-sm font-medium hover:bg-indigo-700 transition-colors shadow-lg shadow-indigo-200">
        导出报表
      </button>
    </div>

    <!-- Summary -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
      <div v-for="item in summary" :key="item.label" class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm">
        <p class="text-sm text-slate-500">{{ item.label }}</p>
        <p class="text-2xl font-bold text-slate-900 mt-1">{{ item.value }}</p>
        <div class="flex items-center mt-2 text-xs">
          <span :class="item.trend > 0 ? 'text-emerald-600' : 'text-red-600'">
            {{ item.trend > 0 ? '↑' : '↓' }} {{ Math.abs(item.trend) }}%
          </span>
          <span class="text-slate-400 ml-1">较上月</span>
        </div>
      </div>
    </div>

    <!-- Monthly Statistics -->
    <div class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm">
      <h3 class="text-base font-semibold text-slate-900 mb-4">月度统计</h3>
      <div class="overflow-x-auto">
        <table class="w-full">
          <thead>
            <tr class="border-b border-slate-100">
              <th class="text-left px-4 py-3 text-xs font-semibold text-slate-500">月份</th>
              <th class="text-right px-4 py-3 text-xs font-semibold text-slate-500">收入</th>
              <th class="text-right px-4 py-3 text-xs font-semibold text-slate-500">支出</th>
              <th class="text-right px-4 py-3 text-xs font-semibold text-slate-500">利润</th>
              <th class="text-right px-4 py-3 text-xs font-semibold text-slate-500">利润率</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="row in monthlyStats" :key="row.month" class="border-b border-slate-50 hover:bg-slate-50/50">
              <td class="px-4 py-3 text-sm text-slate-900 font-medium">{{ row.month }}</td>
              <td class="px-4 py-3 text-sm text-slate-600 text-right">¥{{ row.income }}万</td>
              <td class="px-4 py-3 text-sm text-slate-600 text-right">¥{{ row.expense }}万</td>
              <td class="px-4 py-3 text-sm font-medium text-right" :class="row.profit > 0 ? 'text-emerald-600' : 'text-red-600'">¥{{ row.profit }}万</td>
              <td class="px-4 py-3 text-sm text-right">
                <span :class="row.rate > 20 ? 'text-emerald-600' : row.rate > 10 ? 'text-amber-600' : 'text-red-600'">{{ row.rate }}%</span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Chart -->
    <div class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm">
      <h3 class="text-base font-semibold text-slate-900 mb-4">收支趋势</h3>
      <div class="h-56 flex items-end gap-3">
        <div v-for="(item, idx) in monthlyStats" :key="idx" class="flex-1 flex flex-col items-center gap-1">
          <div class="w-full flex gap-0.5 items-end" style="height: 180px;">
            <div class="flex-1 bg-emerald-400 rounded-t" :style="{ height: (item.income / maxStat) * 160 + 'px' }"></div>
            <div class="flex-1 bg-red-400 rounded-t" :style="{ height: (item.expense / maxStat) * 160 + 'px' }"></div>
          </div>
          <span class="text-xs text-slate-400">{{ item.month }}</span>
        </div>
      </div>
      <div class="flex items-center gap-6 mt-3 justify-center">
        <div class="flex items-center gap-1.5"><div class="w-3 h-3 rounded bg-emerald-400"></div><span class="text-xs text-slate-500">收入</span></div>
        <div class="flex items-center gap-1.5"><div class="w-3 h-3 rounded bg-red-400"></div><span class="text-xs text-slate-500">支出</span></div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'

const summary = ref([
  { label: '本月收入', value: '¥156.8万', trend: 12.5 },
  { label: '本月支出', value: '¥98.5万', trend: 8.3 },
  { label: '本月利润', value: '¥58.3万', trend: 18.2 },
  { label: '利润率', value: '37.2%', trend: 2.1 },
])

const monthlyStats = ref([
  { month: '1月', income: 120, expense: 85, profit: 35, rate: 29.2 },
  { month: '2月', income: 95, expense: 72, profit: 23, rate: 24.2 },
  { month: '3月', income: 130, expense: 98, profit: 32, rate: 24.6 },
  { month: '4月', income: 115, expense: 88, profit: 27, rate: 23.5 },
  { month: '5月', income: 145, expense: 105, profit: 40, rate: 27.6 },
  { month: '6月', income: 160, expense: 120, profit: 40, rate: 25.0 },
])

const maxStat = computed(() => Math.max(...monthlyStats.value.flatMap(d => [d.income, d.expense])))
</script>
