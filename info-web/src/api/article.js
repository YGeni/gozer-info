import request from '@/utils/request'

// 获取文章列表（分页）
export function getArticleList(params) {
  return request.get('/article/list', { params })
}

// 获取文章详情
export function getArticle(id) {
  return request.get(`/article/${id}`)
}

// 新增文章
export function addArticle(data) {
  return request.post('/article/add', data)
}

// 更新文章（需带 id）
export function editArticle(data) {
  return request.put('/article/edit', data)
}

// 删除文章
export function delArticle(id) {
  return request.delete(`/article/${id}`)
}
