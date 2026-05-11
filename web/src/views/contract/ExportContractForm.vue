<template>
  <div class="p-6 space-y-6">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-slate-900">{{ isEdit ? '编辑出口销售合同' : '新建出口销售合同' }}</h1>
      <button @click="$router.back()" class="px-4 py-2 rounded-xl border border-slate-200 text-slate-600 hover:bg-slate-50 text-sm">返回</button>
    </div>

    <div class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm">
      <h3 class="text-base font-semibold text-slate-900 mb-4">基本信息</h3>
      <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
        <div><label class="block text-sm font-medium text-slate-700 mb-1">合同编号</label><input v-model="form.contract_no" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" placeholder="自动生成" /></div>
        <div><label class="block text-sm font-medium text-slate-700 mb-1">客户名称 <span class="text-red-500">*</span></label><input v-model="form.customer_name" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" /></div>
        <div><label class="block text-sm font-medium text-slate-700 mb-1">签约日期</label><input v-model="form.sign_date" type="date" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" /></div>
        <div><label class="block text-sm font-medium text-slate-700 mb-1">合同金额</label><input v-model="form.amount" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" placeholder="请输入金额" /></div>
        <div><label class="block text-sm font-medium text-slate-700 mb-1">币种</label><select v-model="form.currency" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm"><option value="USD">USD</option><option value="EUR">EUR</option><option value="CNY">CNY</option></select></div>
        <div><label class="block text-sm font-medium text-slate-700 mb-1">付款方式</label><select v-model="form.payment_method" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm"><option value="T/T">T/T</option><option value="L/C">L/C</option><option value="D/P">D/P</option></select></div>
        <div><label class="block text-sm font-medium text-slate-700 mb-1">交货日期</label><input v-model="form.delivery_date" type="date" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" /></div>
        <div><label class="block text-sm font-medium text-slate-700 mb-1">运输方式</label><select v-model="form.shipping_method" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm"><option value="sea">海运</option><option value="air">空运</option><option value="land">陆运</option></select></div>
        <div><label class="block text-sm font-medium text-slate-700 mb-1">目的港</label><input v-model="form.destination_port" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" /></div>
      </div>
    </div>

    <div class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm">
      <h3 class="text-base font-semibold text-slate-900 mb-4">合同条款</h3>
      <div><textarea v-model="form.terms" rows="5" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" placeholder="请输入合同条款"></textarea></div>
    </div>

    <div class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm">
      <h3 class="text-base font-semibold text-slate-900 mb-4">备注</h3>
      <div><textarea v-model="form.remark" rows="3" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" placeholder="请输入备注"></textarea></div>
    </div>

    <div class="flex justify-end gap-3">
      <button @click="$router.back()" class="px-6 py-2.5 rounded-xl border border-slate-200 text-slate-600 hover:bg-slate-50 text-sm">取消</button>
      <button @click="saveAsDraft" class="px-6 py-2.5 rounded-xl border border-slate-200 text-slate-600 hover:bg-slate-50 text-sm">保存草稿</button>
      <button @click="submitForm" class="px-6 py-2.5 bg-indigo-600 text-white rounded-xl hover:bg-indigo-700 text-sm">提交</button>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { exportContractApi } from '@/api/modules'

const route = useRoute()
const router = useRouter()
const isEdit = computed(() => !!route.params.id)

const form = reactive({
  contract_no: '', customer_name: '', sign_date: '', amount: '', currency: 'USD',
  payment_method: 'T/T', delivery_date: '', shipping_method: 'sea', destination_port: '',
  terms: '', remark: ''
})

const saveAsDraft = async () => {
  try {
    if (isEdit.value) await exportContractApi.update(route.params.id, { ...form, status: 'draft' })
    else await exportContractApi.create({ ...form, status: 'draft' })
    router.push('/export-sales-contracts')
  } catch (e) { console.error(e) }
}

const submitForm = async () => {
  try {
    if (isEdit.value) await exportContractApi.update(route.params.id, form)
    else await exportContractApi.create(form)
    router.push('/export-sales-contracts')
  } catch (e) { console.error(e) }
}
</script>
