<template>
  <div class="p-6 space-y-6">
    <h1 class="text-2xl font-bold text-slate-900">个人中心</h1>

    <div class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm">
      <div class="flex items-center gap-6 mb-8">
        <div class="w-20 h-20 bg-indigo-100 rounded-2xl flex items-center justify-center">
          <span class="text-indigo-600 font-bold text-2xl">{{ authStore.userName?.charAt(0)?.toUpperCase() || 'U' }}</span>
        </div>
        <div>
          <h2 class="text-xl font-bold text-slate-900">{{ authStore.user?.name || authStore.userName || '用户' }}</h2>
          <p class="text-sm text-slate-500 mt-1">{{ roleText(authStore.user?.role) }} · {{ authStore.user?.email || '' }}</p>
          <p class="text-xs text-slate-400 mt-0.5">上次登录: {{ formatDate(authStore.user?.last_login_at) }}</p>
        </div>
      </div>

      <div class="grid grid-cols-1 md:grid-cols-2 gap-8">
        <!-- Basic Info -->
        <div>
          <div class="flex items-center justify-between mb-4">
            <h3 class="text-base font-semibold text-slate-900">基本信息</h3>
            <button v-if="!editingInfo" @click="startEditInfo" class="text-sm text-indigo-600 hover:text-indigo-700">编辑</button>
            <div v-else class="flex gap-2">
              <button @click="cancelEditInfo" class="text-sm text-slate-500 hover:text-slate-700">取消</button>
              <button @click="saveInfo" class="text-sm text-indigo-600 hover:text-indigo-700 font-medium">保存</button>
            </div>
          </div>

          <div v-if="!editingInfo" class="space-y-4">
            <div class="flex items-center justify-between py-2 border-b border-slate-50">
              <span class="text-sm text-slate-500">用户名</span>
              <span class="text-sm text-slate-900">{{ authStore.user?.username || '-' }}</span>
            </div>
            <div class="flex items-center justify-between py-2 border-b border-slate-50">
              <span class="text-sm text-slate-500">姓名</span>
              <span class="text-sm text-slate-900">{{ authStore.user?.name || '-' }}</span>
            </div>
            <div class="flex items-center justify-between py-2 border-b border-slate-50">
              <span class="text-sm text-slate-500">角色</span>
              <span class="text-sm text-slate-900">{{ roleText(authStore.user?.role) }}</span>
            </div>
            <div class="flex items-center justify-between py-2 border-b border-slate-50">
              <span class="text-sm text-slate-500">邮箱</span>
              <span class="text-sm text-slate-900">{{ authStore.user?.email || '-' }}</span>
            </div>
            <div class="flex items-center justify-between py-2">
              <span class="text-sm text-slate-500">手机号</span>
              <span class="text-sm text-slate-900">{{ authStore.user?.phone || '-' }}</span>
            </div>
          </div>

          <div v-else class="space-y-4">
            <div><label class="block text-sm font-medium text-slate-700 mb-1">姓名</label><input v-model="infoForm.name" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" /></div>
            <div><label class="block text-sm font-medium text-slate-700 mb-1">邮箱</label><input v-model="infoForm.email" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" /></div>
            <div><label class="block text-sm font-medium text-slate-700 mb-1">手机号</label><input v-model="infoForm.phone" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" /></div>
          </div>
        </div>

        <!-- Change Password -->
        <div>
          <h3 class="text-base font-semibold text-slate-900 mb-4">修改密码</h3>
          <div v-if="pwdMsg" :class="['mb-4 p-3 rounded-lg text-sm flex items-center gap-2', pwdSuccess ? 'bg-green-50 border border-green-200 text-green-600' : 'bg-red-50 border border-red-200 text-red-600']">
            <CheckCircle v-if="pwdSuccess" class="w-4 h-4 shrink-0" />
            <AlertCircle v-else class="w-4 h-4 shrink-0" />
            <span>{{ pwdMsg }}</span>
          </div>
          <div class="space-y-4">
            <div>
              <label class="block text-sm font-medium text-slate-700 mb-1">当前密码</label>
              <input v-model="passwordForm.old_password" type="password" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" placeholder="请输入当前密码" />
            </div>
            <div>
              <label class="block text-sm font-medium text-slate-700 mb-1">新密码</label>
              <input v-model="passwordForm.new_password" type="password" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" placeholder="至少6位" />
            </div>
            <div>
              <label class="block text-sm font-medium text-slate-700 mb-1">确认新密码</label>
              <input v-model="passwordForm.confirm_password" type="password" class="w-full px-3 py-2 rounded-lg border border-slate-200 focus:border-blue-500 focus:outline-none text-sm" placeholder="再次输入新密码" />
            </div>
            <button @click="changePassword" :disabled="pwdLoading" class="px-4 py-2 bg-indigo-600 text-white rounded-xl hover:bg-indigo-700 text-sm disabled:opacity-50">
              {{ pwdLoading ? '修改中...' : '修改密码' }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { reactive, ref } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { changePassword as changePasswordApi } from '@/api/auth'
import { CheckCircle, AlertCircle } from 'lucide-vue-next'

const authStore = useAuthStore()
const editingInfo = ref(false)
const pwdLoading = ref(false)
const pwdMsg = ref('')
const pwdSuccess = ref(false)

const infoForm = reactive({ name: '', email: '', phone: '' })
const passwordForm = reactive({ old_password: '', new_password: '', confirm_password: '' })

const roleMap = {
  admin: '系统管理员', sales: '业务员', finance: '财务', purchasing: '采购', factory: '工厂',
  agency: '代理', logistics_specialist: '物流专员', customs: '报关员', cashier: '出纳',
  accountant: '会计', approver: '审批员'
}
const roleText = (r) => roleMap[r] || r || '-'
const formatDate = (val) => val ? new Date(val).toLocaleString('zh-CN') : '-'

const startEditInfo = () => {
  infoForm.name = authStore.user?.name || ''
  infoForm.email = authStore.user?.email || ''
  infoForm.phone = authStore.user?.phone || ''
  editingInfo.value = true
}
const cancelEditInfo = () => { editingInfo.value = false }
const saveInfo = async () => {
  try {
    // Update user profile via API
    editingInfo.value = false
  } catch (e) { console.error(e) }
}

const changePassword = async () => {
  pwdMsg.value = ''
  if (!passwordForm.old_password) { pwdMsg.value = '请输入当前密码'; pwdSuccess.value = false; return }
  if (!passwordForm.new_password || passwordForm.new_password.length < 6) { pwdMsg.value = '新密码至少6位'; pwdSuccess.value = false; return }
  if (passwordForm.new_password !== passwordForm.confirm_password) { pwdMsg.value = '两次输入的密码不一致'; pwdSuccess.value = false; return }
  pwdLoading.value = true
  try {
    await changePasswordApi({ old_password: passwordForm.old_password, new_password: passwordForm.new_password })
    pwdMsg.value = '密码修改成功'
    pwdSuccess.value = true
    Object.assign(passwordForm, { old_password: '', new_password: '', confirm_password: '' })
  } catch (e) {
    pwdMsg.value = e?.message || '密码修改失败，请检查当前密码是否正确'
    pwdSuccess.value = false
  } finally {
    pwdLoading.value = false
  }
}
</script>
