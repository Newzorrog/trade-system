<template>
  <div class="p-6 space-y-6">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-slate-900">评价管理</h1>
      <button @click="openCreateModal" class="px-4 py-2 bg-indigo-600 text-white rounded-xl shadow-sm hover:bg-indigo-700 transition-colors flex items-center gap-2">
        <Plus class="w-4 h-4" /> 新建评价
      </button>
    </div>
    <div class="bg-white rounded-2xl border border-slate-100 shadow-sm overflow-hidden">
      <table class="w-full">
        <thead class="bg-slate-50"><tr>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">评价对象</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">评价类型</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">评分</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">评价内容</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">时间</th>
        </tr></thead>
        <tbody class="divide-y divide-slate-100">
          <tr v-for="item in list" :key="item.id" class="hover:bg-slate-50 transition-colors">
            <td class="px-6 py-4 text-sm text-slate-900 font-medium">{{ item.target }}</td>
            <td class="px-6 py-4 text-sm text-slate-600">{{ item.type }}</td>
            <td class="px-6 py-4">
              <div class="flex items-center gap-1">
                <Star v-for="i in 5" :key="i" :class="['w-4 h-4', i <= item.score ? 'text-amber-400 fill-amber-400' : 'text-slate-300']" />
              </div>
            </td>
            <td class="px-6 py-4 text-sm text-slate-700 max-w-[300px] truncate">{{ item.content }}</td>
            <td class="px-6 py-4 text-sm text-slate-600">{{ item.created_at }}</td>
          </tr>
          <tr v-if="list.length === 0"><td colspan="5" class="px-6 py-12 text-center text-slate-400">暂无数据</td></tr>
        </tbody>
      </table>
    </div>

    <div v-if="showModal" class="fixed inset-0 z-50 flex items-center justify-center">
      <div class="absolute inset-0 bg-black/50" @click="showModal = false"></div>
      <div class="relative bg-white rounded-2xl shadow-xl w-full max-w-lg max-h-[90vh] overflow-y-auto">
        <div class="p-6 border-b border-slate-100"><h2 class="text-lg font-semibold text-slate-900">{{ isEdit ? '编辑评价' : '新建评价' }}</h2></div>
        <div class="p-6 space-y-4">
          <div><label class="block text-sm font-medium text-slate-700 mb-1">评价对象</label><input v-model="form.target" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" /></div>
          <div><label class="block text-sm font-medium text-slate-700 mb-1">评分</label><select v-model="form.score" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm"><option :value="1">1星</option><option :value="2">2星</option><option :value="3">3星</option><option :value="4">4星</option><option :value="5">5星</option></select></div>
          <div><label class="block text-sm font-medium text-slate-700 mb-1">评价内容</label><textarea v-model="form.content" rows="3" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm"></textarea></div>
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
import { Plus, Star } from 'lucide-vue-next'
import { evaluationApi } from '@/api/modules'

const list = ref([]), showModal = ref(false)
const form = reactive({ target: '', score: 5, content: '' })

const fetchList = async () => { try { const res = await evaluationApi.getList(); list.value = res.data?.list || [] } catch (e) { console.error(e) } }
const openCreateModal = () => { Object.assign(form, { target: '', score: 5, content: '' }); showModal.value = true }
const submitForm = async () => { try { await evaluationApi.create(form); showModal.value = false; fetchList() } catch (e) { console.error(e) } }
onMounted(() => fetchList())
</script>
