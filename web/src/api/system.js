import api from './index'

// 用户管理
export const getUsers = (params) => api.get('/users', { params })
export const getUser = (id) => api.get(`/users/${id}`)
export const createUser = (data) => api.post('/users', data)
export const updateUser = (id, data) => api.put(`/users/${id}`, data)
export const deleteUser = (id) => api.delete(`/users/${id}`)
export const resetPassword = (id, data) => api.put(`/users/${id}/password`, data)

// 角色管理
export const getRoles = (params) => api.get('/roles', { params })
export const getRole = (id) => api.get(`/roles/${id}`)
export const createRole = (data) => api.post('/roles', data)
export const updateRole = (id, data) => api.put(`/roles/${id}`, data)
export const deleteRole = (id) => api.delete(`/roles/${id}`)

// 审批
export const getApprovals = (params) => api.get('/approvals', { params })
export const approveItem = (id, data) => api.post(`/approvals/${id}/approve`, data)
export const rejectItem = (id, data) => api.post(`/approvals/${id}/reject`, data)

// 系统日志
export const getLogs = (params) => api.get('/system/logs', { params })

// 数据字典
export const getDictionaries = (params) => api.get('/dictionaries', { params })
export const getDictionary = (id) => api.get(`/dictionaries/${id}`)
export const createDictionary = (data) => api.post('/dictionaries', data)
export const updateDictionary = (id, data) => api.put(`/dictionaries/${id}`, data)
export const deleteDictionary = (id) => api.delete(`/dictionaries/${id}`)

// 系统参数
export const getParameters = (params) => api.get('/parameters', { params })
export const getParameter = (id) => api.get(`/parameters/${id}`)
export const createParameter = (data) => api.post('/parameters', data)
export const updateParameter = (id, data) => api.put(`/parameters/${id}`, data)
export const deleteParameter = (id) => api.delete(`/parameters/${id}`)

// 模板管理
export const getTemplates = (params) => api.get('/templates', { params })
export const getTemplate = (id) => api.get(`/templates/${id}`)
export const createTemplate = (data) => api.post('/templates', data)
export const updateTemplate = (id, data) => api.put(`/templates/${id}`, data)
export const deleteTemplate = (id) => api.delete(`/templates/${id}`)

// 文档管理
export const getDocuments = (params) => api.get('/documents', { params })
export const getDocument = (id) => api.get(`/documents/${id}`)
export const createDocument = (data) => api.post('/documents', data)
export const updateDocument = (id, data) => api.put(`/documents/${id}`, data)
export const deleteDocument = (id) => api.delete(`/documents/${id}`)

// 信用管理
export const getCredits = (params) => api.get('/credit', { params })
export const getCredit = (id) => api.get(`/credit/${id}`)
export const createCredit = (data) => api.post('/credit', data)
export const updateCredit = (id, data) => api.put(`/credit/${id}`, data)

// 评价管理
export const getEvaluations = (params) => api.get('/evaluations', { params })
export const getEvaluation = (id) => api.get(`/evaluations/${id}`)
export const createEvaluation = (data) => api.post('/evaluations', data)
export const updateEvaluation = (id, data) => api.put(`/evaluations/${id}`, data)

// 跟进记录
export const getFollowups = (params) => api.get('/followups', { params })
export const getFollowup = (id) => api.get(`/followups/${id}`)
export const createFollowup = (data) => api.post('/followups', data)
export const updateFollowup = (id, data) => api.put(`/followups/${id}`, data)
export const deleteFollowup = (id) => api.delete(`/followups/${id}`)
