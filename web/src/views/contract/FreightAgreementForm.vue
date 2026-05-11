<template>
  <div class="p-6 space-y-6">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-slate-900">{{ isEdit ? '编辑货代协议' : '新建货代协议' }}</h1>
      <button @click="$router.back()" class="px-4 py-2 rounded-xl border border-slate-200 text-slate-600 hover:bg-slate-50 text-sm">返回</button>
    </div>
    <div v-if="loading" class="text-center py-8 text-slate-400">加载中...</div>
    <div v-else class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm space-y-4">
      <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
        <div>
          <label class="block text-sm font-medium text-slate-700 mb-1">货代名称 <span class="text-red-500">*</span></label>
          <input v-model="form.forwarder_name" class="w-full px-3 py-2 rounded-lg border" :class="errors.forwarder_name ? 'border-red-400' : 'border-slate-200 focus:border-blue-500'" focus:outline-none text-sm" />
          <p v-if="errors.forwarder_name" class="text-xs text-red-500 mt-1">{{ errors.forwarder_name }}</p>
        </div>
        <div>
          <label class="block text-sm font-medium text-slate-700 mb-1">服务路线</label>
          <input v-model="form.service_route" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" placeholder="如: 上海-洛杉矶" />
        </div>
        <div>
          <label class="block text-sm font-medium text-slate-700 mb-1">费率</label>
          <input v-model="form.rate" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" placeholder="如: $1200/柜" />
        </div>
        <div>
          <label class="block text-sm font-medium text-slate-700 mb-1">签约日期</label>
          <input v-model="form.sign_date" type="date" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" />
        </div>
        <div>
          <label class="block text-sm font-medium text-slate-700 mb-1">有效期至</label>
          <input v-model="form.expiry_date" type="date" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" />
        </div>
        <div>
          <label class="block text-sm font-medium text-slate-700 mb-1">状态</label>
          <select v-model="form.status" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm">
            <option value="draft">草稿</option>
            <option value="active">生效</option>
            <option value="expired">过期</option>
          </select>
        </div>
      </div>
      <div>
        <label class="block text-sm font-medium text-slate-700 mb-1">备注</label>
        <textarea v-model="form.remark" rows="3" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm"></textarea>
      </div>
    </div>
    <div class="flex justify-end gap-3">
      <button @click="$router.back()" class="px-6 py-2.5 rounded-xl border border-slate-200 text-slate-600 hover:bg-slate-50 text-sm">取消</button>
      <button @click="submitForm" :disabled="submitting" class="px-6 py-2.5 bg-indigo-600 text-white rounded-xl hover:bg-indigo-700 text-sm disabled:opacity-50">
        {{ submitting ? '保存中...' : '保存' }}
      </button>
    </div>
  </div>
</template>

<script setup>
import { reactive, ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { freightAgreementApi } from '@/api/modules'

const route = useRoute(), router = useRouter()
const isEdit = computed(() => !!route.params.id)
const loading = ref(false)
const submitting = ref(false)
const errors = reactive({})
const form = reactive({ forwarder_name: '', service_route: '', rate: '', sign_date: '', expiry_date: '', status: 'draft', remark: '' })

const validate = () => {
  Object.keys(errors).forEach(k => delete errors[k])
  if (!form.forwarder_name.trim()) errors.forwarder_name = '请输入货代名称'
  return Object.keys(errors).length === 0
}

const loadDetail = async () => {
  if (!isEdit.value) return
  loading.value = true
  try {
    const res = await freightAgreementApi.getById(route.params.id)
    const data = res.data || res
    Object.keys(form).forEach(k => { if (data[k] !== undefined) form[k] = data[k] })
  } catch (e) {
    console.error('Failed to load agreement:', e)
    alert('加载失败')
  } finally {
    loading.value = false
  }
}

const submitForm = async () => {
  if (!validate()) return
  submitting.value = true
  try {
    if (isEdit.value) await freightAgreementApi.update(route.params.id, form)
    else await freightAgreementApi.create(form)
    router.push('/freight-forwarder-agreements')
  } catch (e) {
    alert('保存失败: ' + (e.message || '未知错误'))
  } finally {
    submitting.value = false
  }
}

onMounted(loadDetail)
</script>
