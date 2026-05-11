<template>
  <div class="p-6 space-y-6">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-slate-900">垫资申请</h1>
      <button @click="showModal = true" class="bg-indigo-600 text-white rounded-xl px-4 py-2 text-sm font-medium hover:bg-indigo-700 transition-colors shadow-lg shadow-indigo-200">
        + 新建垫资申请
      </button>
    </div>

    <!-- Tabs -->
    <div class="bg-white rounded-2xl border border-slate-100 shadow-sm">
      <div class="flex border-b border-slate-100 overflow-x-auto">
        <button v-for="tab in tabs" :key="tab.key" @click="activeTab = tab.key"
          :class="['px-6 py-3 text-sm font-medium transition-colors relative whitespace-nowrap', activeTab === tab.key ? 'text-indigo-600' : 'text-slate-500 hover:text-slate-700']">
          {{ tab.label }}
          <span v-if="tab.count" class="ml-1 text-xs bg-slate-100 px-1.5 py-0.5 rounded-full">{{ tab.count }}</span>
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
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">申请单号</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">订单号</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">客户</th>
              <th class="text-right px-6 py-3 text-xs font-semibold text-slate-500 uppercase">金额</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">风险等级</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">状态</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-if="loading"><td colspan="7" class="text-center py-8 text-slate-400">加载中...</td></tr>
            <tr v-else-if="!filteredList.length"><td colspan="7" class="text-center py-8 text-slate-400">暂无数据</td></tr>
            <tr v-for="item in filteredList" :key="item.id" class="border-b border-slate-50 hover:bg-slate-50/50 transition-colors">
              <td class="px-6 py-3 text-sm text-slate-900 font-medium">{{ item.applyNo }}</td>
              <td class="px-6 py-3 text-sm text-slate-600">{{ item.orderNo }}</td>
              <td class="px-6 py-3 text-sm text-slate-600">{{ item.customer }}</td>
              <td class="px-6 py-3 text-sm text-slate-900 font-medium text-right">¥{{ item.amount }}</td>
              <td class="px-6 py-3">
                <span :class="['rounded-full px-3 py-1 text-xs font-medium', riskClass(item.riskLevel)]">{{ riskText(item.riskLevel) }}</span>
              </td>
              <td class="px-6 py-3">
                <span :class="['rounded-full px-3 py-1 text-xs font-medium', statusClass(item.status)]">{{ statusText(item.status) }}</span>
              </td>
              <td class="px-6 py-3">
                <div class="flex items-center gap-2">
                  <button v-if="item.status === 'pending'" class="text-emerald-600 hover:text-emerald-800 text-sm">审批</button>
                  <button class="text-indigo-600 hover:text-indigo-800 text-sm">查看</button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <div class="flex items-center justify-between px-6 py-3 border-t border-slate-100">
        <span class="text-sm text-slate-500">共 {{ filteredList.length }} 条</span>
      </div>
    </div>

    <!-- Modal -->
    <div v-if="showModal" class="fixed inset-0 bg-black/50 flex items-center justify-center z-50" @click.self="showModal = false">
      <div class="bg-white rounded-2xl w-full max-w-lg p-6 space-y-4">
        <h3 class="text-lg font-semibold text-slate-900">新建垫资申请</h3>
        <div class="space-y-3">
          <div>
            <label class="block text-sm font-medium text-slate-700 mb-1">订单号</label>
            <input v-model="form.orderNo" class="w-full border border-slate-200 rounded-lg px-4 py-2 text-sm focus:border-blue-500 focus:outline-none" placeholder="请输入关联订单号" />
          </div>
          <div>
            <label class="block text-sm font-medium text-slate-700 mb-1">客户</label>
            <input v-model="form.customer" class="w-full border border-slate-200 rounded-lg px-4 py-2 text-sm focus:border-blue-500 focus:outline-none" placeholder="请输入客户名称" />
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="block text-sm font-medium text-slate-700 mb-1">垫资金额</label>
              <input v-model="form.amount" type="number" class="w-full border border-slate-200 rounded-lg px-4 py-2 text-sm focus:border-blue-500 focus:outline-none" placeholder="0.00" />
            </div>
            <div>
              <label class="block text-sm font-medium text-slate-700 mb-1">利率(%)</label>
              <input v-model="form.rate" type="number" step="0.1" class="w-full border border-slate-200 rounded-lg px-4 py-2 text-sm focus:border-blue-500 focus:outline-none" placeholder="0.0" />
            </div>
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="block text-sm font-medium text-slate-700 mb-1">到期日</label>
              <input v-model="form.dueDate" type="date" class="w-full border border-slate-200 rounded-lg px-4 py-2 text-sm focus:border-blue-500 focus:outline-none" />
            </div>
            <div>
              <label class="block text-sm font-medium text-slate-700 mb-1">风险等级</label>
              <select v-model="form.riskLevel" class="w-full border border-slate-200 rounded-lg px-4 py-2 text-sm focus:border-blue-500 focus:outline-none">
                <option value="low">低风险</option>
                <option value="medium">中风险</option>
                <option value="high">高风险</option>
              </select>
            </div>
          </div>
          <div>
            <label class="block text-sm font-medium text-slate-700 mb-1">备注</label>
            <textarea v-model="form.remark" rows="3" class="w-full border border-slate-200 rounded-lg px-4 py-2 text-sm focus:border-blue-500 focus:outline-none" placeholder="请输入备注"></textarea>
          </div>
        </div>
        <div class="flex justify-end gap-3 pt-2">
          <button @click="showModal = false" class="px-4 py-2 text-sm font-medium text-slate-600 hover:bg-slate-100 rounded-lg transition-colors">取消</button>
          <button @click="handleSubmit" class="px-4 py-2 text-sm font-medium text-white bg-indigo-600 hover:bg-indigo-700 rounded-lg transition-colors shadow-lg shadow-indigo-200">确认提交</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { getList, create } from '@/api/advance'

