<template>
  <div class="p-6 space-y-6">
    <!-- 页面标题栏 -->
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-slate-900">海外客户管理</h1>
      <button @click="openCreateModal" class="px-4 py-2 bg-indigo-600 text-white rounded-xl shadow-sm hover:bg-indigo-700 transition-colors flex items-center gap-2">
        <Plus class="w-4 h-4" /> 新建海外客户
      </button>
    </div>

    <!-- 筛选栏 -->
    <div class="bg-white p-4 rounded-2xl border border-slate-100 shadow-sm">
      <div class="flex flex-wrap items-center gap-4">
        <div class="relative flex-1 min-w-[200px]">
          <Search class="w-4 h-4 absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" />
          <input v-model="filters.keyword" @input="onSearch" placeholder="搜索客户名称/编号..." class="w-full pl-10 pr-4 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" />
        </div>
        <select v-model="filters.region" @change="fetchList" class="px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm text-slate-600">
          <option value="">全部区域</option>
          <option value="asia">亚洲</option>
          <option value="europe">欧洲</option>
          <option value="americas">美洲</option>
          <option value="africa">非洲</option>
          <option value="oceania">大洋洲</option>
        </select>
        <select v-model="filters.status" @change="fetchList" class="px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm text-slate-600">
          <option value="">全部状态</option>
          <option value="active">活跃</option>
          <option value="frozen">冻结</option>
          <option value="inactive">停用</option>
          <option value="blacklisted">黑名单</option>
        </select>
        <select v-model="filters.credit_level" @change="fetchList" class="px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm text-slate-600">
          <option value="">全部信用等级</option>
          <option value="excellent">优秀</option>
          <option value="good">良好</option>
          <option value="normal">一般</option>
          <option value="warning">警告</option>
          <option value="danger">危险</option>
        </select>
      </div>
    </div>

    <!-- 数据表格 -->
    <div class="bg-white rounded-2xl border border-slate-100 shadow-sm overflow-hidden">
      <div v-if="loading" class="flex items-center justify-center py-20">
        <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-indigo-600"></div>
      </div>
      <table v-else class="w-full">
        <thead class="bg-slate-50">
          <tr>
            <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase tracking-wider">编号</th>
            <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase tracking-wider">名称</th>
            <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase tracking-wider">英文名</th>
            <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase tracking-wider">国家</th>
            <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase tracking-wider">区域</th>
            <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase tracking-wider">信用等级</th>
            <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase tracking-wider">联系人</th>
            <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase tracking-wider">状态</th>
            <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase tracking-wider">操作</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-100">
          <tr v-for="item in list" :key="item.id" class="hover:bg-slate-50 transition-colors">
            <td class="px-6 py-4 text-sm text-slate-900 font-medium">{{ item.code }}</td>
            <td class="px-6 py-4 text-sm text-slate-700">{{ item.name }}</td>
            <td class="px-6 py-4 text-sm text-slate-600">{{ item.english_name || '-' }}</td>
            <td class="px-6 py-4 text-sm text-slate-600">{{ item.country || '-' }}</td>
            <td class="px-6 py-4 text-sm text-slate-600">{{ item.region || '-' }}</td>
            <td class="px-6 py-4">
              <span :class="creditLevelClass(item.credit_level)" class="inline-flex px-2.5 py-0.5 rounded-full text-xs font-medium">
                {{ creditLevelText(item.credit_level) }}
              </span>
            </td>
            <td class="px-6 py-4 text-sm text-slate-600">{{ item.contact_person || '-' }}</td>
            <td class="px-6 py-4">
              <span :class="statusClass(item.status)" class="inline-flex px-2.5 py-0.5 rounded-full text-xs font-medium">
                {{ statusText(item.status) }}
              </span>
            </td>
            <td class="px-6 py-4 text-sm">
              <div class="flex items-center gap-2">
                <button @click="viewItem(item)" class="text-indigo-600 hover:text-indigo-800">查看</button>
                <button @click="editItem(item)" class="text-blue-600 hover:text-blue-800">编辑</button>
                <button v-if="item.status === 'active'" @click="freezeItem(item)" class="text-orange-600 hover:text-orange-800">冻结</button>
              </div>
            </td>
          </tr>
          <tr v-if="!loading && list.length === 0">
            <td colspan="9" class="px-6 py-12 text-center text-slate-400">暂无数据</td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- 分页 -->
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
          <h2 class="text-lg font-semibold text-slate-900">{{ isEdit ? '编辑海外客户' : '新建海外客户' }}</h2>
        </div>
        <div class="p-6 space-y-4">
          <div class="grid grid-cols-2 gap-4">
            <div>
              <label class="block text-sm font-medium text-slate-700 mb-1">客户编号</label>
              <input v-model="form.code" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" placeholder="自动生成" />
            </div>
            <div>
              <label class="block text-sm font-medium text-slate-700 mb-1">客户名称 <span class="text-red-500">*</span></label>
              <input v-model="form.name" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" placeholder="请输入客户名称" />
            </div>
            <div>
              <label class="block text-sm font-medium text-slate-700 mb-1">英文名</label>
              <input v-model="form.english_name" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" placeholder="请输入英文名" />
            </div>
            <div>
              <label class="block text-sm font-medium text-slate-700 mb-1">国家 <span class="text-red-500">*</span></label>
              <input v-model="form.country" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" placeholder="请输入国家" />
            </div>
            <div>
              <label class="block text-sm font-medium text-slate-700 mb-1">区域</label>
              <select v-model="form.region" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm">
                <option value="asia">亚洲</option>
                <option value="europe">欧洲</option>
                <option value="americas">美洲</option>
                <option value="africa">非洲</option>
                <option value="oceania">大洋洲</option>
              </select>
            </div>
            <div>
              <label class="block text-sm font-medium text-slate-700 mb-1">信用等级</label>
              <select v-model="form.credit_level" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm">
                <option value="excellent">优秀</option>
                <option value="good">良好</option>
                <option value="normal">一般</option>
                <option value="warning">警告</option>
                <option value="danger">危险</option>
              </select>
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
          </div>
          <div>
            <label class="block text-sm font-medium text-slate-700 mb-1">备注</label>
            <textarea v-model="form.remark" rows="3" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" placeholder="请输入备注"></textarea>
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
import { useRouter } from 'vue-router'
import { Plus, Search } from 'lucide-vue-next'
import request from '@/api'

