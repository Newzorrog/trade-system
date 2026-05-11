<template>
  <div class="p-6 space-y-6">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-slate-900">角色管理</h1>
      <button @click="openCreateModal" class="px-4 py-2 bg-indigo-600 text-white rounded-xl shadow-sm hover:bg-indigo-700 transition-colors flex items-center gap-2">
        <Plus class="w-4 h-4" /> 新建角色
      </button>
    </div>
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
      <div v-for="item in list" :key="item.id" class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm">
        <div class="flex items-center justify-between mb-3">
          <h3 class="text-base font-semibold text-slate-900">{{ item.name }}</h3>
          <span class="text-xs text-slate-400">{{ item.code }}</span>
        </div>
        <p class="text-sm text-slate-500 mb-3">{{ item.description || '暂无描述' }}</p>
        <div class="flex flex-wrap gap-1 mb-4">
          <span v-for="perm in (item.permissions || [])" :key="perm" class="px-2 py-0.5 bg-slate-100 text-slate-600 rounded text-xs">{{ perm }}</span>
        </div>
        <div class="flex gap-2 pt-3 border-t border-slate-100">
          <button @click="editItem(item)" class="text-sm text-blue-600 hover:text-blue-800">编辑</button>
          <button @click="deleteItem(item)" class="text-sm text-red-600 hover:text-red-800">删除</button>
        </div>
      </div>
    </div>

    <div v-if="showModal" class="fixed inset-0 z-50 flex items-center justify-center">
      <div class="absolute inset-0 bg-black/50" @click="showModal = false"></div>
      <div class="relative bg-white rounded-2xl shadow-xl w-full max-w-lg max-h-[90vh] overflow-y-auto">
        <div class="p-6 border-b border-slate-100"><h2 class="text-lg font-semibold text-slate-900">{{ isEdit ? '编辑角色' : '新建角色' }}</h2></div>
        <div class="p-6 space-y-4">
          <div><label class="block text-sm font-medium text-slate-700 mb-1">角色名称 <span class="text-red-500">*</span></label><input v-model="form.name" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" /></div>
          <div><label class="block text-sm font-medium text-slate-700 mb-1">角色代码</label><input v-model="form.code" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" /></div>
          <div><label class="block text-sm font-medium text-slate-700 mb-1">描述</label><textarea v-model="form.description" rows="3" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm"></textarea></div>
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
import { roleApi } from '@/api/modules'

const list = ref([]), showModal = ref(false), isEdit = ref(false), editId = ref(null)
const form = reactive({ name: '', code: '', description: '' })

const fetchList = async () => { try { const res = await roleApi.getList(); list.value = res.data?.list || [] } catch (e) { console.error(e) } }
const openCreateModal = () => { isEdit.value = false; editId.value = null; Object.assign(form, { name: '', code: '', description: '', permissions: [] }); showModal.value = true }
const editItem = (item) => { isEdit.value = true; editId.value = item.id; Object.assign(form, { ...item }); showModal.value = true }
const deleteItem = async (item) => { if (!confirm('确认删除？')) return; try { await roleApi.remove(item.id); fetchList() } catch (e) { console.error(e) } }
const submitForm = async () => { try { if (isEdit.value) await roleApi.update(editId.value, form); else await roleApi.create(form); showModal.value = false; fetchList() } catch (e) { console.error(e) } }
onMounted(() => fetchList())
</script>
