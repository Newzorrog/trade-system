<template>
  <div class="p-6 space-y-6">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-slate-900">用户管理</h1>
      <button @click="openCreateModal" class="px-4 py-2 bg-indigo-600 text-white rounded-xl shadow-sm hover:bg-indigo-700 transition-colors flex items-center gap-2">
        <Plus class="w-4 h-4" /> 新建用户
      </button>
    </div>

    <div class="bg-white p-4 rounded-2xl border border-slate-100 shadow-sm">
      <div class="flex flex-wrap items-center gap-4">
        <div class="relative flex-1 min-w-[200px]">
          <Search class="w-4 h-4 absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" />
          <input v-model="filters.keyword" @input="onSearch" placeholder="搜索用户名/姓名..." class="w-full pl-10 pr-4 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" />
        </div>
        <select v-model="filters.role" @change="fetchList" class="px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm text-slate-600">
          <option value="">全部角色</option>
          <option value="admin">管理员</option>
          <option value="sales">业务员</option>
          <option value="finance">财务</option>
          <option value="purchasing">采购</option>
          <option value="factory">工厂</option>
          <option value="agency">代理</option>
          <option value="logistics_specialist">物流</option>
          <option value="customs">报关</option>
          <option value="cashier">出纳</option>
          <option value="accountant">会计</option>
          <option value="approver">审批</option>
        </select>
        <select v-model="filters.status" @change="fetchList" class="px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm text-slate-600">
          <option value="">全部状态</option>
          <option value="active">启用</option>
          <option value="frozen">冻结</option>
          <option value="inactive">停用</option>
        </select>
      </div>
    </div>

    <div class="bg-white rounded-2xl border border-slate-100 shadow-sm overflow-hidden">
      <div v-if="loading" class="flex items-center justify-center py-20">
        <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-indigo-600"></div>
      </div>
      <table v-else class="w-full">
        <thead class="bg-slate-50"><tr>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">用户名</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">姓名</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">角色</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">手机号</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">邮箱</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">状态</th>
          <th class="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">操作</th>
        </tr></thead>
        <tbody class="divide-y divide-slate-100">
          <tr v-for="item in list" :key="item.id" class="hover:bg-slate-50 transition-colors">
            <td class="px-6 py-4 text-sm text-slate-900 font-medium">{{ item.username }}</td>
            <td class="px-6 py-4 text-sm text-slate-700">{{ item.name }}</td>
            <td class="px-6 py-4"><span class="bg-indigo-100 text-indigo-700 inline-flex px-2.5 py-0.5 rounded-full text-xs font-medium">{{ roleText(item.role) }}</span></td>
            <td class="px-6 py-4 text-sm text-slate-600">{{ item.phone || '-' }}</td>
            <td class="px-6 py-4 text-sm text-slate-600">{{ item.email || '-' }}</td>
            <td class="px-6 py-4">
              <span :class="item.status === 'active' ? 'bg-green-100 text-green-700' : item.status === 'frozen' ? 'bg-amber-100 text-amber-700' : 'bg-slate-100 text-slate-600'" class="inline-flex px-2.5 py-0.5 rounded-full text-xs font-medium">
                {{ item.status === 'active' ? '启用' : item.status === 'frozen' ? '冻结' : '停用' }}
              </span>
            </td>
            <td class="px-6 py-4 text-sm"><div class="flex items-center gap-2">
              <button @click="editItem(item)" class="text-blue-600 hover:text-blue-800">编辑</button>
              <button @click="toggleStatus(item)" :class="item.status === 'active' ? 'text-amber-600 hover:text-amber-800' : 'text-green-600 hover:text-green-800'">
                {{ item.status === 'active' ? '冻结' : '启用' }}
              </button>
              <button @click="deleteItem(item)" class="text-red-600 hover:text-red-800">删除</button>
            </div></td>
          </tr>
          <tr v-if="!loading && list.length === 0"><td colspan="7" class="px-6 py-12 text-center text-slate-400">暂无数据</td></tr>
        </tbody>
      </table>
    </div>

    <div class="flex justify-between items-center">
      <span class="text-sm text-slate-500">共 {{ total }} 条记录</span>
      <div class="flex items-center gap-2">
        <button @click="changePage(page - 1)" :disabled="page <= 1" class="px-3 py-1.5 rounded-lg border border-slate-200 text-sm hover:bg-slate-50 disabled:opacity-50">上一页</button>
        <span class="px-3 py-1.5 text-sm text-slate-700">{{ page }} / {{ totalPages }}</span>
        <button @click="changePage(page + 1)" :disabled="page >= totalPages" class="px-3 py-1.5 rounded-lg border border-slate-200 text-sm hover:bg-slate-50 disabled:opacity-50">下一页</button>
      </div>
    </div>

    <!-- Modal -->
    <div v-if="showModal" class="fixed inset-0 z-50 flex items-center justify-center">
      <div class="absolute inset-0 bg-black/50" @click="showModal = false"></div>
      <div class="relative bg-white rounded-2xl shadow-xl w-full max-w-lg max-h-[90vh] overflow-y-auto">
        <div class="p-6 border-b border-slate-100"><h2 class="text-lg font-semibold text-slate-900">{{ isEdit ? '编辑用户' : '新建用户' }}</h2></div>
        <div class="p-6 space-y-4">
          <div><label class="block text-sm font-medium text-slate-700 mb-1">用户名 <span class="text-red-500">*</span></label><input v-model="form.username" :disabled="isEdit" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm disabled:bg-slate-50" /></div>
          <div v-if="!isEdit"><label class="block text-sm font-medium text-slate-700 mb-1">密码 <span class="text-red-500">*</span></label><input v-model="form.password" type="password" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" placeholder="至少6位" /></div>
          <div><label class="block text-sm font-medium text-slate-700 mb-1">姓名 <span class="text-red-500">*</span></label><input v-model="form.name" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" /></div>
          <div><label class="block text-sm font-medium text-slate-700 mb-1">角色 <span class="text-red-500">*</span></label>
            <select v-model="form.role" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm">
              <option value="admin">管理员</option><option value="sales">业务员</option><option value="finance">财务</option>
              <option value="purchasing">采购</option><option value="factory">工厂</option><option value="agency">代理</option>
              <option value="logistics_specialist">物流</option><option value="customs">报关</option><option value="cashier">出纳</option>
              <option value="accountant">会计</option><option value="approver">审批</option>
            </select>
          </div>
          <div><label class="block text-sm font-medium text-slate-700 mb-1">手机号</label><input v-model="form.phone" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" /></div>
          <div><label class="block text-sm font-medium text-slate-700 mb-1">邮箱</label><input v-model="form.email" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" /></div>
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
import { userApi } from '@/api/modules'

