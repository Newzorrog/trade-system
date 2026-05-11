<template>
  <div class="p-6 space-y-6">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-slate-900">审批流程配置</h1>
      <button @click="openModal()" class="px-4 py-2 bg-indigo-600 text-white rounded-xl shadow-sm hover:bg-indigo-700 transition-colors flex items-center gap-2">
        <Plus class="w-4 h-4" /> 新建流程
      </button>
    </div>

    <div v-if="loading" class="text-center py-8 text-slate-400">加载中...</div>
    <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
      <div v-for="flow in list" :key="flow.id" class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm">
        <div class="flex items-center justify-between mb-3">
          <h3 class="text-base font-semibold text-slate-900">{{ flow.name }}</h3>
          <span :class="flow.active !== false ? 'bg-green-100 text-green-700' : 'bg-slate-100 text-slate-600'" class="px-2.5 py-0.5 rounded-full text-xs font-medium">
            {{ flow.active !== false ? '启用' : '停用' }}
          </span>
        </div>
        <p class="text-sm text-slate-500 mb-4">{{ flow.desc || flow.description || '' }}</p>
        <div class="space-y-2">
          <div v-for="(step, idx) in parseSteps(flow)" :key="idx" class="flex items-center gap-2 text-sm">
            <div class="w-6 h-6 rounded-full bg-indigo-100 text-indigo-700 flex items-center justify-center text-xs font-bold">{{ idx + 1 }}</div>
            <span class="text-slate-700">{{ step }}</span>
          </div>
        </div>
        <div class="mt-4 pt-4 border-t border-slate-100 flex gap-2">
          <button @click="openModal(flow)" class="text-sm text-blue-600 hover:text-blue-800">编辑</button>
          <button @click="toggleActive(flow)" class="text-sm text-slate-400 hover:text-slate-600">{{ flow.active !== false ? '停用' : '启用' }}</button>
          <button @click="handleDelete(flow.id)" class="text-sm text-red-500 hover:text-red-700">删除</button>
        </div>
      </div>
    </div>
    <div v-if="!loading && list.length === 0" class="text-center py-8 text-slate-400">暂无审批流程，点击右上角新建</div>

    <!-- Modal -->
    <div v-if="showModal" class="fixed inset-0 bg-black/40 flex items-center justify-center z-50" @click.self="showModal = false">
      <div class="bg-white p-6 rounded-2xl shadow-xl w-full max-w-lg">
        <h3 class="text-lg font-semibold text-slate-900 mb-4">{{ editingId ? '编辑流程' : '新建流程' }}</h3>
        <div class="space-y-4">
          <div>
            <label class="block text-sm font-medium text-slate-700 mb-1">流程名称</label>
            <input v-model="form.name" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" />
          </div>
          <div>
            <label class="block text-sm font-medium text-slate-700 mb-1">描述</label>
            <textarea v-model="form.desc" rows="2" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm"></textarea>
          </div>
          <div>
            <label class="block text-sm font-medium text-slate-700 mb-1">审批步骤（每行一步）</label>
            <textarea v-model="form.stepsText" rows="4" placeholder="业务员提交&#10;部门经理审批&#10;总经理审批" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm"></textarea>
          </div>
          <div class="flex items-center gap-2">
            <input v-model="form.active" type="checkbox" id="active-check" class="rounded" />
            <label for="active-check" class="text-sm text-slate-700">启用</label>
          </div>
        </div>
        <div class="flex justify-end gap-3 mt-6">
          <button @click="showModal = false" class="px-4 py-2 text-sm rounded-lg border border-slate-200 hover:bg-slate-50">取消</button>
          <button @click="submitForm" class="px-4 py-2 text-sm rounded-lg bg-indigo-600 text-white hover:bg-indigo-700">确定</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { Plus } from 'lucide-vue-next'
import api from '@/api/index'

const loading = ref(false)
const list = ref([])
const showModal = ref(false)
const editingId = ref(null)
const form = ref({ name: '', desc: '', stepsText: '', active: true })

const parseSteps = (flow) => {
  if (Array.isArray(flow.steps)) return flow.steps
  if (typeof flow.steps === 'string') return flow.steps.split('\n').filter(s => s.trim())
  return []
}

const fetchList = async () => {
  loading.value = true
  try {
    const res = await api.get('/approvals', { params: { type: 'config', page: 1, size: 100 } })
    list.value = res.data?.list || res.list || []
  } catch (e) {
    console.error(e)
    list.value = []
  } finally {
    loading.value = false
  }
}

const openModal = (flow = null) => {
  if (flow) {
    editingId.value = flow.id
    const steps = parseSteps(flow)
    form.value = {
      name: flow.name || '',
      desc: flow.desc || flow.description || '',
      stepsText: steps.join('\n'),
      active: flow.active !== false
    }
  } else {
    editingId.value = null
    form.value = { name: '', desc: '', stepsText: '', active: true }
  }
  showModal.value = true
}

const submitForm = async () => {
  if (!form.value.name.trim()) { alert('请输入流程名称'); return }
  const steps = form.value.stepsText.split('\n').filter(s => s.trim())
  const payload = { name: form.value.name, desc: form.value.desc, steps, active: form.value.active }
  try {
    if (editingId.value) {
      await api.put(`/approvals/${editingId.value}`, payload)
    } else {
      await api.post('/approvals', { ...payload, type: 'config' })
    }
    showModal.value = false
    fetchList()
  } catch (e) {
    alert('操作失败: ' + (e.message || '未知错误'))
  }
}

const toggleActive = async (flow) => {
  try {
    await api.put(`/approvals/${flow.id}`, { active: !flow.active })
    fetchList()
  } catch (e) {
    alert('操作失败')
  }
}

const handleDelete = async (id) => {
  if (!confirm('确定删除该审批流程？')) return
  try {
    await api.delete(`/approvals/${id}`)
    fetchList()
  } catch (e) {
    alert('删除失败')
  }
}

onMounted(fetchList)
</script>
