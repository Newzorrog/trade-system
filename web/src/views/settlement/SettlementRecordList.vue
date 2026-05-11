<template>
  <div class="p-6 space-y-6">
    <h1 class="text-2xl font-bold text-slate-900">结算单记录</h1>

    <!-- Filters -->
    <div class="bg-white p-4 rounded-2xl border border-slate-100 shadow-sm">
      <div class="flex flex-wrap gap-4">
        <div>
          <label class="block text-xs text-slate-500 mb-1">日期范围</label>
          <div class="flex items-center gap-2">
            <input v-model="filters.startDate" type="date" class="border border-slate-200 rounded-lg px-3 py-2 text-sm focus:border-blue-500 focus:outline-none" />
            <span class="text-slate-400">-</span>
            <input v-model="filters.endDate" type="date" class="border border-slate-200 rounded-lg px-3 py-2 text-sm focus:border-blue-500 focus:outline-none" />
          </div>
        </div>
        <div>
          <label class="block text-xs text-slate-500 mb-1">状态</label>
          <select v-model="filters.status" class="border border-slate-200 rounded-lg px-3 py-2 text-sm focus:border-blue-500 focus:outline-none min-w-[120px]">
            <option value="">全部</option>
            <option value="settled">已结算</option>
            <option value="pending">待结算</option>
          </select>
        </div>
        <div class="flex items-end">
          <button class="bg-indigo-600 text-white rounded-xl px-4 py-2 text-sm font-medium hover:bg-indigo-700 transition-colors">查询</button>
        </div>
      </div>
    </div>

    <!-- Table -->
    <div class="bg-white rounded-2xl border border-slate-100 shadow-sm overflow-hidden">
      <div class="overflow-x-auto">
        <table class="w-full">
          <thead>
            <tr class="border-b border-slate-100">
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">结算单号</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">订单号</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">客户</th>
              <th class="text-right px-6 py-3 text-xs font-semibold text-slate-500 uppercase">结算金额</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">结算方式</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">结算日期</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">状态</th>
            </tr>
          </thead>
          <tbody>
            <tr v-if="loading"><td colspan="7" class="text-center py-8 text-slate-400">加载中...</td></tr>
            <tr v-else-if="!list.length"><td colspan="7" class="text-center py-8 text-slate-400">暂无数据</td></tr>
            <tr v-for="item in list" :key="item.id" class="border-b border-slate-50 hover:bg-slate-50/50 transition-colors">
              <td class="px-6 py-3 text-sm text-slate-900 font-medium">{{ item.settlementNo }}</td>
              <td class="px-6 py-3 text-sm text-slate-600">{{ item.orderNo }}</td>
              <td class="px-6 py-3 text-sm text-slate-600">{{ item.customer }}</td>
              <td class="px-6 py-3 text-sm text-slate-900 font-medium text-right">¥{{ item.amount }}</td>
              <td class="px-6 py-3 text-sm text-slate-600">{{ item.method }}</td>
              <td class="px-6 py-3 text-sm text-slate-600">{{ item.date }}</td>
              <td class="px-6 py-3">
                <span :class="['rounded-full px-3 py-1 text-xs font-medium', statusClass(item.status)]">{{ statusText(item.status) }}</span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { getList } from '@/api/settlement'

const loading = ref(false)
const list = ref([])
const filters = reactive({ startDate: '', endDate: '', status: '' })

const statusMap = { settled: '已结算', pending: '待结算' }
const statusStyle = { settled: 'bg-emerald-50 text-emerald-700', pending: 'bg-amber-50 text-amber-700' }
function statusText(s) { return statusMap[s] || s }
function statusClass(s) { return statusStyle[s] || 'bg-slate-50 text-slate-700' }

async function fetchData() {
  loading.value = true
  try {
    const res = await getList({ page: 1, size: 100, ...filters })
    if (res.code === 200) list.value = res.data?.list || []
  } catch (e) { console.error(e) }
  finally { loading.value = false }
}

onMounted(fetchData)
</script>