const loading = ref(false)
const list = ref([]), total = ref(0), page = ref(1), pageSize = ref(20)
const showModal = ref(false), isEdit = ref(false), editId = ref(null)
const filters = reactive({ keyword: '', role: '', status: '' })
const form = reactive({ username: '', password: '', name: '', role: 'sales', phone: '', email: '' })
const totalPages = computed(() => Math.ceil(total.value / pageSize.value) || 1)

const roleMap = {
  admin: '管理员', sales: '业务员', finance: '财务', purchasing: '采购', factory: '工厂',
  agency: '代理', logistics_specialist: '物流', customs: '报关', cashier: '出纳',
  accountant: '会计', approver: '审批'
}
const roleText = (r) => roleMap[r] || r

let searchTimer = null
const onSearch = () => { clearTimeout(searchTimer); searchTimer = setTimeout(() => { page.value = 1; fetchList() }, 300) }

const fetchList = async () => {
  loading.value = true
  try {
    const params = { page: page.value, size: pageSize.value }
    if (filters.keyword) params.keyword = filters.keyword
    if (filters.role) params.type = filters.role
    if (filters.status) params.status = filters.status
    const res = await userApi.getList(params)
    list.value = res.data?.list || []
    total.value = res.data?.total || 0
  } catch (e) { console.error(e) } finally { loading.value = false }
}

const changePage = (p) => { if (p < 1 || p > totalPages.value) return; page.value = p; fetchList() }

const openCreateModal = () => {
  isEdit.value = false; editId.value = null
  Object.assign(form, { username: '', password: '', name: '', role: 'sales', phone: '', email: '' })
  showModal.value = true
}

const editItem = (item) => {
  isEdit.value = true; editId.value = item.id
  Object.assign(form, { ...item, password: '' })
  showModal.value = true
}

const toggleStatus = async (item) => {
  const newStatus = item.status === 'active' ? 'frozen' : 'active'
  const action = newStatus === 'frozen' ? '冻结' : '启用'
  if (!confirm(`确认${action}用户 ${item.name}？`)) return
  try { await userApi.update(item.id, { status: newStatus }); fetchList() } catch (e) { console.error(e) }
}

const deleteItem = async (item) => {
  if (!confirm(`确认删除用户 ${item.name}？此操作不可恢复！`)) return
  try { await userApi.remove(item.id); fetchList() } catch (e) { console.error(e) }
}

const submitForm = async () => {
  if (!form.username || !form.name || !form.role) return alert('请填写必填字段')
  if (!isEdit.value && !form.password) return alert('请设置密码')
  try {
    if (isEdit.value) await userApi.update(editId.value, form)
    else await userApi.create(form)
    showModal.value = false; fetchList()
  } catch (e) { console.error(e) }
}

onMounted(() => fetchList())
</script>
