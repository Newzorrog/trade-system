# 进出口贸易订单管理系统 - 前后端接口规范

## 基础约定

### API基础路径
- 后端服务: `http://localhost:8080/api`
- 前端开发服务: `http://localhost:5173`

### 统一响应格式
```json
{
  "code": 200,
  "message": "success",
  "data": {}
}
```
- code: 200成功, 400参数错误, 401未认证, 403无权限, 404不存在, 500服务器错误
- 分页响应data格式: `{ list: [], total: 0, page: 1, size: 20 }`

### 认证方式
- Header: `Authorization: Bearer <token>`
- 登录获取token，24小时过期

### 角色代码
admin, factory, agency, sales, finance, purchasing, accountant, cashier, approver, logistics_specialist, customs

---

## API接口清单

### 1. 认证模块
| 方法 | 路径 | 说明 | 请求体 |
|------|------|------|--------|
| POST | /api/auth/login | 登录 | {username, password} |
| POST | /api/auth/logout | 登出 | - |
| GET | /api/auth/profile | 当前用户信息 | - |
| PUT | /api/auth/password | 修改密码 | {old_password, new_password} |

### 2. 仪表盘
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/dashboard/stats | 工作台统计 |
| GET | /api/dashboard/management | 经营决策仪表盘 |
| GET | /api/dashboard/sales | 业务仪表盘 |
| GET | /api/dashboard/risk | 风险管控仪表盘 |
| GET | /api/dashboard/finance | 资金核算仪表盘 |

### 3. 客户管理
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/customers?page=&size=&keyword=&status=&type= | 客户列表 |
| GET | /api/customers/:id | 客户详情 |
| POST | /api/customers | 创建客户 |
| PUT | /api/customers/:id | 更新客户 |
| DELETE | /api/customers/:id | 删除客户 |

### 4-9. 其他基础CRUD (海外客户/供应商/工厂/代理/商户/产品)
格式同上，路径分别为:
- /api/overseas-customers
- /api/suppliers
- /api/factories
- /api/agencies
- /api/merchants
- /api/products

### 10. 出口销售合同 (含审批)
| 方法 | 路径 | 说明 |
|------|------|------|
| GET/POST | /api/export-sales-contracts | 列表/创建 |
| GET/PUT/DELETE | /api/export-sales-contracts/:id | 详情/更新/删除 |
| POST | /api/export-sales-contracts/:id/submit | 提交审批 |
| POST | /api/export-sales-contracts/:id/approve | 审批通过 |
| POST | /api/export-sales-contracts/:id/reject | 驳回 |

### 11-14. 其他合同 (代理出口协议/采购合同/货代协议)
路径: /api/agency-export-agreements, /api/purchase-contracts, /api/freight-forwarder-agreements

### 15. 订单
| 方法 | 路径 | 说明 |
|------|------|------|
| GET/POST | /api/orders | 列表/创建 |
| GET/PUT/DELETE | /api/orders/:id | 详情/更新/删除 |

### 16-18. 财务 (收款/付款/发票)
路径: /api/finance/collections, /api/finance/payments, /api/finance/invoices

### 19. 垫资管理
| 方法 | 路径 | 说明 |
|------|------|------|
| GET/POST | /api/advances | 列表/创建 |
| PUT | /api/advances/:id | 更新 |
| POST | /api/advances/:id/approve | 审批 |
| GET | /api/advances/capital | 资金管理 |
| GET | /api/advances/risk | 风险监控 |
| GET | /api/advances/ledger | 台账 |

### 20. 结算管理
路径: /api/settlements, /api/settlements/:id/records

### 21. 退税管理
路径: /api/tax-refund/declarations, /api/tax-refund/subjects

### 22-25. 物流与报关
路径: /api/logistics/entrustments, /api/logistics/bookings, /api/logistics/packing-lists, /api/customs/entrustments, /api/customs/declarations

### 26-29. 系统管理
路径: /api/users, /api/roles, /api/approvals, /api/system/logs, /api/dictionaries, /api/parameters, /api/templates, /api/documents, /api/credit, /api/evaluations, /api/followups

---

## 前端路由表 (完整)

/login, /dashboard, /dashboards/management, /dashboards/sales, /dashboards/risk, /dashboards/finance,
/customers, /overseas-customers, /domestic-suppliers, /factories, /agency-management, /merchant-management, /freight-forwarder-management, /products,
/export-sales-contracts, /export-sales-contracts/create, /export-sales-contracts/:id,
/agency-export-agreements, /agency-export-agreements/create, /agency-export-agreements/:id,
/purchase-contracts, /purchase-contracts/create, /purchase-contracts/:id,
/freight-forwarder-agreements, /freight-forwarder-agreements/:id,
/orders, /orders/:id,
/finance/collections, /finance/payments, /finance/invoices, /finance/reports,
/advances, /advances/capital, /advances/risk, /advances/ledger,
/settlements, /settlements/records, /settlements/reconciliation, /settlements/statistics,
/tax-refund/declarations, /tax-refund/subjects,
/logistics/entrustments, /logistics/bookings, /logistics/packing-lists, /logistics/tracking,
/customs/entrustments, /customs/declarations, /customs/declarations/create, /customs/declarations/:id,
/approvals, /approvals/config,
/users, /roles, /system/menu-config,
/documents, /parameters, /templates, /followups, /credit, /evaluations, /dictionary, /system-logs, /profile

---

## UI风格规范 (1:1复刻原型)
- 主色调: indigo-600 (#4F46E5)
- 背景色: slate-50 (#F8FAFC)
- 卡片: white, rounded-2xl, border border-slate-100, shadow-sm
- 侧边栏: 白色背景, 折叠式菜单, 选中项左侧蓝色竖条
- 表格: 简洁风格, hover高亮行
- 按钮: 圆角(rounded-xl/rounded-lg), 阴影
- 标签页: 底部边框指示器
- 模态框: rounded-2xl, 遮罩层
- 输入框: rounded-lg, border-slate-200, focus:border-blue-500
- 图标: lucide-vue-next

## 前端技术栈
- Vue 3 + Composition API + script setup
- Vue Router 4, Pinia, Axios
- TailwindCSS, lucide-vue-next, recharts (via vue3-apexcharts)
- Vite
