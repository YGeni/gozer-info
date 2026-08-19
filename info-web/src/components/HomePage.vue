<template>
  <div class="home">
    <!-- 顶部导航 -->
    <header class="header">
      <div class="header-inner">
        <div class="logo" @click="goHome">
          <span class="logo-icon">📰</span>
          <span class="logo-text">资讯通</span>
        </div>
        <nav class="nav">
          <a class="nav-item active" href="javascript:;" @click="goHome">首页</a>
        </nav>
        <div class="user-area">
          <template v-if="loggedIn">
            <span class="user-name">
              {{ username }}
              <span v-if="isAdmin" class="admin-tag">管理员</span>
            </span>
            <button v-if="isAdmin" class="btn-admin" @click="goAdmin">管理后台</button>
            <button class="btn-logout" @click="handleLogout">退出登录</button>
          </template>
          <template v-else>
            <router-link class="btn-login" to="/login">登录</router-link>
            <router-link class="btn-register" to="/register">注册</router-link>
          </template>
        </div>
      </div>
    </header>

    <!-- 轮播图 -->
    <section class="banner-wrap">
      <div class="banner" v-if="banners.length" @mouseenter="pause" @mouseleave="resume">
        <div
          class="banner-track"
          :style="{ transform: `translateX(-${currentBanner * 100}%)` }"
        >
          <div
            class="banner-item"
            v-for="(b, i) in banners"
            :key="i"
            @click="jumpTo(b)"
          >
            <img :src="b.pic" :alt="b.title" />
            <div class="banner-mask">
              <h2 class="banner-title">{{ b.title }}</h2>
            </div>
          </div>
        </div>
        <button class="banner-arrow left" @click.stop="prevBanner">‹</button>
        <button class="banner-arrow right" @click.stop="nextBanner">›</button>
        <div class="banner-dots">
          <span
            v-for="(b, i) in banners"
            :key="i"
            class="dot"
            :class="{ active: i === currentBanner }"
            @click="currentBanner = i"
          ></span>
        </div>
      </div>
    </section>

    <!-- 资讯列表 -->
    <main class="main">
      <div class="content">
        <div class="list-head">
          <h3 class="list-title">最新资讯</h3>
          <span class="list-total">共 {{ total }} 条</span>
        </div>

        <div v-if="loading" class="loading">加载中...</div>
        <div v-else-if="!newsList.length" class="empty">暂无资讯</div>
        <div v-else class="news-list">
          <article
            class="news-card"
            v-for="item in newsList"
            :key="item.id"
            @click="goDetail(item.id)"
          >
            <div class="news-pic">
              <img :src="item.pic" :alt="item.title" />
            </div>
            <div class="news-body">
              <h4 class="news-title">{{ item.title }}</h4>
              <p class="news-desc">{{ item.desc }}</p>
              <div class="news-meta">
                <span class="news-time">{{ formatTime(item.createdAt) }}</span>
                <span class="news-more">阅读全文 →</span>
              </div>
            </div>
          </article>
        </div>

        <!-- 分页 -->
        <div class="pagination" v-if="total > pageSize">
          <button class="page-btn" :disabled="page <= 1" @click="changePage(page - 1)">
            上一页
          </button>
          <span class="page-info">{{ page }} / {{ totalPages }}</span>
          <button class="page-btn" :disabled="page >= totalPages" @click="changePage(page + 1)">
            下一页
          </button>
        </div>
      </div>
    </main>

    <!-- 底部 -->
    <footer class="footer">
      <p>© 2026 资讯通 · 让信息更简单</p>
    </footer>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { useRouter } from 'vue-router'
import { getArticleList } from '@/api/article'
import { getFocusList } from '@/api/focus'
import { getToken, getUsername, getRole, clearLogin } from '@/utils/auth'

const router = useRouter()

const loggedIn = computed(() => !!getToken())
const username = getUsername()
const isAdmin = computed(() => getRole() === 'admin')

// 轮播图
const banners = ref([])
const currentBanner = ref(0)
let bannerTimer = null

// 资讯列表
const newsList = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = 8
const loading = ref(false)

