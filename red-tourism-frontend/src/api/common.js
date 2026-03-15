import request from './index'

export const commonApi = {
  getBanners: () => request.get('/banners'),
  getDistricts: () => request.get('/districts'),
  getCategories: () => request.get('/categories'),
  getTags: () => request.get('/tags'),
  search: (keyword) => request.get('/search', { params: { keyword } }),
  uploadFile: (formData) => request.post('/upload', formData, {
    headers: { 'Content-Type': 'multipart/form-data' }
  }),
}

export const routeApi = {
  getList: (params) => request.get('/routes', { params }),
  getDetail: (id) => request.get(`/routes/${id}`),
  adminGetList: (params) => request.get('/admin/routes', { params }),
  adminCreate: (data) => request.post('/admin/routes', data),
  adminUpdate: (id, data) => request.put(`/admin/routes/${id}`, data),
  adminDelete: (id) => request.delete(`/admin/routes/${id}`),
}

export const articleApi = {
  getList: (params) => request.get('/articles', { params }),
  getDetail: (id) => request.get(`/articles/${id}`),
  adminGetList: (params) => request.get('/admin/articles', { params }),
  adminCreate: (data) => request.post('/admin/articles', data),
  adminUpdate: (id, data) => request.put(`/admin/articles/${id}`, data),
  adminDelete: (id) => request.delete(`/admin/articles/${id}`),
}

export const activityApi = {
  getList: (params) => request.get('/activities', { params }),
  getDetail: (id) => request.get(`/activities/${id}`),
  register: (id, data) => request.post(`/activities/${id}/register`, data),
  getMyRegistrations: () => request.get('/my/registrations'),
  adminGetList: (params) => request.get('/admin/activities', { params }),
  adminCreate: (data) => request.post('/admin/activities', data),
  adminUpdate: (id, data) => request.put(`/admin/activities/${id}`, data),
  adminDelete: (id) => request.delete(`/admin/activities/${id}`),
  adminGetRegistrations: (id, params) => request.get(`/admin/activities/${id}/registrations`, { params }),
}

export const commentApi = {
  getList: (params) => request.get('/comments', { params }),
  getMine: (params) => request.get('/user/comments', { params }),
  create: (data) => request.post('/comments', data),
  delete: (id) => request.delete(`/comments/${id}`),
  adminGetList: (params) => request.get('/admin/comments', { params }),
  adminUpdateStatus: (id, status) => request.patch(`/admin/comments/${id}/status`, { status }),
}

export const favoriteApi = {
  toggle: (data) => request.post('/favorites', data),
  getList: (type) => request.get('/favorites', { params: { type } }),
}

export const itineraryApi = {
  getList: () => request.get('/itineraries'),
  create: (data) => request.post('/itineraries', data),
  update: (id, data) => request.put(`/itineraries/${id}`, data),
  delete: (id) => request.delete(`/itineraries/${id}`),
  addSite: (id, data) => request.post(`/itineraries/${id}/sites`, data),
}

export const adminApi = {
  getDashboard: () => request.get('/admin/dashboard'),
  getUsers: (params) => request.get('/admin/users', { params }),
  createUser: (data) => request.post('/admin/users', data),
  updateUser: (id, data) => request.patch(`/admin/users/${id}`, data),
  deleteUser: (id) => request.delete(`/admin/users/${id}`),
  getBanners: () => request.get('/admin/banners'),
  createBanner: (data) => request.post('/admin/banners', data),
  updateBanner: (id, data) => request.put(`/admin/banners/${id}`, data),
  deleteBanner: (id) => request.delete(`/admin/banners/${id}`),
  getLogs: (params) => request.get('/admin/logs', { params }),
}
