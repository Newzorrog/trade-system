<template>
  <div class="p-6 space-y-6">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-slate-900">装箱单管理</h1>
      <button @click="showModal = true" class="bg-indigo-600 text-white rounded-xl px-4 py-2 text-sm font-medium hover:bg-indigo-700 transition-colors shadow-lg shadow-indigo-200">
        + 新建装箱单
      </button>
    </div>

    <!-- Table -->
    <div class="bg-white rounded-2xl border border-slate-100 shadow-sm overflow-hidden">
      <div class="overflow-x-auto">
        <table class="w-full">
          <thead>
            <tr class="border-b border-slate-100">
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">装箱单号</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">订单号</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">箱型</th>
              <th class="text-right px-6 py-3 text-xs font-semibold text-slate-500 uppercase">箱数</th>
              <th class="text-right px-6 py-3 text-xs font-semibold text-slate-500 uppercase">毛重(KG)</th>
              <th class="text-right px-6 py-3 text-xs font-semibold text-slate-500 uppercase">体积(CBM)</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">创建日期</th>
              <th class="text-left px-6 py-3 text-xs font-semibold text-slate-500 uppercase">操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-if="loading"><td colspan="8" class="text-center py-8 text-slate-400">加载中...</td></tr>
            <tr v-else-if="!list.length"><td colspan="8" class="text-center py-8 text-slate-400">暂无数据</td></tr>
            <tr v-for="item in list" :key="item.id" class="border-b border-slate-50 hover:bg-slate-50/50 transition-colors">
              <td class="px-6 py-3 text-sm text-slate-900 font-medium">{{ item.packingNo }}</td>
              <td class="px-6 py-3 text-sm text-slate-600">{{ item.orderNo }}</td>
              <td class="px-6 py-3 text-sm text-slate-600">{{ item.containerType }}</td>
              <td class="px-6 py-3 text-sm text-slate-900 text-right">{{ item.quantity }}</td>
              <td class="px-6 py-3 text-sm text-slate-600 text-right">{{ item.grossWeight }}</td>
              <td class="px-6 py-3 text-sm text-slate-600 text-right">{{ item.volume }}</td>
              <td class="px-6 py-3 text-sm text-slate-600">{{ item.createdAt }}</td>
              <td class="px-6 py-3">
                <div class="flex items-center gap-2">
                  <button class="text-indigo-600 hover:text-indigo-800 text-sm">查看</button>
                  <button class="text-indigo-600 hover:text-indigo-800 text-sm">编辑</button>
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
        <h3 class="text-lg font-semibold text-slate-900">新建装箱单</h3>
        <div class="space-y-3">
          <div>
            <label class="block text-sm font-medium text-slate-700 mb-1">订单号</label>
            <input v-model="form.orderNo" class="w-full border border-slate-200 rounded-lg px-4 py-2 text-sm focus:border-blue-500 focus:outline-none" placeholder="请输入关联订单号" />
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="block text-sm font-medium text-slate-700 mb-1">箱型</label>
              <select v-model="form.containerType" class="w-full border border-slate-200 rounded-lg px-4 py-2 text-sm focus:border-blue-500 focus:outline-none">
                <option value="20GP">20GP</option>
                <option value="40GP">40GP</option>
                <option value="40HQ">40HQ</option>
                <option value="45HQ">45HQ</option>
              </select>
            </div>
            <div>
              <label class="block text-sm font-medium text-slate-700 mb-1">箱数</label>
              <input v-model="form.quantity" type="number" class="w-full border border-slate-200 rounded-lg px-4 py-2 text-sm focus:border-blue-500 focus:outline-none" placeholder="0" />
            </div>
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="block text-sm font-medium text-slate-700 mb-1">毛重(KG)</label>
              <input v-model="form.grossWeight" type="number" class="w-full border border-slate-200 rounded-lg px-4 py-2 text-sm focus:border-blue-500 focus:outline-none" placeholder="0.00" />
            </div>
            <div>
              <label class="block text-sm font-medium text-slate-700 mb-1">体积(CBM)</label>
              <input v-model="form.volume" type="number" class="w-full border border-slate-200 rounded-lg px-4 py-2 text-sm focus:border-blue-500 focus:outline-none" placeholder="0.00" />
            </div>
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
import { getPackingLists, createPackingList } from '@/api/logistics'

const loading = ref(false)
const showModal = ref(false)
const list = ref([])
const form = reactive({ orderNo: '', containerType: '20GP', quantity: '', grossWeight: '', volume: '' })

async function fetchData() {
  loading.value = true
  try {
    const res = await getPackingLists({ page: 1, size: 100 })
    if (res.code === 200) list.value = res.data?.list || []
  } catch (e) { console.error(e) }
  finally { loading.value = false }
}

async function handleSubmit() {
  try { await createPackingList(form); showModal.value = false; fetchData() }
  catch (e) { console.error(e) }
}

onMounted(fetchData)
</script>
