<template>
  <div class="p-6 space-y-6">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-slate-900">货代管理</h1>
      <button @click="openCreateModal" class="px-4 py-2 bg-indigo-600 text-white rounded-xl shadow-sm hover:bg-indigo-700 transition-colors flex items-center gap-2">
        <Plus class="w-4 h-4" /> 新建货代
      </button>
    </div>

    <div class="bg-white p-4 rounded-2xl border border-slate-100 shadow-sm">
      <div class="flex flex-wrap items-center gap-4">
        <div class="relative flex-1 min-w-[200px]">
          <Search class="w-4 h-4 absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" />
          <input v-model="filters.keyword" @input="onSearch" placeholder="搜索货代名称/编号..." class="w-full pl-10 pr-4 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" />
        </div>
        <select v-model="filters.service_type" @change="fetchList" class="px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm text-slate-600">
          <option value="">全部服务类型</option>
          <option value="ocean">海运</option>
          <option value="air">空运</option>
          <option value="land">陆运</option>
          <option value="multimodal">多式联运</option>
        </select>
        <select v-model="filters.status" @change="fetchList" class="px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm text-slate-600">
          <option value="">全部状态</option>
          <option value="active">活跃</option>
          <option value="inactive">停用</option>
        </select>
      </div>
    </div>

    <div class="bg-white rounded-2xl border border-slate-100 shadow-sm overflow-hidden">
      <div v-if="loading" class="flex items-center justify-center py-20">
        <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-indigo-600"></div>
      </div>
      <table v-else class="w-full">
        <thead class="bg-slate-50">
          <tr>
            <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase tracking-wider">编号</th>
            <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase tracking-wider">名称</th>
            <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase tracking-wider">服务类型</th>
            <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase tracking-wider">联系人</th>
            <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase tracking-wider">联系电话</th>
            <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase tracking-wider">状态</th>
            <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase tracking-wider">操作</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-100">
          <tr v-for="item in list" :key="item.id" class="hover:bg-slate-50 transition-colors">
            <td class="px-6 py-4 text-sm text-slate-900 font-medium">{{ item.code }}</td>
            <td class="px-6 py-4 text-sm text-slate-700">{{ item.name }}</td>
            <td class="px-6 py-4">
              <div class="flex flex-wrap gap-1">
                <span v-for="st in (item.service_types || [])" :key="st" :class="serviceTypeClass(st)" class="inline-flex px-2 py-0.5 rounded-full text-xs font-medium">
                  {{ serviceTypeText(st) }}
                </span>
              </div>
            </td>
            <td class="px-6 py-4 text-sm text-slate-600">{{ item.contact_person || '-' }}</td>
            <td class="px-6 py-4 text-sm text-slate-600">{{ item.contact_phone || '-' }}</td>
            <td class="px-6 py-4">
              <span :class="statusClass(item.status)" class="inline-flex px-2.5 py-0.5 rounded-full text-xs font-medium">
                {{ statusText(item.status) }}
              </span>
            </td>
            <td class="px-6 py-4 text-sm">
              <div class="flex items-center gap-2">
                <button @click="editItem(item)" class="text-blue-600 hover:text-blue-800">编辑</button>
                <button @click="deleteItem(item)" class="text-red-600 hover:text-red-800">删除</button>
              </div>
            </td>
          </tr>
          <tr v-if="!loading && list.length === 0">
            <td colspan="7" class="px-6 py-12 text-center text-slate-400">暂无数据</td>
          </tr>
        </tbody>
      </table>
    </div>

    <div class="flex justify-between items-center">
      <span class="text-sm text-slate-500">共 {{ total }} 条记录</span>
      <div class="flex items-center gap-2">
        <button @click="changePage(page - 1)" :disabled="page <= 1" class="px-3 py-1.5 rounded-lg border border-slate-200 text-sm hover:bg-slate-50 disabled:opacity-50 disabled:cursor-not-allowed">上一页</button>
        <span class="px-3 py-1.5 text-sm text-slate-700">{{ page }} / {{ totalPages }}</span>
        <button @click="changePage(page + 1)" :disabled="page >= totalPages" class="px-3 py-1.5 rounded-lg border border-slate-200 text-sm hover:bg-slate-50 disabled:opacity-50 disabled:cursor-not-allowed">下一页</button>
      </div>
    </div>

    <!-- 新建/编辑弹窗 -->
    <div v-if="showModal" class="fixed inset-0 z-50 flex items-center justify-center">
      <div class="absolute inset-0 bg-black/50" @click="showModal = false"></div>
      <div class="relative bg-white rounded-2xl shadow-xl w-full max-w-2xl max-h-[90vh] overflow-y-auto">
        <div class="p-6 border-b border-slate-100">
          <h2 class="text-lg font-semibold text-slate-900">{{ isEdit ? '编辑货代' : '新建货代' }}</h2>
        </div>
        <div class="p-6 space-y-4">
          <div class="grid grid-cols-2 gap-4">
            <div>
              <label class="block text-sm font-medium text-slate-700 mb-1">货代名称 <span class="text-red-500">*</span></label>
              <input v-model="form.name" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" placeholder="请输入货代名称" />
            </div>
            <div>
              <label class="block text-sm font-medium text-slate-700 mb-1">服务类型</label>
              <div class="flex flex-wrap gap-3 mt-1">
                <label v-for="(label, key) in serviceTypeOptions" :key="key" class="flex items-center gap-1.5 text-sm text-slate-600">
                  <input type="checkbox" :value="key" v-model="form.service_types" class="rounded border-slate-300" />
                  {{ label }}
                </label>
              </div>
            </div>
            <div>
              <label class="block text-sm font-medium text-slate-700 mb-1">联系人</label>
              <input v-model="form.contact_person" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" placeholder="请输入联系人" />
            </div>
            <div>
              <label class="block text-sm font-medium text-slate-700 mb-1">联系电话</label>
              <input v-model="form.contact_phone" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" placeholder="请输入联系电话" />
            </div>
            <div>
              <label class="block text-sm font-medium text-slate-700 mb-1">邮箱</label>
              <input v-model="form.email" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" placeholder="请输入邮箱" />
            </div>
            <div>
              <label class="block text-sm font-medium text-slate-700 mb-1">地址</label>
              <input v-model="form.address" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" placeholder="请输入地址" />
            </div>
            <div class="col-span-2">
              <label class="block text-sm font-medium text-slate-700 mb-1">备注</label>
              <textarea v-model="form.remark" rows="3" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" placeholder="请输入备注"></textarea>
            </div>
          </div>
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
import { ref, reactive, computed, onMounted } from 'vue'
import { Plus, Search } from 'lucide-vue-next'
import request from '@/api'

