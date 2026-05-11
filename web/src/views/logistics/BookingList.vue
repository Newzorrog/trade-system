<template>
  <div class="p-6 space-y-6">
    <h1 class="text-2xl font-bold text-slate-900">订舱管理</h1>

    <!-- Tabs -->
    <div class="bg-white rounded-2xl border border-slate-100 shadow-sm">
      <div class="flex border-b border-slate-100 overflow-x-auto">
        <button v-for="tab in tabs" :key="tab.key" @click="activeTab = tab.key"
          :class="['px-6 py-3 text-sm font-medium transition-colors relative whitespace-nowrap', activeTab === tab.key ? 'text-indigo-600' : 'text-slate-500 hover:text-slate-700']">
          {{ tab.label }}
          <div v-if="activeTab === tab.key" class="absolute bottom-0 left-0 right-0 h-0.5 bg-indigo-600"></div>
        </button>
      </div>
    </div>

    <!-- Table -->
    <div class="bg-white rounded-2xl border border-slate-100 shadow-sm overflow-hidden">
      <div class="overflow-x-auto">
        <table class="w-full">
          <thead>
            <tr class="border-b border-slate-100">
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">订舱号</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">船名</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">航次</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">ETD</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">ETA</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">状态</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-if="loading"><td colspan="7" class="text-center py-8 text-slate-400">加载中...</td></tr>
            <tr v-else-if="!filteredList.length"><td colspan="7" class="text-center py-8 text-slate-400">暂无数据</td></tr>
            <tr v-for="item in filteredList" :key="item.id" class="border-b border-slate-50 hover:bg-slate-50/50 transition-colors">
              <td class="px-6 py-3 text-sm text-slate-900 font-medium">{{ item.bookingNo }}</td>
              <td class="px-6 py-3 text-sm text-slate-600">{{ item.vessel }}</td>
              <td class="px-6 py-3 text-sm text-slate-600">{{ item.voyage }}</td>
              <td class="px-6 py-3 text-sm text-slate-600">{{ item.etd }}</td>
              <td class="px-6 py-3 text-sm text-slate-600">{{ item.eta }}</td>
              <td class="px-6 py-3">
                <span :class="['rounded-full px-3 py-1 text-xs font-medium', statusClass(item.status)]">{{ statusText(item.status) }}</span>
              </td>
              <td class="px-6 py-3">
                <button class="text-indigo-600 hover:text-indigo-800 text-sm">查看</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { getBookings } from '@/api/logistics'

const loading = ref(false)
const activeTab = ref('all')
const list = ref([])

const tabs = [
  { key: 'all', label: '全部' },
  { key: 'booking', label: '订舱中' },
  { key: 'confirmed', label: '已确认' },
  { key: 'departed', label: '已出发' },
  { key: 'arrived', label: '已到达' },
]

const filteredList = computed(() => {
  if (activeTab.value === 'all') return list.value
  return list.value.filter(i => i.status === activeTab.value)
})

const statusMap = { booking: '订舱中', confirmed: '已确认', departed: '已出发', arrived: '已到达' }
const statusStyle = { booking: 'bg-amber-50 text-amber-700', confirmed: 'bg-blue-50 text-blue-700', departed: 'bg-indigo-50 text-indigo-700', arrived: 'bg-emerald-50 text-emerald-700' }
function statusText(s) { return statusMap[s] || s }
function statusClass(s) { return statusStyle[s] || 'bg-slate-50 text-slate-700' }

async function fetchData() {
  loading.value = true
  try {
    const res = await getBookings({ page: 1, size: 100 })
    if (res.code === 200) list.value = res.data?.list || []
  } catch (e) { console.error(e) }
  finally { loading.value = false }
}

onMounted(fetchData)
</script>
