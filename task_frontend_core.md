# 前端核心任务 - 登录页+主布局+路由+API层+工作台

## 上下文
项目路径: c:/Users/newzo/CodeBuddy/20260509103916/web/
接口规范: c:/Users/newzo/CodeBuddy/20260509103916/API_SPEC.md

## 你的任务
创建Vue3前端项目的基础架构。

### 1. 项目初始化
在 c:/Users/newzo/CodeBuddy/20260509103916/ 目录下:
```
npm create vite@latest web -- --template vue
cd web
npm install vue-router@4 pinia axios tailwindcss postcss autoprefixer lucide-vue-next
npx tailwindcss init -p
```

如果npm create有问题，手动创建项目结构:
```
web/
├── index.html
├── package.json
├── vite.config.js
├── tailwind.config.js
├── postcss.config.js
├── src/
│   ├── main.js
│   ├── App.vue
│   ├── style.css
│   ├── api/
│   │   ├── index.js        (axios实例+拦截器)
│   │   ├── auth.js         (认证API)
│   │   ├── dashboard.js    (仪表盘API)
│   │   ├── customer.js     (客户API)
│   │   ├── supplier.js
│   │   ├── factory.js
│   │   ├── agency.js
│   │   ├── product.js
│   │   ├── contract.js     (合同相关API)
│   │   ├── order.js
│   │   ├── finance.js      (财务相关API)
│   │   ├── advance.js
│   │   ├── settlement.js
│   │   ├── taxRefund.js
│   │   ├── logistics.js
│   │   ├── customs.js
│   │   └── system.js       (系统管理API)
│   ├── stores/
│   │   ├── auth.js         (用户状态)
│   │   └── app.js          (应用状态)
│   ├── router/
│   │   └── index.js        (路由配置)
│   ├── layouts/
│   │   └── MainLayout.vue  (侧边栏+顶部栏+内容区)
│   ├── views/
│   │   ├── Login.vue
│   │   └── Dashboard.vue
│   └── components/
│       ├── Sidebar.vue
│       └── Header.vue
```

### 2. 关键文件内容

#### package.json
```json
{
  "name": "trade-system-web",
  "private": true,
  "version": "1.0.0",
  "type": "module",
  "scripts": {
    "dev": "vite",
    "build": "vite build",
    "preview": "vite preview"
  },
  "dependencies": {
    "vue": "^3.4.0",
    "vue-router": "^4.3.0",
    "pinia": "^2.1.0",
    "axios": "^1.7.0",
    "lucide-vue-next": "^0.400.0"
  },
  "devDependencies": {
    "@vitejs/plugin-vue": "^5.0.0",
    "tailwindcss": "^3.4.0",
    "postcss": "^8.4.0",
    "autoprefixer": "^10.4.0",
    "vite": "^5.4.0"
  }
}
```

#### vite.config.js
```js
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
export default defineConfig({
  plugins: [vue()],
  server: {
    port: 5173,
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true
      }
    }
  }
})
```

#### tailwind.config.js
```js
export default {
  content: ['./index.html', './src/**/*.{vue,js,ts,jsx,tsx}'],
  theme: { extend: {} },
  plugins: []
}
```

#### src/api/index.js (axios实例)
```js
import axios from 'axios'
import { useAuthStore } from '@/stores/auth'
import router from '@/router'

const api = axios.create({
  baseURL: '/api',
  timeout: 15000
})

api.interceptors.request.use(config => {
  const auth = useAuthStore()
  if (auth.token) {
    config.headers.Authorization = `Bearer ${auth.token}`
  }
  return config
})

api.interceptors.response.use(
  response => response.data,
  error => {
    if (error.response?.status === 401) {
      const auth = useAuthStore()
      auth.logout()
      router.push('/login')
    }
    return Promise.reject(error.response?.data || error)
  }
)

export default api
```

#### src/api/auth.js
```js
import api from './index'
export const login = (data) => api.post('/auth/login', data)
export const logout = () => api.post('/auth/logout')
export const getProfile = () => api.get('/auth/profile')
export const changePassword = (data) => api.put('/auth/password', data)
```

#### src/stores/auth.js (Pinia)
管理token、用户信息、登录登出逻辑，持久化到localStorage

#### src/router/index.js
完整路由配置，包含所有页面路由。登录页无需布局，其他页面使用MainLayout。
路由守卫：未登录跳转到/login。

#### src/layouts/MainLayout.vue
1:1复刻原型布局：
- 左侧侧边栏(宽64/256px, 白色背景, 可折叠)
- 顶部栏(白色, 面包屑, 用户头像下拉)
- 内容区(slate-50背景)

#### src/views/Login.vue
1:1复刻原型登录页：
- 全屏布局, 左右分栏或居中卡片
- indigo-600主色调
- 用户名/密码输入框 + 登录按钮
- 角色选择下拉(可选)
- 记住我复选框

#### src/views/Dashboard.vue
工作台页面：
- 统计卡片(订单数/客户数/合同数/待审批)
- 最近订单列表
- 待办事项
- 快捷操作入口

#### src/components/Sidebar.vue
侧边栏导航组件，菜单数据来自API_SPEC.md中的菜单结构。
使用lucide-vue-next图标，折叠式菜单，选中项左侧蓝色竖条。

### 3. API模块
为每个业务模块创建API文件，统一格式:
```js
import api from './index'
export const getList = (params) => api.get('/xxx', { params })
export const getById = (id) => api.get(`/xxx/${id}`)
export const create = (data) => api.post('/xxx', data)
export const update = (id, data) => api.put(`/xxx/${id}`, data)
export const remove = (id) => api.delete(`/xxx/${id}`)
```

请创建所有文件，确保代码完整可运行！
