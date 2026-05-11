<template>
  <div class="min-h-screen bg-slate-50 flex items-center justify-center">
    <div class="w-full max-w-md">
      <div class="bg-white p-8 rounded-2xl border border-slate-100 shadow-sm">
        <div class="text-center mb-8">
          <div class="w-12 h-12 bg-indigo-600 rounded-xl flex items-center justify-center mx-auto mb-4">
            <Globe class="w-7 h-7 text-white" />
          </div>
          <h1 class="text-2xl font-bold text-slate-900">进出口贸易管理系统</h1>
          <p class="text-sm text-slate-500 mt-1">请登录您的账户</p>
        </div>

        <div v-if="errorMsg" class="mb-4 p-3 rounded-lg bg-red-50 border border-red-200 text-sm text-red-600 flex items-center gap-2">
          <AlertCircle class="w-4 h-4 shrink-0" />
          <span>{{ errorMsg }}</span>
        </div>

        <form @submit.prevent="handleLogin" class="space-y-5">
          <div>
            <label class="block text-sm font-medium text-slate-700 mb-1.5">用户名</label>
            <input
              v-model="form.username"
              type="text"
              placeholder="请输入用户名"
              class="w-full border border-slate-200 rounded-lg px-4 py-2.5 focus:border-indigo-500 focus:ring-2 focus:ring-indigo-100 focus:outline-none transition-colors text-sm"
              :class="{ 'border-red-300': errors.username }"
            />
            <p v-if="errors.username" class="mt-1 text-xs text-red-500">{{ errors.username }}</p>
          </div>
          <div>
            <label class="block text-sm font-medium text-slate-700 mb-1.5">密码</label>
            <input
              v-model="form.password"
              type="password"
              placeholder="请输入密码"
              class="w-full border border-slate-200 rounded-lg px-4 py-2.5 focus:border-indigo-500 focus:ring-2 focus:ring-indigo-100 focus:outline-none transition-colors text-sm"
              :class="{ 'border-red-300': errors.password }"
            />
            <p v-if="errors.password" class="mt-1 text-xs text-red-500">{{ errors.password }}</p>
          </div>
          <div class="flex items-center justify-between">
            <label class="flex items-center gap-2 text-sm text-slate-600 cursor-pointer">
              <input type="checkbox" v-model="form.remember" class="rounded border-slate-300 text-indigo-600 focus:ring-indigo-500" />
              记住我
            </label>
          </div>
          <button
            type="submit"
            :disabled="loading"
            class="w-full bg-indigo-600 text-white rounded-xl px-4 py-2.5 text-sm font-medium hover:bg-indigo-700 transition-colors disabled:opacity-50 shadow-lg shadow-indigo-200"
          >
            <span v-if="loading" class="flex items-center justify-center gap-2">
              <svg class="animate-spin h-4 w-4" viewBox="0 0 24 24"><circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" fill="none"/><path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"/></svg>
              登录中...
            </span>
            <span v-else>登 录</span>
          </button>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { Globe, AlertCircle } from 'lucide-vue-next'

const router = useRouter()
const authStore = useAuthStore()
const loading = ref(false)
const errorMsg = ref('')
const errors = reactive({ username: '', password: '' })

const form = reactive({
  username: '',
  password: '',
  remember: false
})

function validate() {
  errors.username = ''
  errors.password = ''
  errorMsg.value = ''
  let valid = true
  if (!form.username.trim()) { errors.username = '请输入用户名'; valid = false }
  if (!form.password) { errors.password = '请输入密码'; valid = false }
  return valid
}

async function handleLogin() {
  if (!validate()) return
  loading.value = true
  errorMsg.value = ''
  try {
    await authStore.login(form.username, form.password)
    router.push('/dashboard')
  } catch (e) {
    const msg = e?.message || e?.msg || ''
    if (msg.includes('401') || msg.includes('密码')) {
      errorMsg.value = '用户名或密码错误'
    } else if (msg.includes('403') || msg.includes('冻结')) {
      errorMsg.value = '账户已被冻结或停用'
    } else if (msg.includes('Network') || msg.includes('network')) {
      errorMsg.value = '无法连接服务器，请检查网络'
    } else {
      errorMsg.value = msg || '登录失败，请稍后重试'
    }
  } finally {
    loading.value = false
  }
}
</script>
