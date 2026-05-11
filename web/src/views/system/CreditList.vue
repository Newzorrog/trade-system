<template>
  <div class="p-6 space-y-6">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-slate-900">信用管理</h1>
      <button @click="openCreateModal" class="px-4 py-2 bg-indigo-600 text-white rounded-xl shadow-sm hover:bg-indigo-700 transition-colors flex items-center gap-2">
        <Plus class="w-4 h-4" /> 新建记录
      </button>
    </div>
    <div class="bg-white rounded-2xl border border-slate-100 shadow-sm overflow-hidden">
      <table class="w-full">
        <thead class="bg-slate-50"><tr>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">客户</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">信用额度</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">已用额度</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">信用等级</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">操作</th>
        </tr></thead>
        <tbody class="divide-y divide-slate-100">
          <tr v-for="item in list" :key="item.id" class="hover:bg-slate-50 transition-colors">
            <td class="px-6 py-4 text-sm text-slate-900 font-medium">{{ item.customer_name }}</td>
            <td class="px-6 py-4 text-sm text-slate-700">{{ item.credit_limit }}</td>
            <td class="px-6 py-4 text-sm text-slate-600">{{ item.used_limit }}</td>
            <td class="px-6 py-4"><span :class="creditClass(item.level)" class="inline-flex px-2.5 py-0.5 rounded-full text-xs font-medium">{{ item.level }}</span></td>
            <td class="px-6 py-4 text-sm"><button @click="editItem(item)" class="text-blue-600 hover:text-blue-800 mr-2">编辑</button><button @click="deleteItem(item)" class="text-red-500 hover:text-red-700">删除</button></td>
          </tr>
          <tr v-if="list.length === 0"><td colspan="5" class="px-6 py-12 text-center text-slate-400">暂无数据</td></tr>
        </tbody>
      </table>
    </div>

    <div v-if="showModal" class="fixed inset-0 z-50 flex items-center justify-center">
      <div class="absolute inset-0 bg-black/50" @click="showModal = false"></div>
      <div class="relative bg-white rounded-2xl shadow-xl w-full max-w-lg max-h-[90vh] overflow-y-auto">
        <div class="p-6 border-b border-slate-100"><h2 class="text-lg font-semibold text-slate-900">{{ isEdit ? '编辑信用' : '新建信用记录' }}</h2></div>
        <div class="p-6 space-y-4">
          <div><label class="block text-sm font-medium text-slate-700 mb-1">客户</label><input v-model="form.customer_name" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" /></div>
          <div><label class="block text-sm font-medium text-slate-700 mb-1">信用额度</label><input v-model="form.credit_limit" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" /></div>
          <div><label class="block text-sm font-medium text-slate-700 mb-1">信用等级</label><select v-model="form.level" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm"><option value="A">A</option><option value="B">B</option><option value="C">C</option><option value="D">D</option></select></div>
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
import { ref, reactive, onMounted } from 'vue'
import { Plus } from 'lucide-vue-next'
import { creditApi } from '@/api/modules'

const list = ref([]), showModal = ref(false), isEdit = ref(false), editId = ref(null)
const form = reactive({ customer_name: '', credit_limit: '', level: 'A' })
const creditClass = (l) => ({ A: 'bg-green-100 text-green-700', B: 'bg-blue-100 text-blue-700', C: 'bg-amber-100 text-amber-700', D: 'bg-red-100 text-red-700' }[l] || 'bg-slate-100 text-slate-600')

const fetchList = async () => { try { const res = await creditApi.getList(); list.value = res.data?.list || [] } catch (e) { console.error(e) } }
const openCreateModal = () => { isEdit.value = false; editId.value = null; Object.assign(form, { customer_name: '', credit_limit: '', level: 'A' }); showModal.value = true }
const editItem = (item) => { isEdit.value = true; editId.value = item.id; Object.assign(form, { ...item }); showModal.value = true }
const submitForm = async () => { try { if (isEdit.value) await creditApi.update(editId.value, form); else await creditApi.create(form); showModal.value = false; fetchList() } catch (e) { console.error(e) } }
onMounted(() => fetchList())
</script>
