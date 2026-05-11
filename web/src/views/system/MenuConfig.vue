<template>
  <div class="p-6 space-y-6">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-slate-900">菜单配置</h1>
      <button @click="openModal()" class="px-4 py-2 bg-indigo-600 text-white rounded-xl shadow-sm hover:bg-indigo-700 transition-colors flex items-center gap-2">
        <Plus class="w-4 h-4" /> 新建菜单
      </button>
    </div>
    <div class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm">
      <p class="text-sm text-slate-500 mb-4">点击展开子菜单，编辑修改菜单属性</p>
      <div v-if="loading" class="text-center py-8 text-slate-400">加载中...</div>
      <div v-else class="space-y-2">
        <div v-for="menu in menus" :key="menu.id" class="border border-slate-200 rounded-xl overflow-hidden">
          <div class="p-4 bg-slate-50 flex items-center justify-between cursor-pointer hover:bg-slate-100 transition-colors" @click="toggleMenu(menu.id)">
            <div class="flex items-center gap-3">
              <GripVertical class="w-4 h-4 text-slate-400" />
              <span class="text-sm font-medium text-slate-900">{{ menu.label }}</span>
              <span class="text-xs text-slate-400">{{ menu.path || '父级菜单' }}</span>
              <span v-if="menu.icon" class="text-xs text-indigo-500">{{ menu.icon }}</span>
            </div>
            <div class="flex items-center gap-2">
              <button @click.stop="openModal(menu)" class="text-xs text-blue-600 hover:text-blue-800 px-2 py-1">编辑</button>
              <button @click.stop="handleDeleteMenu(menu.id)" class="text-xs text-red-500 hover:text-red-700 px-2 py-1">删除</button>
              <ChevronDown v-if="menu.children && menu.children.length" :class="['w-4 h-4 text-slate-400 transition-transform', openMenus[menu.id] ? 'rotate-180' : '']" />
            </div>
          </div>
          <div v-if="menu.children && openMenus[menu.id]" class="border-t border-slate-200">
            <div v-for="child in menu.children" :key="child.id" class="px-4 py-3 pl-12 flex items-center justify-between hover:bg-slate-50 transition-colors border-b border-slate-100 last:border-0">
              <div class="flex items-center gap-3">
                <GripVertical class="w-4 h-4 text-slate-300" />
                <span class="text-sm text-slate-700">{{ child.label }}</span>
                <span class="text-xs text-slate-400">{{ child.path }}</span>
              </div>
              <div class="flex gap-2">
                <button @click="openModal(child, menu)" class="text-xs text-blue-600 hover:text-blue-800 px-2 py-1">编辑</button>
                <button @click="handleDeleteMenu(child.id)" class="text-xs text-red-500 hover:text-red-700 px-2 py-1">删除</button>
              </div>
            </div>
            <div class="px-4 py-2 pl-12">
              <button @click="openModal(null, menu)" class="text-xs text-indigo-600 hover:text-indigo-800 flex items-center gap-1">
                <Plus class="w-3 h-3" /> 添加子菜单
              </button>
            </div>
          </div>
        </div>
      </div>
      <div v-if="!loading && menus.length === 0" class="text-center py-8 text-slate-400">暂无菜单配置</div>
    </div>

    <!-- Modal -->
    <div v-if="showModal" class="fixed inset-0 bg-black/40 flex items-center justify-center z-50" @click.self="showModal = false">
      <div class="bg-white p-6 rounded-2xl shadow-xl w-full max-w-md">
        <h3 class="text-lg font-semibold text-slate-900 mb-4">{{ editingId ? '编辑菜单' : (isChild ? '新建子菜单' : '新建菜单') }}</h3>
        <div class="space-y-4">
          <div>
            <label class="block text-sm font-medium text-slate-700 mb-1">菜单名称 <span class="text-red-500">*</span></label>
            <input v-model="form.label" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" />
          </div>
          <div>
            <label class="block text-sm font-medium text-slate-700 mb-1">路由路径</label>
            <input v-model="form.path" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" placeholder="如 /customers" />
          </div>
          <div>
            <label class="block text-sm font-medium text-slate-700 mb-1">图标名称</label>
            <input v-model="form.icon" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" placeholder="如 Users, FileText" />
          </div>
          <div>
            <label class="block text-sm font-medium text-slate-700 mb-1">排序号</label>
            <input v-model.number="form.sort" type="number" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" />
          </div>
          <div class="flex items-center gap-2">
            <input v-model="form.visible" type="checkbox" id="visible-check" class="rounded" />
            <label for="visible-check" class="text-sm text-slate-700">显示</label>
          </div>
        </div>
        <div class="flex justify-end gap-3 mt-6">
          <button @click="showModal = false" class="px-4 py-2 text-sm rounded-lg border border-slate-200 hover:bg-slate-50">取消</button>
          <button @click="submitForm" class="px-4 py-2 text-sm rounded-lg bg-indigo-600 text-white hover:bg-indigo-700">保存</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { Plus, GripVertical, ChevronDown } from 'lucide-vue-next'
