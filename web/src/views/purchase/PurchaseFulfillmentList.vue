<template>
  <div class="p-6 space-y-6">
    <h1 class="text-2xl font-bold text-slate-900">采购履约管理</h1>
    <div class="bg-white p-4 rounded-2xl border border-slate-100 shadow-sm">
      <div class="flex flex-wrap items-center gap-4">
        <div class="relative flex-1 min-w-[200px]">
          <Search class="w-4 h-4 absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" />
          <input v-model="filters.keyword" @keyup.enter="fetchList" placeholder="搜索采购单号/供应商..." class="w-full pl-10 pr-4 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" />
        </div>
        <select v-model="filters.status" @change="fetchList" class="px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm">
          <option value="">全部状态</option>
          <option value="on_track">正常</option>
          <option value="delayed">延迟</option>
        </select>
      </div>
    </div>
    <div class="bg-white rounded-2xl border border-slate-100 shadow-sm overflow-hidden">
      <table class="w-full">
        <thead class="bg-slate-50"><tr>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">采购单号</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">供应商</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">产品</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">交货进度</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">状态</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">操作</th>
        </tr></thead>
        <tbody class="divide-y divide-slate-100">
          <tr v-for="item in list" :key="item.id" class="hover:bg-slate-50 transition-colors">
            <td class="px-6 py-4 text-sm text-slate-900 font-medium">{{ item.purchase_no }}</td>
            <td class="px-6 py-4 text-sm text-slate-700">{{ item.supplier_name }}</td>
            <td class="px-6 py-4 text-sm text-slate-600">{{ item.product_name }}</td>
            <td class="px-6 py-4"><div class="flex items-center gap-2"><div class="flex-1 bg-slate-100 rounded-full h-2"><div class="bg-indigo-500 h-full rounded-full" :style="{ width: item.progress + '%' }"></div></div><span class="text-xs text-slate-500">{{ item.progress }}%</span></div></td>
            <td class="px-6 py-4"><span :class="item.status === 'on_track' ? 'bg-green-100 text-green-700' : 'bg-amber-100 text-amber-700'" class="inline-flex px-2.5 py-0.5 rounded-full text-xs font-medium">{{ item.status === 'on_track' ? '正常' : '延迟' }}</span></td>
            <td class="px-6 py-4 text-sm"><button @click="viewDetail(item)" class="text-blue-600 hover:text-blue-800">查看</button></td>
          </tr>
          <tr v-if="!loading && list.length === 0"><td colspan="6" class="px-6 py-12 text-center text-slate-400">暂无数据</td></tr>
        </tbody>
      </table>
      <div class="flex items-center justify-between px-6 py-3 border-t border-slate-100">
        <span class="text-sm text-slate-500">共 {{ total }} 条</span>
        <div class="flex gap-2">
          <button @click="page > 1 && (page--, fetchList())" :disabled="page <= 1" class="px-3 py-1 text-sm rounded-lg border border-slate-200 hover:bg-slate-50 disabled:opacity-50">上一页</button>
          <button @click="page < Math.ceil(total/size) && (page++, fetchList())" :disabled="page >= Math.ceil(total/size)" class="px-3 py-1 text-sm rounded-lg border border-slate-200 hover:bg-slate-50 disabled:opacity-50">下一页</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { Search } from 'lucide-vue-next'
import api from '@/api'

const loading = ref(false), list = ref([]), total = ref(0), page = ref(1), size = ref(20)
const filters = reactive({ keyword: '', status: '' })

const fetchList = async () => {
  loading.value = true
  try { const res = await api.get('/purchase/fulfillment', { params: { page: page.value, size: size.value, ...filters } }); list.value = res.data?.list || []; total.value = res.data?.total || 0 } catch (e) { console.error(e) } finally { loading.value = false }
}
const viewDetail = (item) => { alert(`查看采购履约详情: ${item.purchase_no}`) }
onMounted(() => fetchList())
</script>