const totalPages = computed(() => Math.max(1, Math.ceil(total.value / pageSize)))

function formatTime(t) {
  if (!t) return ''
  const d = new Date(t)
  const pad = n => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

// 轮播自动播放
function startBannerTimer() {
  stopBannerTimer()
  bannerTimer = setInterval(() => {
    nextBanner()
  }, 4000)
}
function stopBannerTimer() {
  if (bannerTimer) {
    clearInterval(bannerTimer)
    bannerTimer = null
  }
}
function pause() {
  stopBannerTimer()
}
function resume() {
  startBannerTimer()
}
function prevBanner() {
  currentBanner.value =
    (currentBanner.value - 1 + banners.value.length) % banners.value.length
}
function nextBanner() {
  currentBanner.value = (currentBanner.value + 1) % banners.value.length
}
function jumpTo(b) {
  if (b.link) {
    // 站内链接（如 /detail/1）走路由，外部链接直接打开
    if (b.link.startsWith('/')) {
      router.push(b.link)
    } else {
      window.open(b.link, '_blank')
    }
  }
}

// 数据加载
async function loadBanners() {
  try {
    const res = await getFocusList()
    if (res && res.data) {
      banners.value = res.data.list || []
    }
  } catch (e) {
    // 轮播图加载失败不影响主内容
    console.error('轮播图加载失败', e)
  }
}

async function loadList() {
  loading.value = true
  try {
    const res = await getArticleList({ page: page.value, pageSize })
    if (res && res.data) {
      newsList.value = res.data.list || []
      total.value = res.data.total || 0
    }
  } catch (e) {
    console.error('资讯加载失败', e)
  } finally {
    loading.value = false
  }
}

function changePage(p) {
  page.value = p
  loadList()
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

function goHome() {
  router.push('/')
}
function goDetail(id) {
  router.push(`/detail/${id}`)
}
function goAdmin() {
  router.push('/operation')
}
function handleLogout() {
  clearLogin()
  router.push('/')
}

onMounted(() => {
  loadBanners()
  loadList()
  startBannerTimer()
})
onBeforeUnmount(() => {
  stopBannerTimer()
})
</script>

<style scoped>
.home {
  min-height: 100vh;
  background: #f5f6f8;
  display: flex;
  flex-direction: column;
}

/* 顶部导航 */
.header {
  background: #fff;
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.08);
  position: sticky;
  top: 0;
  z-index: 100;
}
.header-inner {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 24px;
  height: 60px;
  display: flex;
  align-items: center;
  gap: 32px;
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
.nav {
  flex: 1;
  display: flex;
  gap: 8px;
}
.nav-item {
  padding: 6px 16px;
  border-radius: 6px;
  font-size: 15px;
  color: #374151;
  text-decoration: none;
  transition: all 0.2s;
}
.nav-item:hover,
.nav-item.active {
  color: #2563eb;
  background: #eff6ff;
}
.user-area {
  display: flex;
  align-items: center;
  gap: 12px;
}
.user-name {
  font-size: 14px;
  color: #374151;
}
.admin-tag {
  margin-left: 4px;
  font-size: 12px;
  color: #2563eb;
  background: #eff6ff;
  padding: 2px 8px;
  border-radius: 10px;
}
.btn-login,
.btn-register,
.btn-admin,
.btn-logout {
  padding: 7px 18px;
  border-radius: 8px;
  font-size: 14px;
  cursor: pointer;
  text-decoration: none;
  border: none;
  transition: all 0.2s;
}
.btn-login {
  color: #2563eb;
  border: 1px solid #2563eb;
  background: #fff;
}
.btn-login:hover {
  background: #eff6ff;
}
.btn-register,
.btn-admin {
  color: #fff;
  background: #2563eb;
}
.btn-register:hover,
.btn-admin:hover {
  background: #1d4ed8;
}
.btn-logout {
  color: #6b7280;
  background: transparent;
  border: 1px solid #d1d5db;
}
.btn-logout:hover {
  color: #dc2626;
  border-color: #dc2626;
}

/* 轮播图 */
.banner-wrap {
  max-width: 1200px;
  margin: 24px auto 0;
  padding: 0 24px;
  width: 100%;
}
.banner {
  position: relative;
  border-radius: 12px;
  overflow: hidden;
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.1);
  background: #e5e7eb;
}
.banner-track {
  display: flex;
  transition: transform 0.5s ease;
}
.banner-item {
  position: relative;
  min-width: 100%;
  height: 380px;
  cursor: pointer;
}
.banner-item img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
}
.banner-mask {
  position: absolute;
  left: 0;
  right: 0;
  bottom: 0;
  padding: 48px 32px 24px;
  background: linear-gradient(transparent, rgba(0, 0, 0, 0.72));
}
.banner-title {
  color: #fff;
  font-size: 24px;
  margin: 0;
}
.banner-arrow {
  position: absolute;
  top: 50%;
  transform: translateY(-50%);
  width: 40px;
  height: 40px;
  border: none;
  border-radius: 50%;
  background: rgba(255, 255, 255, 0.85);
  color: #374151;
  font-size: 24px;
  cursor: pointer;
  opacity: 0;
  transition: opacity 0.2s;
}
.banner:hover .banner-arrow {
  opacity: 1;
}
.banner-arrow.left {
  left: 16px;
}
.banner-arrow.right {
  right: 16px;
}
.banner-dots {
  position: absolute;
  bottom: 14px;
  left: 50%;
  transform: translateX(-50%);
  display: flex;
  gap: 8px;
}
.dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: rgba(255, 255, 255, 0.6);
  cursor: pointer;
  transition: all 0.2s;
}
.dot.active {
  width: 22px;
  border-radius: 4px;
  background: #fff;
}

