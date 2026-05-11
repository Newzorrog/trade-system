<template>
  <div class="p-6 space-y-6">
    <h1 class="text-2xl font-bold text-slate-900">对账管理</h1>

    <!-- Table -->
    <div class="bg-white rounded-2xl border border-slate-100 shadow-sm overflow-hidden">
      <div class="overflow-x-auto">
        <table class="w-full">
          <thead>
            <tr class="border-b border-slate-100">
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">对账单号</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">客户</th>
              <th class="text-right px-6 py-3 text-xs font-semibold text-slate-500 uppercase">应收金额</th>
              <th class="text-right px-6 py-3 text-xs font-semibold text-slate-500 uppercase">已收金额</th>
              <th class="text-right px-6 py-3 text-xs font-semibold text-slate-500 uppercase">差额</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">对账日期</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">核对状态</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-if="loading"><td colspan="8" class="text-center py-8 text-slate-400">加载中...</td></tr>
            <tr v-else-if="!list.length"><td colspan="8" class="text-center py-8 text-slate-400">暂无数据</td></tr>
            <tr v-for="item in list" :key="item.id" class="border-b border-slate-50 hover:bg-slate-50/50 transition-colors">
              <td class="px-6 py-3 text-sm text-slate-900 font-medium">{{ item.reconNo }}</td>
              <td class="px-6 py-3 text-sm text-slate-600">{{ item.customer }}</td>
              <td class="px-6 py-3 text-sm text-slate-900 text-right">¥{{ item.receivable }}</td>
              <td class="px-6 py-3 text-sm text-emerald-600 text-right">¥{{ item.received }}</td>
              <td class="px-6 py-3 text-sm font-medium text-right" :class="item.diff > 0 ? 'text-red-600' : 'text-slate-600'">¥{{ item.diff }}</td>
              <td class="px-6 py-3 text-sm text-slate-600">{{ item.date }}</td>
              <td class="px-6 py-3">
                <span :class="['rounded-full px-3 py-1 text-xs font-medium', reconClass(item.status)]">{{ reconText(item.status) }}</span>
              </td>
              <td class="px-6 py-3">
                <button v-if="item.status === 'pending'" class="text-indigo-600 hover:text-indigo-800 text-sm">核对</button>
                <button v-else class="text-slate-400 text-sm">查看</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { getList } from '@/api/settlement'

const loading = ref(false)
const list = ref([])

const reconMap = { pending: '待核对', matched: '已对平', unmatched: '有差异' }
const reconStyle = { pending: 'bg-amber-50 text-amber-700', matched: 'bg-emerald-50 text-emerald-700', unmatched: 'bg-red-50 text-red-700' }
function reconText(s) { return reconMap[s] || s }
function reconClass(s) { return reconStyle[s] || 'bg-slate-50 text-slate-700' }

async function fetchData() {
  loading.value = true
  try {
    const res = await getList({ page: 1, size: 100 })
    if (res.code === 200) list.value = res.data?.list || []
  } catch (e) { console.error(e) }
  finally { loading.value = false }
}

onMounted(fetchData)
</script>
