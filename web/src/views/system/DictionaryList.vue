<template>
  <div class="p-6 space-y-6">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-slate-900">数据字典</h1>
      <button @click="openCreateModal" class="px-4 py-2 bg-indigo-600 text-white rounded-xl shadow-sm hover:bg-indigo-700 transition-colors flex items-center gap-2">
        <Plus class="w-4 h-4" /> 新建字典
      </button>
    </div>
    <div class="bg-white p-4 rounded-2xl border border-slate-100 shadow-sm">
      <div class="flex flex-wrap items-center gap-4">
        <input v-model="keyword" @keyup.enter="fetchList" placeholder="搜索字典编码/名称..." class="px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" />
      </div>
    </div>
    <div class="bg-white rounded-2xl border border-slate-100 shadow-sm overflow-hidden">
      <table class="w-full">
        <thead class="bg-slate-50"><tr>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">字典编码</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">字典名称</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">字典值</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">操作</th>
        </tr></thead>
        <tbody class="divide-y divide-slate-100">
          <tr v-for="item in list" :key="item.id" class="hover:bg-slate-50 transition-colors">
            <td class="px-6 py-4 text-sm text-slate-900 font-medium">{{ item.code }}</td>
            <td class="px-6 py-4 text-sm text-slate-700">{{ item.name }}</td>
            <td class="px-6 py-4 text-sm text-slate-600">{{ item.value }}</td>
            <td class="px-6 py-4 text-sm"><div class="flex items-center gap-2">
              <button @click="editItem(item)" class="text-blue-600 hover:text-blue-800">编辑</button>
              <button @click="deleteItem(item)" class="text-red-600 hover:text-red-800">删除</button>
            </div></td>
          </tr>
          <tr v-if="list.length === 0"><td colspan="4" class="px-6 py-12 text-center text-slate-400">暂无数据</td></tr>
        </tbody>
      </table>
    </div>

    <div v-if="showModal" class="fixed inset-0 z-50 flex items-center justify-center">
      <div class="absolute inset-0 bg-black/50" @click="showModal = false"></div>
      <div class="relative bg-white rounded-2xl shadow-xl w-full max-w-lg max-h-[90vh] overflow-y-auto">
        <div class="p-6 border-b border-slate-100"><h2 class="text-lg font-semibold text-slate-900">{{ isEdit ? '编辑字典' : '新建字典' }}</h2></div>
        <div class="p-6 space-y-4">
          <div><label class="block text-sm font-medium text-slate-700 mb-1">字典编码</label><input v-model="form.code" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" /></div>
          <div><label class="block text-sm font-medium text-slate-700 mb-1">字典名称</label><input v-model="form.name" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" /></div>
          <div><label class="block text-sm font-medium text-slate-700 mb-1">字典值</label><textarea v-model="form.value" rows="3" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" placeholder="JSON格式或逗号分隔"></textarea></div>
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
import { dictionaryApi } from '@/api/modules'

const list = ref([]), showModal = ref(false), isEdit = ref(false), editId = ref(null), keyword = ref(''), total = ref(0), page = ref(1), size = ref(20)
const form = reactive({ code: '', name: '', value: '' })

const fetchList = async () => { try { const res = await dictionaryApi.getList({ page: page.value, size: size.value, keyword: keyword.value }); list.value = res.data?.list || []; total.value = res.data?.total || 0 } catch (e) { console.error(e) } }
const openCreateModal = () => { isEdit.value = false; editId.value = null; Object.assign(form, { code: '', name: '', value: '' }); showModal.value = true }
const editItem = (item) => { isEdit.value = true; editId.value = item.id; Object.assign(form, { ...item }); showModal.value = true }
const deleteItem = async (item) => { if (!confirm('确认删除？')) return; try { await dictionaryApi.remove(item.id); fetchList() } catch (e) { console.error(e) } }
const submitForm = async () => { try { if (isEdit.value) await dictionaryApi.update(editId.value, form); else await dictionaryApi.create(form); showModal.value = false; fetchList() } catch (e) { console.error(e) } }
onMounted(() => fetchList())
</script>