/* 资讯列表 */
.main {
  flex: 1;
  max-width: 1200px;
  width: 100%;
  margin: 0 auto;
  padding: 24px;
}
.content {
  background: #fff;
  border-radius: 12px;
  padding: 24px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.04);
}
.list-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  margin-bottom: 20px;
  padding-bottom: 14px;
  border-bottom: 2px solid #2563eb;
}
.list-title {
  font-size: 20px;
  color: #1f2937;
  margin: 0;
}
.list-total {
  font-size: 13px;
  color: #9ca3af;
}
.loading,
.empty {
  text-align: center;
  color: #9ca3af;
  padding: 48px 0;
}
.news-list {
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.news-card {
  display: flex;
  gap: 20px;
  padding: 16px;
  border-radius: 10px;
  cursor: pointer;
  transition: all 0.2s;
  border: 1px solid #f0f0f0;
}
.news-card:hover {
  box-shadow: 0 4px 16px rgba(37, 99, 235, 0.1);
  border-color: #bfdbfe;
  transform: translateY(-2px);
}
.news-pic {
  flex-shrink: 0;
  width: 220px;
  height: 130px;
  border-radius: 8px;
  overflow: hidden;
  background: #e5e7eb;
}
.news-pic img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.news-body {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-width: 0;
}
.news-title {
  font-size: 17px;
  color: #111827;
  margin: 0 0 8px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.news-desc {
  flex: 1;
  font-size: 14px;
  color: #6b7280;
  line-height: 1.6;
  margin: 0 0 10px;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
.news-meta {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.news-time {
  font-size: 13px;
  color: #9ca3af;
}
.news-more {
  font-size: 13px;
  color: #2563eb;
}

/* 分页 */
.pagination {
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 16px;
  margin-top: 24px;
}
.page-btn {
  padding: 8px 20px;
  border-radius: 8px;
  border: 1px solid #d1d5db;
  background: #fff;
  color: #374151;
  font-size: 14px;
  cursor: pointer;
  transition: all 0.2s;
}
.page-btn:hover:not(:disabled) {
  border-color: #2563eb;
  color: #2563eb;
}
.page-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}
.page-info {
  font-size: 14px;
  color: #6b7280;
}

/* 底部 */
.footer {
  text-align: center;
  padding: 24px;
  color: #9ca3af;
  font-size: 13px;
  background: #fff;
  border-top: 1px solid #f0f0f0;
}
</style>
