<template>
  <div class="p-6 space-y-6">
    <h1 class="text-2xl font-bold text-slate-900">{{ isEdit ? '编辑报关单' : '新建报关单' }}</h1>

    <div class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm space-y-4">
      <div class="grid grid-cols-2 gap-4">
        <div>
          <label class="block text-sm font-medium text-slate-700 mb-1">订单号</label>
          <input v-model="form.orderNo" class="w-full border border-slate-200 rounded-lg px-4 py-2 text-sm focus:border-blue-500 focus:outline-none" placeholder="请输入关联订单号" />
        </div>
        <div>
          <label class="block text-sm font-medium text-slate-700 mb-1">报关类型</label>
          <select v-model="form.type" class="w-full border border-slate-200 rounded-lg px-4 py-2 text-sm focus:border-blue-500 focus:outline-none">
            <option value="export">出口报关</option>
            <option value="import">进口报关</option>
          </select>
        </div>
        <div>
          <label class="block text-sm font-medium text-slate-700 mb-1">申报单位</label>
          <input v-model="form.declEntity" class="w-full border border-slate-200 rounded-lg px-4 py-2 text-sm focus:border-blue-500 focus:outline-none" placeholder="请输入申报单位" />
        </div>
        <div>
          <label class="block text-sm font-medium text-slate-700 mb-1">贸易方式</label>
          <select v-model="form.tradeMode" class="w-full border border-slate-200 rounded-lg px-4 py-2 text-sm focus:border-blue-500 focus:outline-none">
            <option value="general">一般贸易</option>
            <option value="processing">加工贸易</option>
            <option value="other">其他</option>
          </select>
        </div>
        <div>
          <label class="block text-sm font-medium text-slate-700 mb-1">运输方式</label>
          <select v-model="form.transport" class="w-full border border-slate-200 rounded-lg px-4 py-2 text-sm focus:border-blue-500 focus:outline-none">
            <option value="sea">海运</option>
            <option value="air">空运</option>
            <option value="land">陆运</option>
          </select>
        </div>
        <div>
          <label class="block text-sm font-medium text-slate-700 mb-1">申报日期</label>
          <input v-model="form.date" type="date" class="w-full border border-slate-200 rounded-lg px-4 py-2 text-sm focus:border-blue-500 focus:outline-none" />
        </div>
      </div>
      <div>
        <label class="block text-sm font-medium text-slate-700 mb-1">备注</label>
        <textarea v-model="form.remark" rows="3" class="w-full border border-slate-200 rounded-lg px-4 py-2 text-sm focus:border-blue-500 focus:outline-none" placeholder="请输入备注"></textarea>
      </div>
      <div class="flex justify-end gap-3 pt-2">
        <router-link to="/customs/declarations" class="px-4 py-2 text-sm font-medium text-slate-600 hover:bg-slate-100 rounded-lg transition-colors">取消</router-link>
        <button @click="handleSave" class="px-4 py-2 text-sm font-medium text-white bg-indigo-600 hover:bg-indigo-700 rounded-lg transition-colors shadow-lg shadow-indigo-200">保存</button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { reactive, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { createDeclaration, updateDeclaration } from '@/api/customs'

const route = useRoute()
const router = useRouter()
const isEdit = computed(() => !!route.params.id)

const form = reactive({ orderNo: '', type: 'export', declEntity: '', tradeMode: 'general', transport: 'sea', date: '', remark: '' })

async function handleSave() {
  try {
    if (isEdit.value) {
      await updateDeclaration(route.params.id, form)
    } else {
      await createDeclaration(form)
    }
    router.push('/customs/declarations')
  } catch (e) { console.error(e) }
}
</script>
