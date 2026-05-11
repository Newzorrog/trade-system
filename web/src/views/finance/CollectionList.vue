<template>
  <div class="p-6 space-y-6">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-slate-900">收款管理</h1>
      <button @click="showModal = true" class="bg-indigo-600 text-white rounded-xl px-4 py-2 text-sm font-medium hover:bg-indigo-700 transition-colors shadow-lg shadow-indigo-200">
        + 新建收款
      </button>
    </div>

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
            <option value="pending">待确认</option>
            <option value="confirmed">已确认</option>
            <option value="rejected">已驳回</option>
          </select>
        </div>
        <div>
          <label class="block text-xs text-slate-500 mb-1">客户</label>
          <input v-model="filters.customer" placeholder="搜索客户" class="border border-slate-200 rounded-lg px-3 py-2 text-sm focus:border-blue-500 focus:outline-none min-w-[160px]" />
        </div>
        <div class="flex items-end">
          <button @click="handleSearch" class="bg-indigo-600 text-white rounded-xl px-4 py-2 text-sm font-medium hover:bg-indigo-700 transition-colors">查询</button>
        </div>
      </div>
    </div>

    <!-- Table -->
    <div class="bg-white rounded-2xl border border-slate-100 shadow-sm overflow-hidden">
      <div class="overflow-x-auto">
        <table class="w-full">
          <thead>
            <tr class="border-b border-slate-100">
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">单号</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">订单号</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">客户</th>
              <th class="text-right px-6 py-3 text-xs font-semibold text-slate-500 uppercase">金额</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">币种</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">方式</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">日期</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">状态</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-if="loading"><td colspan="9" class="text-center py-8 text-slate-400">加载中...</td></tr>
            <tr v-else-if="!list.length"><td colspan="9" class="text-center py-8 text-slate-400">暂无数据</td></tr>
            <tr v-for="item in list" :key="item.id" class="border-b border-slate-50 hover:bg-slate-50/50 transition-colors">
              <td class="px-6 py-3 text-sm text-slate-900 font-medium">{{ item.receiptNo }}</td>
              <td class="px-6 py-3 text-sm text-slate-600">{{ item.orderNo }}</td>
              <td class="px-6 py-3 text-sm text-slate-600">{{ item.customer }}</td>
              <td class="px-6 py-3 text-sm text-slate-900 font-medium text-right">¥{{ item.amount }}</td>
              <td class="px-6 py-3 text-sm text-slate-600">{{ item.currency }}</td>
              <td class="px-6 py-3 text-sm text-slate-600">{{ item.method }}</td>
              <td class="px-6 py-3 text-sm text-slate-600">{{ item.date }}</td>
              <td class="px-6 py-3">
                <span :class="['rounded-full px-3 py-1 text-xs font-medium', statusClass(item.status)]">{{ statusText(item.status) }}</span>
              </td>
              <td class="px-6 py-3">
                <div class="flex items-center gap-2">
                  <button class="text-indigo-600 hover:text-indigo-800 text-sm">编辑</button>
                  <button class="text-red-600 hover:text-red-800 text-sm">删除</button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <!-- Pagination -->
      <div class="flex items-center justify-between px-6 py-3 border-t border-slate-100">
        <span class="text-sm text-slate-500">共 {{ total }} 条</span>
        <div class="flex items-center gap-1">
          <button @click="page > 1 && page--" :disabled="page <= 1" class="px-3 py-1 text-sm border border-slate-200 rounded-lg hover:bg-slate-50 disabled:opacity-50">上一页</button>
          <span class="px-3 py-1 text-sm text-slate-600">{{ page }} / {{ totalPages }}</span>
          <button @click="page < totalPages && page++" :disabled="page >= totalPages" class="px-3 py-1 text-sm border border-slate-200 rounded-lg hover:bg-slate-50 disabled:opacity-50">下一页</button>
        </div>
      </div>
    </div>

    <!-- Modal -->
    <div v-if="showModal" class="fixed inset-0 bg-black/50 flex items-center justify-center z-50" @click.self="showModal = false">
      <div class="bg-white rounded-2xl w-full max-w-lg p-6 space-y-4">
        <h3 class="text-lg font-semibold text-slate-900">新建收款</h3>
        <div class="space-y-3">
          <div>
            <label class="block text-sm font-medium text-slate-700 mb-1">订单号</label>
            <input v-model="form.orderNo" class="w-full border border-slate-200 rounded-lg px-4 py-2 text-sm focus:border-blue-500 focus:outline-none" placeholder="请输入订单号" />
          </div>
          <div>
            <label class="block text-sm font-medium text-slate-700 mb-1">客户</label>
            <input v-model="form.customer" class="w-full border border-slate-200 rounded-lg px-4 py-2 text-sm focus:border-blue-500 focus:outline-none" placeholder="请输入客户名称" />
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="block text-sm font-medium text-slate-700 mb-1">金额</label>
              <input v-model="form.amount" type="number" class="w-full border border-slate-200 rounded-lg px-4 py-2 text-sm focus:border-blue-500 focus:outline-none" placeholder="0.00" />
            </div>
            <div>
              <label class="block text-sm font-medium text-slate-700 mb-1">币种</label>
              <select v-model="form.currency" class="w-full border border-slate-200 rounded-lg px-4 py-2 text-sm focus:border-blue-500 focus:outline-none">
                <option value="CNY">CNY</option>
                <option value="USD">USD</option>
                <option value="EUR">EUR</option>
              </select>
            </div>
          </div>
          <div>
            <label class="block text-sm font-medium text-slate-700 mb-1">收款方式</label>
            <select v-model="form.method" class="w-full border border-slate-200 rounded-lg px-4 py-2 text-sm focus:border-blue-500 focus:outline-none">
              <option value="bank_transfer">银行转账</option>
              <option value="cash">现金</option>
              <option value="check">支票</option>
              <option value="other">其他</option>
            </select>
          </div>
          <div>
            <label class="block text-sm font-medium text-slate-700 mb-1">收款日期</label>
            <input v-model="form.date" type="date" class="w-full border border-slate-200 rounded-lg px-4 py-2 text-sm focus:border-blue-500 focus:outline-none" />
          </div>
          <div>
            <label class="block text-sm font-medium text-slate-700 mb-1">备注</label>
            <textarea v-model="form.remark" rows="3" class="w-full border border-slate-200 rounded-lg px-4 py-2 text-sm focus:border-blue-500 focus:outline-none" placeholder="请输入备注"></textarea>
          </div>
        </div>
        <div class="flex justify-end gap-3 pt-2">
          <button @click="showModal = false" class="px-4 py-2 text-sm font-medium text-slate-600 hover:bg-slate-100 rounded-lg transition-colors">取消</button>
          <button @click="handleSubmit" class="px-4 py-2 text-sm font-medium text-white bg-indigo-600 hover:bg-indigo-700 rounded-lg transition-colors shadow-lg shadow-indigo-200">确认保存</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { getCollections, createCollection } from '@/api/finance'

