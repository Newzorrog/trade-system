<template>
  <div class="p-6 space-y-6">
    <h1 class="text-2xl font-bold text-slate-900">垫资台账</h1>

    <!-- Table -->
    <div class="bg-white rounded-2xl border border-slate-100 shadow-sm overflow-hidden">
      <div class="overflow-x-auto">
        <table class="w-full">
          <thead>
            <tr class="border-b border-slate-100">
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">单号</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">客户</th>
              <th class="text-right px-6 py-3 text-xs font-semibold text-slate-500 uppercase">垫资金额</th>
              <th class="text-right px-6 py-3 text-xs font-semibold text-slate-500 uppercase">已还</th>
              <th class="text-right px-6 py-3 text-xs font-semibold text-slate-500 uppercase">利息</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">状态</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">到期日</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="item in list" :key="item.id" class="border-b border-slate-50 hover:bg-slate-50/50 transition-colors">
              <td class="px-6 py-3 text-sm text-slate-900 font-medium">{{ item.applyNo }}</td>
              <td class="px-6 py-3 text-sm text-slate-600">{{ item.customer }}</td>
              <td class="px-6 py-3 text-sm text-slate-900 font-medium text-right">¥{{ item.amount }}万</td>
              <td class="px-6 py-3 text-sm text-emerald-600 text-right">¥{{ item.repaid }}万</td>
              <td class="px-6 py-3 text-sm text-amber-600 text-right">¥{{ item.interest }}万</td>
              <td class="px-6 py-3">
                <span :class="['rounded-full px-3 py-1 text-xs font-medium', statusClass(item.status)]">{{ statusText(item.status) }}</span>
              </td>
              <td class="px-6 py-3 text-sm text-slate-600">{{ item.dueDate }}</td>
            </tr>
            <!-- Summary -->
            <tr class="bg-slate-50 font-semibold">
              <td class="px-6 py-3 text-sm text-slate-900">合计</td>
              <td class="px-6 py-3"></td>
              <td class="px-6 py-3 text-sm text-slate-900 text-right">¥{{ totalAmount }}万</td>
              <td class="px-6 py-3 text-sm text-emerald-600 text-right">¥{{ totalRepaid }}万</td>
              <td class="px-6 py-3 text-sm text-amber-600 text-right">¥{{ totalInterest }}万</td>
              <td colspan="2"></td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { getLedger } from '@/api/advance'

const list = ref([])

const statusMap = { outstanding: '未还款', partial: '部分还款', repaid: '已还清', overdue: '已逾期' }
const statusStyle = { outstanding: 'bg-blue-50 text-blue-700', partial: 'bg-amber-50 text-amber-700', repaid: 'bg-emerald-50 text-emerald-700', overdue: 'bg-red-50 text-red-700' }
function statusText(s) { return statusMap[s] || s }
function statusClass(s) { return statusStyle[s] || 'bg-slate-50 text-slate-700' }

const totalAmount = computed(() => list.value.reduce((s, i) => s + Number(i.amount), 0).toFixed(1))
const totalRepaid = computed(() => list.value.reduce((s, i) => s + Number(i.repaid), 0).toFixed(1))
const totalInterest = computed(() => list.value.reduce((s, i) => s + Number(i.interest), 0).toFixed(1))

async function fetchData() {
  try {
    const res = await getLedger({ page: 1, size: 100 })
    if (res.code === 200) list.value = res.data?.list || []
  } catch (e) { console.error(e) }
}

onMounted(fetchData)
</script>
