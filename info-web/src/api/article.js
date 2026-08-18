import request from '@/utils/request'

// 新增文章
export function addArticle(data) {
  return request.post('/article/add', data)
}

// 获取文章详情
export function getArticle(id) {
  return request.get(`/article/${id}`)
}

// 编辑文章
// 注意：后端 ArticleCreateReq 没有 id 字段，edit 接口暂无法指定更新哪条（后端待完善）
export function editArticle(data) {
  return request.put('/article/edit', data)
}

// 删除文章
export function delArticle(id) {
  return request.delete(`/article/${id}`)
}