const loading = ref(false)
const showModal = ref(false)
const activeTab = ref('all')
const list = ref([])

const tabs = [
  { key: 'all', label: '全部', count: 0 },
  { key: 'pending', label: '待审批', count: 0 },
  { key: 'approved', label: '已审批', count: 0 },
  { key: 'rejected', label: '已驳回', count: 0 },
  { key: 'disbursed', label: '已放款', count: 0 },
  { key: 'repaid', label: '已还款', count: 0 },
]

const filteredList = computed(() => {
  if (activeTab.value === 'all') return list.value
  return list.value.filter(i => i.status === activeTab.value)
})

const form = reactive({ orderNo: '', customer: '', amount: '', rate: '', dueDate: '', riskLevel: 'low', remark: '' })

const statusMap = { pending: '待审批', approved: '已审批', rejected: '已驳回', disbursed: '已放款', repaid: '已还款' }
const statusStyle = { pending: 'bg-amber-50 text-amber-700', approved: 'bg-blue-50 text-blue-700', rejected: 'bg-red-50 text-red-700', disbursed: 'bg-emerald-50 text-emerald-700', repaid: 'bg-slate-50 text-slate-700' }
const riskMap = { low: '低风险', medium: '中风险', high: '高风险' }
const riskStyle = { low: 'bg-emerald-50 text-emerald-700', medium: 'bg-amber-50 text-amber-700', high: 'bg-red-50 text-red-700' }

function statusText(s) { return statusMap[s] || s }
function statusClass(s) { return statusStyle[s] || 'bg-slate-50 text-slate-700' }
function riskText(s) { return riskMap[s] || s }
function riskClass(s) { return riskStyle[s] || 'bg-slate-50 text-slate-700' }

async function fetchData() {
  loading.value = true
  try {
    const res = await getList({ page: 1, size: 100 })
    if (res.code === 200) {
      list.value = res.data?.list || []
      tabs[0].count = list.value.length
      tabs.forEach((t, i) => { if (i > 0) t.count = list.value.filter(it => it.status === t.key).length })
    }
  } catch (e) { console.error(e) }
  finally { loading.value = false }
}

async function handleSubmit() {
  try { await create(form); showModal.value = false; fetchData() }
  catch (e) { console.error(e) }
}

onMounted(fetchData)
</script>
