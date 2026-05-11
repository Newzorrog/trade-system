<template>
  <div class="p-6 space-y-6">
    <h1 class="text-2xl font-bold text-slate-900">垫资资金管理</h1>

    <!-- Stats -->
    <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
      <div class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm">
        <div class="flex items-center gap-3">
          <div class="w-12 h-12 bg-emerald-50 rounded-xl flex items-center justify-center">
            <Wallet class="w-6 h-6 text-emerald-600" />
          </div>
          <div>
            <p class="text-sm text-slate-500">可用资金</p>
            <p class="text-2xl font-bold text-slate-900">¥580.0万</p>
          </div>
        </div>
      </div>
      <div class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm">
        <div class="flex items-center gap-3">
          <div class="w-12 h-12 bg-blue-50 rounded-xl flex items-center justify-center">
            <ArrowUpRight class="w-6 h-6 text-blue-600" />
          </div>
          <div>
            <p class="text-sm text-slate-500">已放款</p>
            <p class="text-2xl font-bold text-slate-900">¥320.0万</p>
          </div>
        </div>
      </div>
      <div class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm">
        <div class="flex items-center gap-3">
          <div class="w-12 h-12 bg-amber-50 rounded-xl flex items-center justify-center">
            <ArrowDownLeft class="w-6 h-6 text-amber-600" />
          </div>
          <div>
            <p class="text-sm text-slate-500">待回收</p>
            <p class="text-2xl font-bold text-slate-900">¥245.0万</p>
          </div>
        </div>
      </div>
    </div>

    <!-- Capital Flow -->
    <div class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm">
      <h3 class="text-base font-semibold text-slate-900 mb-4">资金流水</h3>
      <div class="overflow-x-auto">
        <table class="w-full">
          <thead>
            <tr class="border-b border-slate-100">
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">时间</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">类型</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">关联单号</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">客户</th>
              <th class="text-right px-6 py-3 text-xs font-semibold text-slate-500 uppercase">金额</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">状态</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="item in flows" :key="item.id" class="border-b border-slate-50 hover:bg-slate-50/50">
              <td class="px-6 py-3 text-sm text-slate-600">{{ item.date }}</td>
              <td class="px-6 py-3">
                <span :class="['rounded-full px-3 py-1 text-xs font-medium', item.type === 'in' ? 'bg-emerald-50 text-emerald-700' : 'bg-red-50 text-red-700']">
                  {{ item.type === 'in' ? '回收' : '放款' }}
                </span>
              </td>
              <td class="px-6 py-3 text-sm text-slate-600">{{ item.refNo }}</td>
              <td class="px-6 py-3 text-sm text-slate-600">{{ item.customer }}</td>
              <td class="px-6 py-3 text-sm font-medium text-right" :class="item.type === 'in' ? 'text-emerald-600' : 'text-red-600'">
                {{ item.type === 'in' ? '+' : '-' }}¥{{ item.amount }}万
              </td>
              <td class="px-6 py-3">
                <span class="rounded-full px-3 py-1 text-xs font-medium bg-emerald-50 text-emerald-700">已完成</span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { Wallet, ArrowUpRight, ArrowDownLeft } from 'lucide-vue-next'

const flows = ref([
  { id: 1, date: '2024-01-15', type: 'out', refNo: 'ADV-2024-001', customer: '上海贸易', amount: '50.0' },
  { id: 2, date: '2024-01-12', type: 'in', refNo: 'ADV-2023-015', customer: '深圳出口', amount: '35.0' },
  { id: 3, date: '2024-01-10', type: 'out', refNo: 'ADV-2024-002', customer: '北京商贸', amount: '80.0' },
  { id: 4, date: '2024-01-08', type: 'in', refNo: 'ADV-2023-012', customer: '广州外贸', amount: '42.0' },
  { id: 5, date: '2024-01-05', type: 'out', refNo: 'ADV-2024-003', customer: '杭州发展', amount: '60.0' },
])
</script>
