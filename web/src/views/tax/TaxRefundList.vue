<template>
  <div class="p-6 space-y-6">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-slate-900">退税申报</h1>
      <button @click="showModal = true" class="bg-indigo-600 text-white rounded-xl px-4 py-2 text-sm font-medium hover:bg-indigo-700 transition-colors shadow-lg shadow-indigo-200">
        + 新建申报
      </button>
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
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">申报单号</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">退税主体</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">关联合同</th>
              <th class="text-right px-6 py-3 text-xs font-semibold text-slate-500 uppercase">退税金额</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">申报日期</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">状态</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-if="loading"><td colspan="7" class="text-center py-8 text-slate-400">加载中...</td></tr>
            <tr v-else-if="!filteredList.length"><td colspan="7" class="text-center py-8 text-slate-400">暂无数据</td></tr>
            <tr v-for="item in filteredList" :key="item.id" class="border-b border-slate-50 hover:bg-slate-50/50 transition-colors">
              <td class="px-6 py-3 text-sm text-slate-900 font-medium">{{ item.declNo }}</td>
              <td class="px-6 py-3 text-sm text-slate-600">{{ item.subject }}</td>
              <td class="px-6 py-3 text-sm text-slate-600">{{ item.contractNo }}</td>
              <td class="px-6 py-3 text-sm text-slate-900 font-medium text-right">¥{{ item.amount }}</td>
              <td class="px-6 py-3 text-sm text-slate-600">{{ item.date }}</td>
              <td class="px-6 py-3">
                <span :class="['rounded-full px-3 py-1 text-xs font-medium', statusClass(item.status)]">{{ statusText(item.status) }}</span>
              </td>
              <td class="px-6 py-3">
                <div class="flex items-center gap-2">
                  <button class="text-indigo-600 hover:text-indigo-800 text-sm">查看</button>
                  <button v-if="item.status === 'declarable'" class="text-emerald-600 hover:text-emerald-800 text-sm">申报</button>
                  <button v-if="item.status === 'under_review'" class="text-amber-600 hover:text-amber-800 text-sm">撤回</button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Modal -->
    <div v-if="showModal" class="fixed inset-0 bg-black/50 flex items-center justify-center z-50" @click.self="showModal = false">
      <div class="bg-white rounded-2xl w-full max-w-lg p-6 space-y-4">
        <h3 class="text-lg font-semibold text-slate-900">新建退税申报</h3>
        <div class="space-y-3">
          <div>
            <label class="block text-sm font-medium text-slate-700 mb-1">退税主体</label>
            <select v-model="form.subject" class="w-full border border-slate-200 rounded-lg px-4 py-2 text-sm focus:border-blue-500 focus:outline-none">
              <option value="">请选择退税主体</option>
              <option value="主体A">主体A</option>
              <option value="主体B">主体B</option>
            </select>
          </div>
          <div>
            <label class="block text-sm font-medium text-slate-700 mb-1">关联合同</label>
            <input v-model="form.contractNo" class="w-full border border-slate-200 rounded-lg px-4 py-2 text-sm focus:border-blue-500 focus:outline-none" placeholder="请输入关联合同号" />
          </div>
          <div>
            <label class="block text-sm font-medium text-slate-700 mb-1">退税金额</label>
            <input v-model="form.amount" type="number" class="w-full border border-slate-200 rounded-lg px-4 py-2 text-sm focus:border-blue-500 focus:outline-none" placeholder="0.00" />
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
import { getDeclarations, createDeclaration } from '@/api/taxRefund'

const loading = ref(false)
const showModal = ref(false)
const activeTab = ref('all')
const list = ref([])

const tabs = [
  { key: 'all', label: '全部' },
  { key: 'declarable', label: '可申报' },
  { key: 'under_review', label: '审核中' },
  { key: 'approved', label: '已通过' },
  { key: 'refunded', label: '已退税' },
  { key: 'rejected', label: '被驳回' },
  { key: 'withdrawn', label: '已撤回' },
]

const filteredList = computed(() => {
  if (activeTab.value === 'all') return list.value
  return list.value.filter(i => i.status === activeTab.value)
})

const form = reactive({ subject: '', contractNo: '', amount: '', remark: '' })

const statusMap = { declarable: '可申报', under_review: '审核中', approved: '已通过', refunded: '已退税', rejected: '被驳回', withdrawn: '已撤回' }
const statusStyle = { declarable: 'bg-blue-50 text-blue-700', under_review: 'bg-amber-50 text-amber-700', approved: 'bg-emerald-50 text-emerald-700', refunded: 'bg-indigo-50 text-indigo-700', rejected: 'bg-red-50 text-red-700', withdrawn: 'bg-slate-50 text-slate-700' }
function statusText(s) { return statusMap[s] || s }
function statusClass(s) { return statusStyle[s] || 'bg-slate-50 text-slate-700' }

async function fetchData() {
  loading.value = true
  try {
    const res = await getDeclarations({ page: 1, size: 100 })
    if (res.code === 200) list.value = res.data?.list || []
  } catch (e) { console.error(e) }
  finally { loading.value = false }
}

async function handleSubmit() {
  try { await createDeclaration(form); showModal.value = false; fetchData() }
  catch (e) { console.error(e) }
}

onMounted(fetchData)
</script>
