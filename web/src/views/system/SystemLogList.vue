<template>
  <div class="p-6 space-y-6">
    <h1 class="text-2xl font-bold text-slate-900">系统日志</h1>
    <div class="bg-white p-4 rounded-2xl border border-slate-100 shadow-sm">
      <div class="flex flex-wrap items-center gap-4">
        <div class="relative flex-1 min-w-[200px]">
          <Search class="w-4 h-4 absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" />
          <input v-model="keyword" @keyup.enter="fetchList" placeholder="搜索操作内容/用户..." class="w-full pl-10 pr-4 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" />
        </div>
        <select v-model="typeFilter" @change="fetchList" class="px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm">
          <option value="">全部类型</option>
          <option value="login">登录</option>
          <option value="operation">操作</option>
          <option value="error">错误</option>
        </select>
      </div>
    </div>
    <div class="bg-white rounded-2xl border border-slate-100 shadow-sm overflow-hidden">
      <table class="w-full">
        <thead class="bg-slate-50"><tr>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">时间</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">用户</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">类型</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">操作内容</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">IP</th>
        </tr></thead>
        <tbody class="divide-y divide-slate-100">
          <tr v-for="item in list" :key="item.id" class="hover:bg-slate-50 transition-colors">
            <td class="px-6 py-4 text-sm text-slate-600">{{ item.created_at }}</td>
            <td class="px-6 py-4 text-sm text-slate-700">{{ item.username }}</td>
            <td class="px-6 py-4"><span :class="typeClass(item.type)" class="inline-flex px-2.5 py-0.5 rounded-full text-xs font-medium">{{ typeText(item.type) }}</span></td>
            <td class="px-6 py-4 text-sm text-slate-700">{{ item.content || item.action || '-' }}</td>
            <td class="px-6 py-4 text-sm text-slate-400">{{ item.ip }}</td>
          </tr>
          <tr v-if="!loading && list.length === 0"><td colspan="5" class="px-6 py-12 text-center text-slate-400">暂无数据</td></tr>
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
import { ref, onMounted } from 'vue'
import { Search } from 'lucide-vue-next'
import { getSystemLogs } from '@/api/modules'

const loading = ref(false), list = ref([]), total = ref(0), page = ref(1), size = ref(20)
const keyword = ref(''), typeFilter = ref('')
const typeMap = { login: { text: '登录', class: 'bg-blue-100 text-blue-700' }, operation: { text: '操作', class: 'bg-green-100 text-green-700' }, error: { text: '错误', class: 'bg-red-100 text-red-700' } }
const typeClass = (t) => typeMap[t]?.class || 'bg-slate-100 text-slate-600'
const typeText = (t) => typeMap[t]?.text || t

const fetchList = async () => {
  loading.value = true
  try { const res = await getSystemLogs({ page: page.value, size: size.value, keyword: keyword.value, type: typeFilter.value }); list.value = res.data?.list || []; total.value = res.data?.total || 0 } catch (e) { console.error(e) } finally { loading.value = false }
}
onMounted(() => fetchList())
</script>
