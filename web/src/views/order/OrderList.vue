<template>
  <div class="p-6 space-y-6">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-slate-900">订单管理</h1>
      <button @click="openCreateModal" class="px-4 py-2 bg-indigo-600 text-white rounded-xl shadow-sm hover:bg-indigo-700 transition-colors flex items-center gap-2">
        <Plus class="w-4 h-4" /> 新建订单
      </button>
    </div>
    <div class="bg-white p-4 rounded-2xl border border-slate-100 shadow-sm">
      <div class="flex flex-wrap items-center gap-4">
        <div class="relative flex-1 min-w-[200px]">
          <Search class="w-4 h-4 absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" />
          <input v-model="filters.keyword" @input="onSearch" placeholder="搜索订单编号/客户..." class="w-full pl-10 pr-4 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" />
        </div>
        <select v-model="filters.status" @change="fetchList" class="px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm text-slate-600">
          <option value="">全部状态</option>
          <option value="pending">待确认</option>
          <option value="confirmed">已确认</option>
          <option value="executing">执行中</option>
          <option value="shipped">已发货</option>
          <option value="completed">已完成</option>
          <option value="cancelled">已取消</option>
        </select>
      </div>
    </div>
    <div class="bg-white rounded-2xl border border-slate-100 shadow-sm overflow-hidden">
      <table class="w-full">
        <thead class="bg-slate-50"><tr>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">订单编号</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">客户</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">产品</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">金额</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">交期</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">状态</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">操作</th>
        </tr></thead>
        <tbody class="divide-y divide-slate-100">
          <tr v-for="item in list" :key="item.id" class="hover:bg-slate-50 transition-colors">
            <td class="px-6 py-4 text-sm text-indigo-600 font-medium cursor-pointer" @click="$router.push(`/orders/${item.id}`)">{{ item.order_no }}</td>
            <td class="px-6 py-4 text-sm text-slate-700">{{ item.customer_name }}</td>
            <td class="px-6 py-4 text-sm text-slate-600">{{ item.product_name || '-' }}</td>
            <td class="px-6 py-4 text-sm text-slate-900 font-medium">{{ item.amount }}</td>
            <td class="px-6 py-4 text-sm text-slate-600">{{ item.delivery_date }}</td>
            <td class="px-6 py-4"><span :class="statusClass(item.status)" class="inline-flex px-2.5 py-0.5 rounded-full text-xs font-medium">{{ statusText(item.status) }}</span></td>
            <td class="px-6 py-4 text-sm"><div class="flex items-center gap-2">
              <router-link :to="`/orders/${item.id}`" class="text-indigo-600 hover:text-indigo-800">查看</router-link>
              <button @click="editItem(item)" class="text-blue-600 hover:text-blue-800">编辑</button>
            </div></td>
          </tr>
          <tr v-if="list.length === 0"><td colspan="7" class="px-6 py-12 text-center text-slate-400">暂无数据</td></tr>
        </tbody>
      </table>
    </div>
    <div class="flex justify-between items-center">
      <span class="text-sm text-slate-500">共 {{ total }} 条记录</span>
      <div class="flex items-center gap-2">
        <button @click="changePage(page - 1)" :disabled="page <= 1" class="px-3 py-1.5 rounded-lg border border-slate-200 text-sm hover:bg-slate-50 disabled:opacity-50">上一页</button>
        <span class="px-3 py-1.5 text-sm text-slate-700">{{ page }} / {{ totalPages }}</span>
        <button @click="changePage(page + 1)" :disabled="page >= totalPages" class="px-3 py-1.5 rounded-lg border border-slate-200 text-sm hover:bg-slate-50 disabled:opacity-50">下一页</button>
      </div>
    </div>

    <div v-if="showModal" class="fixed inset-0 z-50 flex items-center justify-center">
      <div class="absolute inset-0 bg-black/50" @click="showModal = false"></div>
      <div class="relative bg-white rounded-2xl shadow-xl w-full max-w-2xl max-h-[90vh] overflow-y-auto">
        <div class="p-6 border-b border-slate-100"><h2 class="text-lg font-semibold text-slate-900">{{ isEdit ? '编辑订单' : '新建订单' }}</h2></div>
        <div class="p-6 space-y-4">
          <div class="grid grid-cols-2 gap-4">
            <div><label class="block text-sm font-medium text-slate-700 mb-1">客户名称 <span class="text-red-500">*</span></label><input v-model="form.customer_name" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" /></div>
            <div><label class="block text-sm font-medium text-slate-700 mb-1">产品名称</label><input v-model="form.product_name" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" /></div>
            <div><label class="block text-sm font-medium text-slate-700 mb-1">数量</label><input v-model="form.quantity" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" /></div>
            <div><label class="block text-sm font-medium text-slate-700 mb-1">金额</label><input v-model="form.amount" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" /></div>
            <div><label class="block text-sm font-medium text-slate-700 mb-1">交货日期</label><input v-model="form.delivery_date" type="date" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" /></div>
          </div>
          <div><label class="block text-sm font-medium text-slate-700 mb-1">备注</label><textarea v-model="form.remark" rows="3" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm"></textarea></div>
        </div>
        <div class="p-6 border-t border-slate-100 flex justify-end gap-3">
          <button @click="showModal = false" class="px-4 py-2 rounded-xl border border-slate-200 text-slate-600 hover:bg-slate-50 text-sm">取消</button>
          <button @click="submitForm" class="px-4 py-2 bg-indigo-600 text-white rounded-xl hover:bg-indigo-700 text-sm">确定</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { Plus, Search } from 'lucide-vue-next'
