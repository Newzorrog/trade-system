<template>
  <div class="p-6 space-y-6">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-slate-900">报关单</h1>
      <router-link to="/customs/declarations/create" class="bg-indigo-600 text-white rounded-xl px-4 py-2 text-sm font-medium hover:bg-indigo-700 transition-colors shadow-lg shadow-indigo-200">
        + 新建报关单
      </router-link>
    </div>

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
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">报关单号</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">订单号</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">报关类型</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">申报日期</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">状态</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-if="loading"><td colspan="6" class="text-center py-8 text-slate-400">加载中...</td></tr>
            <tr v-else-if="!filteredList.length"><td colspan="6" class="text-center py-8 text-slate-400">暂无数据</td></tr>
            <tr v-for="item in filteredList" :key="item.id" class="border-b border-slate-50 hover:bg-slate-50/50 transition-colors">
              <td class="px-6 py-3 text-sm text-slate-900 font-medium">{{ item.declNo }}</td>
              <td class="px-6 py-3 text-sm text-slate-600">{{ item.orderNo }}</td>
              <td class="px-6 py-3 text-sm text-slate-600">{{ item.type }}</td>
              <td class="px-6 py-3 text-sm text-slate-600">{{ item.date }}</td>
              <td class="px-6 py-3">
                <span :class="['rounded-full px-3 py-1 text-xs font-medium', statusClass(item.status)]">{{ statusText(item.status) }}</span>
              </td>
              <td class="px-6 py-3">
                <div class="flex items-center gap-2">
                  <button @click="viewDetail(item)" class="text-indigo-600 hover:text-indigo-800 text-sm">查看</button>
                  <router-link :to="`/customs/declarations/${item.id}`" class="text-indigo-600 hover:text-indigo-800 text-sm">编辑</router-link>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Detail Modal -->
    <div v-if="showDetail" class="fixed inset-0 bg-black/50 flex items-center justify-center z-50" @click.self="showDetail = false">
      <div class="bg-white rounded-2xl w-full max-w-2xl p-6 space-y-4 max-h-[80vh] overflow-y-auto">
        <div class="flex items-center justify-between">
          <h3 class="text-lg font-semibold text-slate-900">报关单详情</h3>
          <button @click="showDetail = false" class="text-slate-400 hover:text-slate-600">
            <X class="w-5 h-5" />
          </button>
        </div>
        <div v-if="detailItem" class="grid grid-cols-2 gap-4">
          <div><span class="text-sm text-slate-500">报关单号:</span><span class="ml-2 text-sm text-slate-900">{{ detailItem.declNo }}</span></div>
          <div><span class="text-sm text-slate-500">订单号:</span><span class="ml-2 text-sm text-slate-900">{{ detailItem.orderNo }}</span></div>
          <div><span class="text-sm text-slate-500">报关类型:</span><span class="ml-2 text-sm text-slate-900">{{ detailItem.type }}</span></div>
          <div><span class="text-sm text-slate-500">申报日期:</span><span class="ml-2 text-sm text-slate-900">{{ detailItem.date }}</span></div>
          <div><span class="text-sm text-slate-500">状态:</span><span :class="['ml-2 rounded-full px-3 py-1 text-xs font-medium', statusClass(detailItem.status)]">{{ statusText(detailItem.status) }}</span></div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { getDeclarations } from '@/api/customs'
import { X } from 'lucide-vue-next'

const loading = ref(false)
const activeTab = ref('all')
const list = ref([])
const showDetail = ref(false)
const detailItem = ref(null)

const tabs = [
  { key: 'all', label: '全部' },
  { key: 'draft', label: '草稿' },
  { key: 'submitted', label: '已申报' },
  { key: 'cleared', label: '已放行' },
  { key: 'exception', label: '异常' },
]

const filteredList = computed(() => {
  if (activeTab.value === 'all') return list.value
  return list.value.filter(i => i.status === activeTab.value)
})

const statusMap = { draft: '草稿', submitted: '已申报', cleared: '已放行', exception: '异常' }
const statusStyle = { draft: 'bg-slate-50 text-slate-700', submitted: 'bg-blue-50 text-blue-700', cleared: 'bg-emerald-50 text-emerald-700', exception: 'bg-red-50 text-red-700' }
function statusText(s) { return statusMap[s] || s }
function statusClass(s) { return statusStyle[s] || 'bg-slate-50 text-slate-700' }

function viewDetail(item) { detailItem.value = item; showDetail.value = true }

async function fetchData() {
  loading.value = true
  try {
    const res = await getDeclarations({ page: 1, size: 100 })
    if (res.code === 200) list.value = res.data?.list || []
  } catch (e) { console.error(e) }
  finally { loading.value = false }
}

onMounted(fetchData)
</script>
