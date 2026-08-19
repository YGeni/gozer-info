import request from '@/utils/request'

// 获取轮播图列表（前台展示，无需登录）
export function getFocusList() {
  return request.get('/focus/list')
}

// 新增轮播图（管理员）
export function addFocus(data) {
  return request.post('/focus/addFocus', data)
}

// 更新轮播图（管理员，需带 id）
export function editFocus(data) {
  return request.put('/focus/edit', data)
}

// 删除轮播图（管理员）
export function delFocus(id) {
  return request.delete(`/focus/${id}`)
}