const router = useRouter()
const loading = ref(false)
const list = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const showModal = ref(false)
const isEdit = ref(false)
const editId = ref(null)

const filters = reactive({ keyword: '', region: '', status: '', credit_level: '' })

const form = reactive({
  code: '', name: '', english_name: '', country: '', region: 'asia',
  credit_level: 'normal', status: 'active', contact_person: '',
  contact_phone: '', email: '', address: '', remark: ''
})

const totalPages = computed(() => Math.ceil(total.value / pageSize.value) || 1)

const creditLevelMap = {
  excellent: { text: '优秀', class: 'bg-green-100 text-green-700' },
  good: { text: '良好', class: 'bg-blue-100 text-blue-700' },
  normal: { text: '一般', class: 'bg-slate-100 text-slate-600' },
  warning: { text: '警告', class: 'bg-orange-100 text-orange-700' },
  danger: { text: '危险', class: 'bg-red-100 text-red-700' }
}

const statusMap = {
  active: { text: '活跃', class: 'bg-green-100 text-green-700' },
  frozen: { text: '冻结', class: 'bg-blue-100 text-blue-700' },
  inactive: { text: '停用', class: 'bg-slate-100 text-slate-600' },
  blacklisted: { text: '黑名单', class: 'bg-red-100 text-red-700' }
}

const creditLevelClass = (level) => creditLevelMap[level]?.class || 'bg-slate-100 text-slate-600'
const creditLevelText = (level) => creditLevelMap[level]?.text || level
const statusClass = (status) => statusMap[status]?.class || 'bg-slate-100 text-slate-600'
const statusText = (status) => statusMap[status]?.text || status

let searchTimer = null
const onSearch = () => {
  clearTimeout(searchTimer)
  searchTimer = setTimeout(() => { page.value = 1; fetchList() }, 300)
}

const fetchList = async () => {
  loading.value = true
  try {
    const params = { page: page.value, size: pageSize.value }
    if (filters.keyword) params.keyword = filters.keyword
    if (filters.region) params.region = filters.region
    if (filters.status) params.status = filters.status
    if (filters.credit_level) params.credit_level = filters.credit_level
    const res = await request.get('/overseas-customers', { params })
    list.value = res.data?.list || []
    total.value = res.data?.total || 0
  } catch (e) {
    console.error('获取海外客户列表失败:', e)
  } finally {
    loading.value = false
  }
}

const changePage = (p) => {
  if (p < 1 || p > totalPages.value) return
  page.value = p
  fetchList()
}

const openCreateModal = () => {
  isEdit.value = false
  editId.value = null
  Object.assign(form, { code: '', name: '', english_name: '', country: '', region: 'asia', credit_level: 'normal', status: 'active', contact_person: '', contact_phone: '', email: '', address: '', remark: '' })
  showModal.value = true
}

const editItem = (item) => {
  isEdit.value = true
  editId.value = item.id
  Object.assign(form, { ...item })
  showModal.value = true
}

const viewItem = (item) => {
  router.push(`/overseas-customers/${item.id}`)
}

const freezeItem = async (item) => {
  if (!confirm('确认冻结该客户？')) return
  try {
    await request.put(`/overseas-customers/${item.id}`, { ...item, status: 'frozen' })
    fetchList()
  } catch (e) {
    console.error('冻结客户失败:', e)
  }
}

const submitForm = async () => {
  try {
    if (isEdit.value) {
      await request.put(`/overseas-customers/${editId.value}`, form)
    } else {
      await request.post('/overseas-customers', form)
    }
    showModal.value = false
    fetchList()
  } catch (e) {
    console.error('保存海外客户失败:', e)
  }
}

onMounted(() => { fetchList() })
</script>
