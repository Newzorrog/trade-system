<template>
  <div class="p-6 space-y-6">
    <h1 class="text-2xl font-bold text-slate-900">物流跟踪</h1>

    <!-- Tracking Cards -->
    <div class="space-y-4">
      <div v-for="item in trackings" :key="item.id" class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm">
        <div class="flex items-center justify-between mb-4">
          <div>
            <h3 class="text-base font-semibold text-slate-900">{{ item.bookingNo }} - {{ item.vessel }}</h3>
            <p class="text-sm text-slate-500">{{ item.route }}</p>
          </div>
          <span :class="['rounded-full px-3 py-1 text-xs font-medium', statusClass(item.status)]">{{ statusText(item.status) }}</span>
        </div>

        <!-- Status Indicator -->
        <div class="flex items-center gap-2 mb-4">
          <div v-for="(step, idx) in steps" :key="idx" class="flex-1 flex items-center">
            <div class="flex-1 flex flex-col items-center">
              <div :class="[
                'w-8 h-8 rounded-full flex items-center justify-center text-xs font-bold border-2 transition-colors',
                idx <= currentStep(item.status) ? 'bg-indigo-600 border-indigo-600 text-white' : 'bg-white border-slate-200 text-slate-400'
              ]">{{ idx + 1 }}</div>
              <span class="text-xs mt-1" :class="idx <= currentStep(item.status) ? 'text-indigo-600 font-medium' : 'text-slate-400'">{{ step }}</span>
            </div>
            <div v-if="idx < steps.length - 1" :class="['flex-1 h-0.5', idx < currentStep(item.status) ? 'bg-indigo-600' : 'bg-slate-200']"></div>
          </div>
        </div>

        <!-- Timeline -->
        <div class="border-t border-slate-100 pt-4">
          <h4 class="text-sm font-medium text-slate-700 mb-3">跟踪记录</h4>
          <div class="space-y-3">
            <div v-for="(log, idx) in item.logs" :key="idx" class="flex items-start gap-3">
              <div class="flex flex-col items-center">
                <div :class="['w-2.5 h-2.5 rounded-full mt-1.5', idx === 0 ? 'bg-indigo-600' : 'bg-slate-300']"></div>
                <div v-if="idx < item.logs.length - 1" class="w-px h-6 bg-slate-200"></div>
              </div>
              <div>
                <p class="text-sm text-slate-900">{{ log.text }}</p>
                <p class="text-xs text-slate-400">{{ log.time }}</p>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'

const steps = ['已订舱', '已确认', '已出发', '已到达']

function currentStep(status) {
  const map = { booking: 0, confirmed: 1, departed: 2, arrived: 3 }
  return map[status] ?? 0
}

const statusMap = { booking: '订舱中', confirmed: '已确认', departed: '已出发', arrived: '已到达' }
const statusStyle = { booking: 'bg-amber-50 text-amber-700', confirmed: 'bg-blue-50 text-blue-700', departed: 'bg-indigo-50 text-indigo-700', arrived: 'bg-emerald-50 text-emerald-700' }
function statusText(s) { return statusMap[s] || s }
function statusClass(s) { return statusStyle[s] || 'bg-slate-50 text-slate-700' }

const trackings = ref([
  {
    id: 1, bookingNo: 'BK-2024-001', vessel: 'COSCO SHIPPING', route: '上海 → 洛杉矶', status: 'departed',
    logs: [
      { text: '船舶已从上海港出发', time: '2024-01-15 08:00' },
      { text: '订舱确认', time: '2024-01-10 14:30' },
      { text: '提交订舱申请', time: '2024-01-08 09:00' },
    ]
  },
  {
    id: 2, bookingNo: 'BK-2024-002', vessel: 'MAERSK ELBA', route: '深圳 → 鹿特丹', status: 'confirmed',
    logs: [
      { text: '订舱确认，等待出发', time: '2024-01-14 16:00' },
      { text: '提交订舱申请', time: '2024-01-12 10:00' },
    ]
  },
  {
    id: 3, bookingNo: 'BK-2024-003', vessel: 'CMA CGM MARCO POLO', route: '宁波 → 汉堡', status: 'arrived',
    logs: [
      { text: '货物已到达汉堡港', time: '2024-01-18 06:00' },
      { text: '船舶到达目的港', time: '2024-01-17 22:00' },
      { text: '船舶从宁波港出发', time: '2024-01-05 08:00' },
      { text: '订舱确认', time: '2024-01-02 14:00' },
    ]
  },
])
</script>