const loading = ref(false)
const list = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const showModal = ref(false)
const isEdit = ref(false)
const editId = ref(null)

const filters = reactive({ keyword: '', service_type: '', status: '' })
const form = reactive({
  name: '', service_types: [], contact_person: '', contact_phone: '',
  email: '', address: '', remark: '', status: 'active'
})

const totalPages = computed(() => Math.ceil(total.value / pageSize.value) || 1)

const serviceTypeOptions = { ocean: '海运', air: '空运', land: '陆运', multimodal: '多式联运' }
const serviceTypeMap = {
  ocean: { text: '海运', class: 'bg-blue-100 text-blue-700' },
  air: { text: '空运', class: 'bg-sky-100 text-sky-700' },
  land: { text: '陆运', class: 'bg-amber-100 text-amber-700' },
  multimodal: { text: '多式联运', class: 'bg-purple-100 text-purple-700' }
}

const statusMap = {
  active: { text: '活跃', class: 'bg-green-100 text-green-700' },
  inactive: { text: '停用', class: 'bg-slate-100 text-slate-600' }
}

const serviceTypeClass = (t) => serviceTypeMap[t]?.class || 'bg-slate-100 text-slate-600'
const serviceTypeText = (t) => serviceTypeMap[t]?.text || t
const statusClass = (s) => statusMap[s]?.class || 'bg-slate-100 text-slate-600'
const statusText = (s) => statusMap[s]?.text || s

let searchTimer = null
const onSearch = () => { clearTimeout(searchTimer); searchTimer = setTimeout(() => { page.value = 1; fetchList() }, 300) }

const fetchList = async () => {
  loading.value = true
  try {
    const params = { page: page.value, size: pageSize.value }
    if (filters.keyword) params.keyword = filters.keyword
    if (filters.service_type) params.service_type = filters.service_type
    if (filters.status) params.status = filters.status
    const res = await request.get('/freight-forwarders', { params })
    list.value = res.data?.list || []; total.value = res.data?.total || 0
  } catch (e) { console.error(e) } finally { loading.value = false }
}

const changePage = (p) => { if (p < 1 || p > totalPages.value) return; page.value = p; fetchList() }

const openCreateModal = () => {
  isEdit.value = false; editId.value = null
  Object.assign(form, { name: '', service_types: [], contact_person: '', contact_phone: '', email: '', address: '', remark: '', status: 'active' })
  showModal.value = true
}

const editItem = (item) => { isEdit.value = true; editId.value = item.id; Object.assign(form, { ...item, service_types: item.service_types || [] }); showModal.value = true }

const deleteItem = async (item) => {
  if (!confirm('确认删除该货代？')) return
  try { await request.delete(`/freight-forwarders/${item.id}`); fetchList() } catch (e) { console.error(e) }
}

const submitForm = async () => {
  try {
    if (isEdit.value) await request.put(`/freight-forwarders/${editId.value}`, form)
    else await request.post('/freight-forwarders', form)
    showModal.value = false; fetchList()
  } catch (e) { console.error(e) }
}

onMounted(() => { fetchList() })
</script>
