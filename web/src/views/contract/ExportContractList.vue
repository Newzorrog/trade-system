<template>
  <div class="p-6 space-y-6">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-slate-900">出口销售合同</h1>
      <router-link to="/export-sales-contracts/create" class="px-4 py-2 bg-indigo-600 text-white rounded-xl shadow-sm hover:bg-indigo-700 transition-colors flex items-center gap-2">
        <Plus class="w-4 h-4" /> 新建合同
      </router-link>
    </div>

    <div class="bg-white p-4 rounded-2xl border border-slate-100 shadow-sm">
      <div class="flex flex-wrap items-center gap-4">
        <div class="relative flex-1 min-w-[200px]">
          <Search class="w-4 h-4 absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" />
          <input v-model="filters.keyword" @input="onSearch" placeholder="搜索合同编号/客户名称..." class="w-full pl-10 pr-4 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" />
        </div>
        <select v-model="filters.status" @change="fetchList" class="px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm text-slate-600">
          <option value="">全部状态</option>
          <option value="draft">草稿</option>
          <option value="pending">待审批</option>
          <option value="approved">已审批</option>
          <option value="executing">执行中</option>
          <option value="completed">已完成</option>
          <option value="rejected">已驳回</option>
        </select>
      </div>
    </div>

    <div class="bg-white rounded-2xl border border-slate-100 shadow-sm overflow-hidden">
      <table class="w-full">
        <thead class="bg-slate-50">
          <tr>
            <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase tracking-wider">合同编号</th>
            <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase tracking-wider">客户名称</th>
            <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase tracking-wider">合同金额</th>
            <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase tracking-wider">签约日期</th>
            <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase tracking-wider">状态</th>
            <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase tracking-wider">操作</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-100">
          <tr v-for="item in list" :key="item.id" class="hover:bg-slate-50 transition-colors">
            <td class="px-6 py-4 text-sm text-slate-900 font-medium">{{ item.contract_no }}</td>
            <td class="px-6 py-4 text-sm text-slate-700">{{ item.customer_name }}</td>
            <td class="px-6 py-4 text-sm text-slate-700">{{ item.amount }}</td>
            <td class="px-6 py-4 text-sm text-slate-600">{{ item.sign_date }}</td>
            <td class="px-6 py-4">
              <span :class="statusClass(item.status)" class="inline-flex px-2.5 py-0.5 rounded-full text-xs font-medium">{{ statusText(item.status) }}</span>
            </td>
            <td class="px-6 py-4 text-sm">
              <div class="flex items-center gap-2">
                <router-link :to="`/export-sales-contracts/${item.id}`" class="text-indigo-600 hover:text-indigo-800">查看</router-link>
                <button v-if="item.status === 'draft'" @click="submitContract(item)" class="text-blue-600 hover:text-blue-800">提交审批</button>
                <button v-if="item.status === 'pending'" @click="approveContract(item)" class="text-green-600 hover:text-green-800">审批</button>
              </div>
            </td>
          </tr>
          <tr v-if="list.length === 0"><td colspan="6" class="px-6 py-12 text-center text-slate-400">暂无数据</td></tr>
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
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { Plus, Search } from 'lucide-vue-next'
import { exportContractApi } from '@/api/modules'

const loading = ref(false), list = ref([]), total = ref(0), page = ref(1), pageSize = ref(20)
const filters = reactive({ keyword: '', status: '' })
const totalPages = computed(() => Math.ceil(total.value / pageSize.value) || 1)

const statusMap = {
  draft: { text: '草稿', class: 'bg-slate-100 text-slate-600' },
  pending: { text: '待审批', class: 'bg-amber-100 text-amber-700' },
  approved: { text: '已审批', class: 'bg-green-100 text-green-700' },
  executing: { text: '执行中', class: 'bg-blue-100 text-blue-700' },
  completed: { text: '已完成', class: 'bg-emerald-100 text-emerald-700' },
  rejected: { text: '已驳回', class: 'bg-red-100 text-red-700' },
}
const statusClass = (s) => statusMap[s]?.class || 'bg-slate-100 text-slate-600'
const statusText = (s) => statusMap[s]?.text || s

let searchTimer = null
const onSearch = () => { clearTimeout(searchTimer); searchTimer = setTimeout(() => { page.value = 1; fetchList() }, 300) }

const fetchList = async () => {
  loading.value = true
  try { const res = await exportContractApi.getList({ page: page.value, size: pageSize.value, ...filters }); list.value = res.data?.list || []; total.value = res.data?.total || 0 }
  catch (e) { console.error(e) } finally { loading.value = false }
}
const changePage = (p) => { if (p < 1 || p > totalPages.value) return; page.value = p; fetchList() }

const submitContract = async (item) => {
  if (!confirm('确认提交审批？')) return
  try { await exportContractApi.submit(item.id); fetchList() } catch (e) { console.error(e) }
}
const approveContract = async (item) => {
  if (!confirm('确认审批通过？')) return
  try { await exportContractApi.approve(item.id); fetchList() } catch (e) { console.error(e) }
}

onMounted(() => fetchList())
</script>
