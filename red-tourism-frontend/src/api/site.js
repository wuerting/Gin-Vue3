import request from './index'

export const siteApi = {
  getList: (params) => request.get('/sites', { params }),
  getDetail: (id) => request.get(`/sites/${id}`),
  getMapSites: (params) => request.get('/sites/map', { params }),
  getRecommend: () => request.get('/sites/recommend'),

  // 后台
  adminGetList: (params) => request.get('/admin/sites', { params }),
  adminCreate: (data) => request.post('/admin/sites', data),
  adminUpdate: (id, data) => request.put(`/admin/sites/${id}`, data),
  adminDelete: (id) => request.delete(`/admin/sites/${id}`),
  adminUpdateStatus: (id, status) => request.patch(`/admin/sites/${id}/status`, { status }),
}
