<template>
  <header class="h-16 bg-white border-b border-slate-100 flex items-center justify-between px-6 shrink-0">
    <div class="flex items-center gap-2 text-sm text-slate-500">
      <span>首页</span>
      <span v-if="currentRoute?.meta?.title">/ {{ currentRoute.meta.title }}</span>
    </div>
    <div class="flex items-center gap-4">
      <button class="p-2 text-slate-400 hover:text-slate-600 hover:bg-slate-50 rounded-lg transition-colors">
        <Bell class="w-5 h-5" />
      </button>
      <div class="relative" ref="userMenuRef">
        <button
          @click="showUserMenu = !showUserMenu"
          class="flex items-center gap-2 text-sm text-slate-600 hover:bg-slate-50 rounded-lg px-3 py-2 transition-colors"
        >
          <div class="w-8 h-8 bg-indigo-100 rounded-full flex items-center justify-center">
            <span class="text-indigo-600 font-medium text-xs">{{ authStore.userName?.charAt(0)?.toUpperCase() || 'U' }}</span>
          </div>
          <span>{{ authStore.userName || '用户' }}</span>
          <ChevronDown class="w-4 h-4" />
        </button>
        <div
          v-if="showUserMenu"
          class="absolute right-0 top-full mt-2 w-48 bg-white rounded-xl border border-slate-200 shadow-lg py-2 z-50"
        >
          <router-link to="/profile" class="flex items-center gap-2 px-4 py-2 text-sm text-slate-600 hover:bg-slate-50">
            <User class="w-4 h-4" /> 个人中心
          </router-link>
          <button @click="handleLogout" class="flex items-center gap-2 px-4 py-2 text-sm text-red-600 hover:bg-red-50 w-full">
            <LogOut class="w-4 h-4" /> 退出登录
          </button>
        </div>
      </div>
    </div>
  </header>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { Bell, ChevronDown, User, LogOut } from 'lucide-vue-next'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const showUserMenu = ref(false)
const userMenuRef = ref(null)

const currentRoute = computed(() => route)

async function handleLogout() {
  await authStore.logout()
  router.push('/login')
}

function handleClickOutside(e) {
  if (userMenuRef.value && !userMenuRef.value.contains(e.target)) {
    showUserMenu.value = false
  }
}

onMounted(() => document.addEventListener('click', handleClickOutside))
onUnmounted(() => document.removeEventListener('click', handleClickOutside))
</script>
