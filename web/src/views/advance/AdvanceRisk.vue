<template>
  <div class="p-6 space-y-6">
    <h1 class="text-2xl font-bold text-slate-900">风险监控</h1>

    <!-- Warning List -->
    <div class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm">
      <h3 class="text-base font-semibold text-slate-900 mb-4">风险预警列表</h3>
      <div class="space-y-3">
        <div v-for="item in warnings" :key="item.id"
          class="flex items-start gap-4 p-4 rounded-xl border hover:bg-slate-50 transition-colors"
          :class="item.level === 'high' ? 'border-red-200 bg-red-50/30' : item.level === 'medium' ? 'border-amber-200 bg-amber-50/30' : 'border-slate-100'">
          <div :class="['w-10 h-10 rounded-xl flex items-center justify-center shrink-0', 
            item.level === 'high' ? 'bg-red-100' : item.level === 'medium' ? 'bg-amber-100' : 'bg-blue-100']">
            <AlertTriangle v-if="item.level === 'high'" class="w-5 h-5 text-red-600" />
            <AlertCircle v-else-if="item.level === 'medium'" class="w-5 h-5 text-amber-600" />
            <Info v-else class="w-5 h-5 text-blue-600" />
          </div>
          <div class="flex-1">
            <div class="flex items-center gap-2">
              <p class="text-sm font-medium text-slate-900">{{ item.title }}</p>
              <span :class="['rounded-full px-2 py-0.5 text-xs font-medium', 
                item.level === 'high' ? 'bg-red-100 text-red-700' : item.level === 'medium' ? 'bg-amber-100 text-amber-700' : 'bg-blue-100 text-blue-700']">
                {{ item.level === 'high' ? '高风险' : item.level === 'medium' ? '中风险' : '低风险' }}
              </span>
            </div>
            <p class="text-xs text-slate-500 mt-1">{{ item.desc }}</p>
          </div>
          <span class="text-xs text-slate-400 whitespace-nowrap">{{ item.time }}</span>
        </div>
      </div>
    </div>

    <!-- Risk Distribution -->
    <div class="bg-white p-6 rounded-2xl border border-slate-100 shadow-sm">
      <h3 class="text-base font-semibold text-slate-900 mb-4">风险分布图</h3>
      <div class="space-y-4">
        <div v-for="item in distribution" :key="item.label">
          <div class="flex items-center justify-between mb-1.5">
            <div class="flex items-center gap-2">
              <div :class="['w-3 h-3 rounded-full', item.dotColor]"></div>
              <span class="text-sm text-slate-600">{{ item.label }}</span>
            </div>
            <span class="text-sm font-medium text-slate-900">{{ item.count }} 笔 ({{ item.percent }}%)</span>
          </div>
          <div class="w-full bg-slate-100 rounded-full h-3">
            <div :class="['h-3 rounded-full transition-all', item.barColor]" :style="{ width: item.percent + '%' }"></div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { AlertTriangle, AlertCircle, Info } from 'lucide-vue-next'

const warnings = ref([
  { id: 1, level: 'high', title: '客户A逾期垫资', desc: '垫资金额 ¥50万，已逾期15天，请及时处理', time: '10分钟前' },
  { id: 2, level: 'high', title: '订单ORD-0045回款异常', desc: '超过预计回款日30天，存在坏账风险', time: '1小时前' },
  { id: 3, level: 'medium', title: '客户B信用额度预警', desc: '已使用额度85%，建议关注', time: '2小时前' },
  { id: 4, level: 'medium', title: '合同CT-018即将到期', desc: '垫资到期日还有7天，请及时跟进回收', time: '3小时前' },
  { id: 5, level: 'low', title: '供应商C交货延迟', desc: '延迟5天，可能影响回款周期', time: '5小时前' },
])

const distribution = ref([
  { label: '低风险', count: 85, percent: 68, dotColor: 'bg-emerald-500', barColor: 'bg-emerald-500' },
  { label: '中风险', count: 28, percent: 22, dotColor: 'bg-amber-500', barColor: 'bg-amber-500' },
  { label: '高风险', count: 12, percent: 10, dotColor: 'bg-red-500', barColor: 'bg-red-500' },
])
</script>
