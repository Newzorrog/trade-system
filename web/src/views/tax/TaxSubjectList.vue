<template>
  <div class="p-6 space-y-6">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-slate-900">退税主体管理</h1>
      <button @click="showModal = true" class="bg-indigo-600 text-white rounded-xl px-4 py-2 text-sm font-medium hover:bg-indigo-700 transition-colors shadow-lg shadow-indigo-200">
        + 新建主体
      </button>
    </div>

    <!-- Table -->
    <div class="bg-white rounded-2xl border border-slate-100 shadow-sm overflow-hidden">
      <div class="overflow-x-auto">
        <table class="w-full">
          <thead>
            <tr class="border-b border-slate-100">
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">主体名称</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">纳税人识别号</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">注册地址</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">退税银行</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">状态</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-if="loading"><td colspan="6" class="text-center py-8 text-slate-400">加载中...</td></tr>
            <tr v-else-if="!list.length"><td colspan="6" class="text-center py-8 text-slate-400">暂无数据</td></tr>
            <tr v-for="item in list" :key="item.id" class="border-b border-slate-50 hover:bg-slate-50/50 transition-colors">
              <td class="px-6 py-3 text-sm text-slate-900 font-medium">{{ item.name }}</td>
              <td class="px-6 py-3 text-sm text-slate-600">{{ item.taxNo }}</td>
              <td class="px-6 py-3 text-sm text-slate-600">{{ item.address }}</td>
              <td class="px-6 py-3 text-sm text-slate-600">{{ item.bank }}</td>
              <td class="px-6 py-3">
                <span :class="['rounded-full px-3 py-1 text-xs font-medium', item.active ? 'bg-emerald-50 text-emerald-700' : 'bg-slate-50 text-slate-700']">{{ item.active ? '启用' : '停用' }}</span>
              </td>
              <td class="px-6 py-3">
                <div class="flex items-center gap-2">
                  <button class="text-indigo-600 hover:text-indigo-800 text-sm">编辑</button>
                  <button class="text-red-600 hover:text-red-800 text-sm">删除</button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Modal -->
    <div v-if="showModal" class="fixed inset-0 bg-black/50 flex items-center justify-center z-50" @click.self="showModal = false">
      <div class="bg-white rounded-2xl w-full max-w-lg p-6 space-y-4">
        <h3 class="text-lg font-semibold text-slate-900">新建退税主体</h3>
        <div class="space-y-3">
          <div>
            <label class="block text-sm font-medium text-slate-700 mb-1">主体名称</label>
            <input v-model="form.name" class="w-full border border-slate-200 rounded-lg px-4 py-2 text-sm focus:border-blue-500 focus:outline-none" placeholder="请输入主体名称" />
          </div>
          <div>
            <label class="block text-sm font-medium text-slate-700 mb-1">纳税人识别号</label>
            <input v-model="form.taxNo" class="w-full border border-slate-200 rounded-lg px-4 py-2 text-sm focus:border-blue-500 focus:outline-none" placeholder="请输入纳税人识别号" />
          </div>
          <div>
            <label class="block text-sm font-medium text-slate-700 mb-1">注册地址</label>
            <input v-model="form.address" class="w-full border border-slate-200 rounded-lg px-4 py-2 text-sm focus:border-blue-500 focus:outline-none" placeholder="请输入注册地址" />
          </div>
          <div>
            <label class="block text-sm font-medium text-slate-700 mb-1">退税银行账户</label>
            <input v-model="form.bank" class="w-full border border-slate-200 rounded-lg px-4 py-2 text-sm focus:border-blue-500 focus:outline-none" placeholder="请输入银行账户信息" />
          </div>
        </div>
        <div class="flex justify-end gap-3 pt-2">
          <button @click="showModal = false" class="px-4 py-2 text-sm font-medium text-slate-600 hover:bg-slate-100 rounded-lg transition-colors">取消</button>
          <button @click="handleSubmit" class="px-4 py-2 text-sm font-medium text-white bg-indigo-600 hover:bg-indigo-700 rounded-lg transition-colors shadow-lg shadow-indigo-200">确认保存</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { getSubjects, createSubject } from '@/api/taxRefund'

const loading = ref(false)
const showModal = ref(false)
const list = ref([])
const form = reactive({ name: '', taxNo: '', address: '', bank: '' })

async function fetchData() {
  loading.value = true
  try {
    const res = await getSubjects({ page: 1, size: 100 })
    if (res.code === 200) list.value = res.data?.list || []
  } catch (e) { console.error(e) }
  finally { loading.value = false }
}

async function handleSubmit() {
  try { await createSubject(form); showModal.value = false; fetchData() }
  catch (e) { console.error(e) }
}

onMounted(fetchData)
</script>