const loading = ref(false)
const showModal = ref(false)
const page = ref(1)
const size = ref(20)
const total = ref(0)
const list = ref([])

const totalPages = computed(() => Math.ceil(total.value / size.value))

const filters = reactive({ startDate: '', endDate: '', status: '', customer: '' })
const form = reactive({ orderNo: '', customer: '', amount: '', currency: 'CNY', method: 'bank_transfer', date: '', remark: '' })

const statusMap = { pending: '待确认', confirmed: '已确认', rejected: '已驳回' }
const statusStyle = { pending: 'bg-amber-50 text-amber-700', confirmed: 'bg-emerald-50 text-emerald-700', rejected: 'bg-red-50 text-red-700' }
function statusText(s) { return statusMap[s] || s }
function statusClass(s) { return statusStyle[s] || 'bg-slate-50 text-slate-700' }

async function fetchData() {
  loading.value = true
  try {
    const res = await getCollections({ page: page.value, size: size.value, ...filters })
    if (res.code === 200) {
      list.value = res.data?.list || []
      total.value = res.data?.total || 0
    }
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
}

function handleSearch() { page.value = 1; fetchData() }

async function handleSubmit() {
  try {
    await createCollection(form)
    showModal.value = false
    fetchData()
  } catch (e) { console.error(e) }
}

onMounted(fetchData)
</script>
