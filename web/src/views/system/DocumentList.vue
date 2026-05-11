<template>
  <div class="p-6 space-y-6">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-slate-900">文档管理</h1>
      <button @click="openCreateModal" class="px-4 py-2 bg-indigo-600 text-white rounded-xl shadow-sm hover:bg-indigo-700 transition-colors flex items-center gap-2">
        <Plus class="w-4 h-4" /> 上传文档
      </button>
    </div>
    <div class="bg-white rounded-2xl border border-slate-100 shadow-sm overflow-hidden">
      <table class="w-full">
        <thead class="bg-slate-50"><tr>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">文档名称</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">类型</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">大小</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">上传时间</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">操作</th>
        </tr></thead>
        <tbody class="divide-y divide-slate-100">
          <tr v-for="item in list" :key="item.id" class="hover:bg-slate-50 transition-colors">
            <td class="px-6 py-4 text-sm text-slate-900 font-medium">{{ item.name }}</td>
            <td class="px-6 py-4 text-sm text-slate-600">{{ item.type }}</td>
            <td class="px-6 py-4 text-sm text-slate-600">{{ item.size }}</td>
            <td class="px-6 py-4 text-sm text-slate-600">{{ item.uploaded_at }}</td>
            <td class="px-6 py-4 text-sm"><div class="flex items-center gap-2">
              <button class="text-blue-600 hover:text-blue-800">下载</button>
              <button @click="deleteItem(item)" class="text-red-600 hover:text-red-800">删除</button>
            </div></td>
          </tr>
          <tr v-if="list.length === 0"><td colspan="5" class="px-6 py-12 text-center text-slate-400">暂无数据</td></tr>
        </tbody>
      </table>
    </div>

    <div v-if="showModal" class="fixed inset-0 z-50 flex items-center justify-center">
      <div class="absolute inset-0 bg-black/50" @click="showModal = false"></div>
      <div class="relative bg-white rounded-2xl shadow-xl w-full max-w-lg max-h-[90vh] overflow-y-auto">
        <div class="p-6 border-b border-slate-100"><h2 class="text-lg font-semibold text-slate-900">上传文档</h2></div>
        <div class="p-6 space-y-4">
          <div><label class="block text-sm font-medium text-slate-700 mb-1">文档名称</label><input v-model="form.name" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" /></div>
          <div><label class="block text-sm font-medium text-slate-700 mb-1">选择文件</label><input ref="fileInput" type="file" class="w-full text-sm text-slate-600" /></div>
        </div>
        <div class="p-6 border-t border-slate-100 flex justify-end gap-3">
          <button @click="showModal = false" class="px-4 py-2 rounded-xl border border-slate-200 text-slate-600 hover:bg-slate-50 text-sm">取消</button>
          <button @click="submitForm" class="px-4 py-2 bg-indigo-600 text-white rounded-xl hover:bg-indigo-700 text-sm">上传</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { Plus } from 'lucide-vue-next'
import { documentApi } from '@/api/modules'

const list = ref([]), showModal = ref(false), keyword = ref(''), total = ref(0), page = ref(1), size = ref(20)
const form = reactive({ name: '' })
const fileInput = ref(null)

const fetchList = async () => { try { const res = await documentApi.getList({ page: page.value, size: size.value, keyword: keyword.value }); list.value = res.data?.list || []; total.value = res.data?.total || 0 } catch (e) { console.error(e) } }
const openCreateModal = () => { form.name = ''; showModal.value = true }
const deleteItem = async (item) => { if (!confirm('确认删除？')) return; try { await documentApi.remove(item.id); fetchList() } catch (e) { console.error(e) } }
const submitForm = async () => {
  try {
    const file = fileInput.value?.files?.[0]
    if (file) {
      const fd = new FormData(); fd.append('file', file); fd.append('name', form.name || file.name)
      await documentApi.create(fd)
    } else {
      await documentApi.create(form)
    }
    showModal.value = false; fetchList()
  } catch (e) { alert('上传失败') }
}
onMounted(() => fetchList())
</script>
