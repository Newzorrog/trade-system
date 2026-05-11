<template>
  <div class="p-6 space-y-6">
    <h1 class="text-2xl font-bold text-slate-900">审批中心</h1>
    <div class="bg-white p-4 rounded-2xl border border-slate-100 shadow-sm">
      <div class="flex flex-wrap items-center gap-4">
        <div class="relative flex-1 min-w-[200px]">
          <Search class="w-4 h-4 absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" />
          <input v-model="filters.keyword" @input="onSearch" placeholder="搜索审批编号..." class="w-full pl-10 pr-4 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" />
        </div>
        <select v-model="filters.status" @change="fetchList" class="px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm text-slate-600">
          <option value="">全部状态</option>
          <option value="pending">待审批</option>
          <option value="approved">已通过</option>
          <option value="rejected">已驳回</option>
        </select>
      </div>
    </div>
    <div class="bg-white rounded-2xl border border-slate-100 shadow-sm overflow-hidden">
      <table class="w-full">
        <thead class="bg-slate-50"><tr>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">审批编号</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">审批类型</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">申请人</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">提交时间</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">状态</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">操作</th>
        </tr></thead>
        <tbody class="divide-y divide-slate-100">
          <tr v-for="item in list" :key="item.id" class="hover:bg-slate-50 transition-colors">
            <td class="px-6 py-4 text-sm text-slate-900 font-medium">{{ item.approval_no }}</td>
            <td class="px-6 py-4 text-sm text-slate-700">{{ item.type }}</td>
            <td class="px-6 py-4 text-sm text-slate-600">{{ item.applicant }}</td>
            <td class="px-6 py-4 text-sm text-slate-600">{{ item.submit_time }}</td>
            <td class="px-6 py-4"><span :class="statusClass(item.status)" class="inline-flex px-2.5 py-0.5 rounded-full text-xs font-medium">{{ statusText(item.status) }}</span></td>
            <td class="px-6 py-4 text-sm"><div class="flex items-center gap-2">
              <button v-if="item.status === 'pending'" @click="approveItem(item)" class="text-green-600 hover:text-green-800">通过</button>
              <button v-if="item.status === 'pending'" @click="rejectItem(item)" class="text-red-600 hover:text-red-800">驳回</button>
            </div></td>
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
import { Search } from 'lucide-vue-next'
import { approvalApi } from '@/api/modules'

const list = ref([]), total = ref(0), page = ref(1), pageSize = ref(20)
const filters = reactive({ keyword: '', status: '' })
const totalPages = computed(() => Math.ceil(total.value / pageSize.value) || 1)
const statusMap = { pending: { text: '待审批', class: 'bg-amber-100 text-amber-700' }, approved: { text: '已通过', class: 'bg-green-100 text-green-700' }, rejected: { text: '已驳回', class: 'bg-red-100 text-red-700' } }
const statusClass = (s) => statusMap[s]?.class || 'bg-slate-100 text-slate-600'
const statusText = (s) => statusMap[s]?.text || s

let searchTimer = null
const onSearch = () => { clearTimeout(searchTimer); searchTimer = setTimeout(() => { page.value = 1; fetchList() }, 300) }
const fetchList = async () => { try { const res = await approvalApi.getList({ page: page.value, size: pageSize.value, ...filters }); list.value = res.data?.list || []; total.value = res.data?.total || 0 } catch (e) { console.error(e) } }
const changePage = (p) => { if (p < 1 || p > totalPages.value) return; page.value = p; fetchList() }
const approveItem = async (item) => { if (!confirm('确认通过？')) return; try { await approvalApi.approve(item.id); fetchList() } catch (e) { console.error(e) } }
const rejectItem = async (item) => { if (!confirm('确认驳回？')) return; try { await approvalApi.reject(item.id, { reason: '' }); fetchList() } catch (e) { console.error(e) } }
onMounted(() => fetchList())
</script>