import api from '@/api/index'

const loading = ref(false)
const menus = ref([])
const openMenus = reactive({})
const showModal = ref(false)
const editingId = ref(null)
const isChild = ref(false)
const parentMenu = ref(null)
const form = ref({ label: '', path: '', icon: '', sort: 0, visible: true })

const toggleMenu = (id) => { openMenus[id] = !openMenus[id] }

const fetchMenus = async () => {
  loading.value = true
  try {
    const res = await api.get('/dictionaries', { params: { type: 'menu_config', page: 1, size: 200 } })
    const raw = res.data?.list || res.list || []
    if (raw.length > 0) {
      menus.value = raw
    } else {
      // Default menu structure from sidebar
      menus.value = [
        { id: 'dashboard', label: '工作台', path: '/dashboard', icon: 'LayoutDashboard', sort: 1, visible: true },
        { id: 'dashboards', label: '数据仪表盘', path: '', icon: 'BarChart3', sort: 2, visible: true, children: [
          { id: 'd-mgmt', label: '经营决策仪表盘', path: '/dashboards/management', sort: 1, visible: true },
          { id: 'd-sales', label: '业务仪表盘', path: '/dashboards/sales', sort: 2, visible: true },
          { id: 'd-risk', label: '风险管控仪表盘', path: '/dashboards/risk', sort: 3, visible: true },
          { id: 'd-fin', label: '资金核算仪表盘', path: '/dashboards/finance', sort: 4, visible: true },
        ]},
        { id: 'customers', label: '客户管理', path: '', icon: 'Users', sort: 3, visible: true, children: [
          { id: 'c-list', label: '客户列表', path: '/customers', sort: 1, visible: true },
          { id: 'c-overseas', label: '海外客户', path: '/overseas-customers', sort: 2, visible: true },
          { id: 'c-supplier', label: '供应商', path: '/domestic-suppliers', sort: 3, visible: true },
          { id: 'c-factory', label: '工厂', path: '/factories', sort: 4, visible: true },
        ]},
        { id: 'contracts', label: '合同管理', path: '', icon: 'FileText', sort: 4, visible: true, children: [
          { id: 'ct-export', label: '出口销售合同', path: '/export-sales-contracts', sort: 1, visible: true },
          { id: 'ct-agency', label: '代理出口协议', path: '/agency-export-agreements', sort: 2, visible: true },
          { id: 'ct-purchase', label: '采购合同', path: '/purchase-contracts', sort: 3, visible: true },
        ]},
        { id: 'orders', label: '订单管理', path: '', icon: 'ShoppingCart', sort: 5, visible: true, children: [
          { id: 'o-list', label: '订单列表', path: '/orders', sort: 1, visible: true },
        ]},
        { id: 'finance', label: '财务管理', path: '', icon: 'Wallet', sort: 6, visible: true, children: [
          { id: 'f-coll', label: '收款管理', path: '/finance/collections', sort: 1, visible: true },
          { id: 'f-pay', label: '付款管理', path: '/finance/payments', sort: 2, visible: true },
          { id: 'f-inv', label: '发票管理', path: '/finance/invoices', sort: 3, visible: true },
        ]},
        { id: 'system', label: '系统管理', path: '', icon: 'Settings', sort: 10, visible: true, children: [
          { id: 's-user', label: '用户管理', path: '/users', sort: 1, visible: true },
          { id: 's-role', label: '角色管理', path: '/roles', sort: 2, visible: true },
        ]},
      ]
    }
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
}

const openModal = (item = null, parent = null) => {
  parentMenu.value = parent
  isChild.value = !!parent
  if (item) {
    editingId.value = item.id
    form.value = { label: item.label, path: item.path || '', icon: item.icon || '', sort: item.sort || 0, visible: item.visible !== false }
  } else {
    editingId.value = null
    form.value = { label: '', path: '', icon: '', sort: 0, visible: true }
  }
  showModal.value = true
}

const submitForm = async () => {
  if (!form.value.label.trim()) { alert('请输入菜单名称'); return }
  try {
    await api.post('/dictionaries', { type: 'menu_config', key: editingId.value || form.value.label, value: JSON.stringify({ ...form.value, parentId: parentMenu.value?.id || null }) })
    showModal.value = false
    fetchMenus()
  } catch (e) {
    alert('保存失败: ' + (e.message || '未知错误'))
  }
}

const handleDeleteMenu = async (id) => {
  if (!confirm('确定删除该菜单项？')) return
  try {
    await api.delete(`/dictionaries/${id}`)
    fetchMenus()
  } catch (e) {
    alert('删除失败')
  }
}

onMounted(fetchMenus)
</script>