import { orderApi } from '@/api/modules'

const loading = ref(false), list = ref([]), total = ref(0), page = ref(1), pageSize = ref(20)
const showModal = ref(false), isEdit = ref(false), editId = ref(null)
const filters = reactive({ keyword: '', status: '' })
const form = reactive({ customer_name: '', product_name: '', quantity: '', amount: '', delivery_date: '', remark: '' })
const totalPages = computed(() => Math.ceil(total.value / pageSize.value) || 1)
const statusMap = { pending: { text: '待确认', class: 'bg-amber-100 text-amber-700' }, confirmed: { text: '已确认', class: 'bg-blue-100 text-blue-700' }, executing: { text: '执行中', class: 'bg-indigo-100 text-indigo-700' }, shipped: { text: '已发货', class: 'bg-purple-100 text-purple-700' }, completed: { text: '已完成', class: 'bg-green-100 text-green-700' }, cancelled: { text: '已取消', class: 'bg-slate-100 text-slate-600' } }
const statusClass = (s) => statusMap[s]?.class || 'bg-slate-100 text-slate-600'
const statusText = (s) => statusMap[s]?.text || s

let searchTimer = null
const onSearch = () => { clearTimeout(searchTimer); searchTimer = setTimeout(() => { page.value = 1; fetchList() }, 300) }
const fetchList = async () => { loading.value = true; try { const res = await orderApi.getList({ page: page.value, size: pageSize.value, ...filters }); list.value = res.data?.list || []; total.value = res.data?.total || 0 } catch (e) { console.error(e) } finally { loading.value = false } }
const changePage = (p) => { if (p < 1 || p > totalPages.value) return; page.value = p; fetchList() }
const openCreateModal = () => { isEdit.value = false; editId.value = null; Object.assign(form, { customer_name: '', product_name: '', quantity: '', amount: '', delivery_date: '', remark: '' }); showModal.value = true }
const editItem = (item) => { isEdit.value = true; editId.value = item.id; Object.assign(form, { ...item }); showModal.value = true }
const submitForm = async () => { try { if (isEdit.value) await orderApi.update(editId.value, form); else await orderApi.create(form); showModal.value = false; fetchList() } catch (e) { console.error(e) } }
onMounted(() => fetchList())
</script>
