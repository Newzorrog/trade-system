import api from './index'

export const getEntrustments = (params) => api.get('/logistics/entrustments', { params })
export const getEntrustment = (id) => api.get(`/logistics/entrustments/${id}`)
export const createEntrustment = (data) => api.post('/logistics/entrustments', data)
export const updateEntrustment = (id, data) => api.put(`/logistics/entrustments/${id}`, data)
export const deleteEntrustment = (id) => api.delete(`/logistics/entrustments/${id}`)

export const getBookings = (params) => api.get('/logistics/bookings', { params })
export const getBooking = (id) => api.get(`/logistics/bookings/${id}`)
export const createBooking = (data) => api.post('/logistics/bookings', data)
export const updateBooking = (id, data) => api.put(`/logistics/bookings/${id}`, data)

export const getPackingLists = (params) => api.get('/logistics/packing-lists', { params })
export const getPackingList = (id) => api.get(`/logistics/packing-lists/${id}`)
export const createPackingList = (data) => api.post('/logistics/packing-lists', data)
export const updatePackingList = (id, data) => api.put(`/logistics/packing-lists/${id}`, data)
