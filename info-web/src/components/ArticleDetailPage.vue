<template>
  <div class="detail-page">
    <header class="header">
      <div class="header-inner">
        <div class="logo" @click="goHome">
          <span class="logo-icon">📰</span>
          <span class="logo-text">资讯通</span>
        </div>
        <button class="btn-back" @click="goHome">← 返回首页</button>
      </div>
    </header>

    <main class="main">
      <div v-if="loading" class="center-tip">加载中...</div>
      <div v-else-if="!article" class="center-tip">资讯不存在或已删除</div>
      <article v-else class="article">
        <h1 class="title">{{ article.title }}</h1>
        <div class="meta">
          <span class="time">发布时间：{{ formatTime(article.createdAt) }}</span>
        </div>
        <div v-if="article.pic" class="cover">
          <img :src="article.pic" :alt="article.title" />
        </div>
        <div v-if="article.desc" class="desc">{{ article.desc }}</div>
        <div class="content" v-html="renderContent"></div>
      </article>
    </main>

    <footer class="footer">
      <p>© 2026 资讯通 · 让信息更简单</p>
    </footer>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getArticle } from '@/api/article'

const route = useRoute()
const router = useRouter()

const article = ref(null)
const loading = ref(true)

function formatTime(t) {
  if (!t) return ''
  const d = new Date(t)
  const pad = n => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

// 正文渲染：保留换行与空格，避免插入不安全标签
const renderContent = computed(() => {
  if (!article.value || !article.value.content) return ''
  return article.value.content
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/\n/g, '<br>')
})

async function loadDetail() {
  loading.value = true
  try {
    const res = await getArticle(route.params.id)
    if (res && res.data) {
      article.value = res.data
    }
  } catch (e) {
    console.error('资讯详情加载失败', e)
  } finally {
    loading.value = false
  }
}

function goHome() {
  router.push('/')
}

onMounted(loadDetail)
</script>

<style scoped>
.detail-page {
  min-height: 100vh;
  background: #f5f6f8;
  display: flex;
  flex-direction: column;
}

.header {
  background: #fff;
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.08);
  position: sticky;
  top: 0;
  z-index: 100;
}
.header-inner {
  max-width: 900px;
  margin: 0 auto;
  padding: 0 24px;
  height: 60px;
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.logo {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
}
.logo-icon {
  font-size: 22px;
}
.logo-text {
  font-size: 20px;
  font-weight: 700;
  color: #1f2937;
}
.btn-back {
  padding: 7px 16px;
  border-radius: 8px;
  border: 1px solid #d1d5db;
  background: #fff;
  color: #374151;
  font-size: 14px;
  cursor: pointer;
  transition: all 0.2s;
}
.btn-back:hover {
  border-color: #2563eb;
  color: #2563eb;
}

.main {
  flex: 1;
  max-width: 900px;
  width: 100%;
  margin: 24px auto;
  padding: 0 24px;
}
.center-tip {
  text-align: center;
  color: #9ca3af;
  padding: 80px 0;
}
.article {
  background: #fff;
  border-radius: 12px;
  padding: 40px 48px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.04);
}
.title {
  font-size: 28px;
  color: #111827;
  line-height: 1.4;
  margin: 0 0 12px;
}
.meta {
  padding-bottom: 20px;
  border-bottom: 1px solid #f0f0f0;
  margin-bottom: 24px;
}
.time {
  font-size: 13px;
  color: #9ca3af;
}
.cover {
  border-radius: 10px;
  overflow: hidden;
  margin-bottom: 20px;
  background: #e5e7eb;
}
.cover img {
  width: 100%;
  max-height: 420px;
  object-fit: cover;
  display: block;
}
.desc {
  font-size: 15px;
  color: #6b7280;
  background: #f9fafb;
  border-left: 3px solid #2563eb;
  padding: 12px 16px;
  border-radius: 4px;
  margin-bottom: 24px;
  line-height: 1.7;
}
.content {
  font-size: 16px;
  color: #1f2937;
  line-height: 1.9;
  word-break: break-word;
}
.content :deep(br) {
  margin-bottom: 8px;
}

.footer {
  text-align: center;
  padding: 24px;
  color: #9ca3af;
  font-size: 13px;
  background: #fff;
  border-top: 1px solid #f0f0f0;
}
</style>
