<template>
  <div class="register-page">
    <!-- 动态渐变光斑背景 -->
    <div class="bg-shapes">
      <div class="shape s1"></div>
      <div class="shape s2"></div>
      <div class="shape s3"></div>
      <div class="shape s4"></div>
      <div class="grid-overlay"></div>
    </div>

    <!-- 漂浮粒子 -->
    <div class="particles">
      <span
        v-for="(style, i) in particles"
        :key="i"
        class="particle"
        :style="style"
      ></span>
    </div>

    <!-- 注册卡片 -->
    <div class="register-card">
      <div class="card-glow"></div>

      <div class="register-header">
        <div class="logo">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
            <path d="M16 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"></path>
            <circle cx="8.5" cy="7" r="4"></circle>
            <line x1="20" y1="8" x2="20" y2="14"></line>
            <line x1="23" y1="11" x2="17" y2="11"></line>
          </svg>
        </div>
        <h1>创建账号</h1>
        <p>加入我们，开启你的精彩之旅</p>
      </div>

      <form class="register-form" @submit.prevent="handleRegister">
        <!-- 账号 -->
        <div class="field">
          <label for="account">账号</label>
          <div class="input-wrap" :class="{ 'is-focused': focused === 'account', 'is-error': errors.account }">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <path d="M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2"></path>
              <circle cx="12" cy="7" r="4"></circle>
            </svg>
            <input
              id="account"
              v-model="form.account"
              type="text"
              placeholder="请输入登录账号"
              autocomplete="username"
              @focus="focused = 'account'"
              @blur="focused = ''; onBlurValidate('account')"
              @input="errors.account = ''"
            />
          </div>
          <transition name="fade">
            <p v-if="errors.account" class="field-error">{{ errors.account }}</p>
          </transition>
        </div>

        <!-- 昵称 -->
        <div class="field">
          <label for="username">昵称</label>
          <div class="input-wrap" :class="{ 'is-focused': focused === 'username', 'is-error': errors.username }">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <path d="M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2"></path>
              <circle cx="12" cy="7" r="4"></circle>
            </svg>
            <input
              id="username"
              v-model="form.username"
              type="text"
              placeholder="请输入昵称（展示用）"
              autocomplete="nickname"
              @focus="focused = 'username'"
              @blur="focused = ''; onBlurValidate('username')"
              @input="errors.username = ''"
            />
          </div>
          <transition name="fade">
            <p v-if="errors.username" class="field-error">{{ errors.username }}</p>
          </transition>
        </div>

        <!-- 密码 -->
        <div class="field">
          <label for="password">密码</label>
          <div class="input-wrap" :class="{ 'is-focused': focused === 'password', 'is-error': errors.password }">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <rect x="3" y="11" width="18" height="11" rx="2" ry="2"></rect>
              <path d="M7 11V7a5 5 0 0 1 10 0v4"></path>
            </svg>
            <input
              id="password"
              v-model="form.password"
              :type="showPwd ? 'text' : 'password'"
              placeholder="请输入密码（至少6位）"
              autocomplete="new-password"
              @focus="focused = 'password'"
              @blur="focused = ''; onBlurValidate('password')"
              @input="errors.password = ''"
            />
            <button type="button" class="pwd-toggle" @click="showPwd = !showPwd">
              <svg v-if="showPwd" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <path d="M17.94 17.94A10.07 10.07 0 0 1 12 20c-7 0-11-8-11-8a18.45 18.45 0 0 1 5.06-5.94"></path>
                <path d="M9.9 4.24A9.12 9.12 0 0 1 12 4c7 0 11 8 11 8a18.5 18.5 0 0 1-2.16 3.19"></path>
                <line x1="1" y1="1" x2="23" y2="23"></line>
              </svg>
              <svg v-else viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"></path>
                <circle cx="12" cy="12" r="3"></circle>
              </svg>
            </button>
          </div>
          <transition name="fade">
            <p v-if="errors.password" class="field-error">{{ errors.password }}</p>
          </transition>
        </div>

        <!-- 确认密码 -->
        <div class="field">
          <label for="confirmPassword">确认密码</label>
          <div class="input-wrap" :class="{ 'is-focused': focused === 'confirmPassword', 'is-error': errors.confirmPassword }">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <rect x="3" y="11" width="18" height="11" rx="2" ry="2"></rect>
              <path d="M7 11V7a5 5 0 0 1 10 0v4"></path>
              <path d="M12 14v3"></path>
            </svg>
            <input
              id="confirmPassword"
              v-model="form.confirmPassword"
              :type="showConfirmPwd ? 'text' : 'password'"
              placeholder="请再次输入密码"
              autocomplete="new-password"
              @focus="focused = 'confirmPassword'"
              @blur="focused = ''; onBlurValidate('confirmPassword')"
              @input="errors.confirmPassword = ''"
            />
            <button type="button" class="pwd-toggle" @click="showConfirmPwd = !showConfirmPwd">
              <svg v-if="showConfirmPwd" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <path d="M17.94 17.94A10.07 10.07 0 0 1 12 20c-7 0-11-8-11-8a18.45 18.45 0 0 1 5.06-5.94"></path>
                <path d="M9.9 4.24A9.12 9.12 0 0 1 12 4c7 0 11 8 11 8a18.5 18.5 0 0 1-2.16 3.19"></path>
                <line x1="1" y1="1" x2="23" y2="23"></line>
              </svg>
              <svg v-else viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"></path>
                <circle cx="12" cy="12" r="3"></circle>
              </svg>
            </button>
          </div>
          <transition name="fade">
            <p v-if="errors.confirmPassword" class="field-error">{{ errors.confirmPassword }}</p>
          </transition>
        </div>

        <!-- 注册按钮 -->
        <button class="register-btn" type="submit" :disabled="loading">
          <span v-if="loading" class="spinner"></span>
          <span v-else class="btn-text">注 册</span>
          <span v-if="loading" class="btn-text">注册中...</span>
        </button>

        <!-- 错误提示 -->
        <transition name="fade">
          <p v-if="errorMsg" class="error-msg">{{ errorMsg }}</p>
        </transition>
      </form>

      <p class="footer-tip">已有账号? <router-link to="/login">立即登录</router-link></p>
      <p class="footer-tip"><router-link to="/">← 返回首页</router-link></p>
    </div>
  </div>
</template>

<script setup>
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { register } from '@/api/user'

// 表单数据
const form = reactive({
  account: '',
  username: '',
  password: '',
  confirmPassword: ''
})
const focused = ref('')
const showPwd = ref(false)
const showConfirmPwd = ref(false)
const loading = ref(false)
const errorMsg = ref('')

// 字段级错误提示（对应每个输入框下方）
const errors = reactive({
  account: '',
  username: '',
  password: '',
  confirmPassword: ''
})

// 校验规则
// 账号：3-20 位，仅允许字母、数字、下划线、中划线
const ACCOUNT_REG = /^[a-zA-Z0-9_-]{3,20}$/
// 昵称：1-20 位，不能全为空白
// 密码：6-20 位，必须同时包含大写字母、小写字母、数字，不含空白
const PASSWORD_REG = /^(?=.*[a-z])(?=.*[A-Z])(?=.*\d)\S{6,20}$/

function validateAccount() {
  const v = form.account.trim()
  if (!v) return '请输入账号'
  if (!ACCOUNT_REG.test(v)) return '账号需 3-20 位，仅支持字母、数字、下划线、中划线'
  return ''
}

function validateUsername() {
  const v = form.username.trim()
  if (!v) return '请输入昵称'
  if (v.length > 20) return '昵称不能超过 20 个字符'
  return ''
}

function validatePassword() {
  const v = form.password
  if (!v) return '请输入密码'
  if (!PASSWORD_REG.test(v)) return '密码需 6-20 位，且包含大写字母、小写字母和数字'
  return ''
}

function validateConfirmPassword() {
  const v = form.confirmPassword
  if (!v) return '请再次输入密码'
  if (v !== form.password) return '两次输入的密码不一致'
  return ''
}

// 失焦时校验单个字段
function onBlurValidate(field) {
  if (field === 'account') errors.account = validateAccount()
  else if (field === 'username') errors.username = validateUsername()
  else if (field === 'password') errors.password = validatePassword()
  else errors.confirmPassword = validateConfirmPassword()
}

const router = useRouter()

// 一次性生成 20 个随机粒子（避免输入时重渲染导致粒子位置乱跳）
const particles = Array.from({ length: 20 }, () => {
  const size = Math.random() * 6 + 3
  const left = Math.random() * 100
  const delay = Math.random() * 12
  const duration = Math.random() * 10 + 12
  const opacity = Math.random() * 0.5 + 0.2
  return {
    width: size + 'px',
    height: size + 'px',
    left: left + '%',
    bottom: '-20px',
    animationDelay: delay + 's',
    animationDuration: duration + 's',
    opacity
  }
})

async function handleRegister() {
  // 提交锁：请求进行中直接拒绝后续点击，防止快速连点触发多次请求
  if (loading.value) return
  errorMsg.value = ''
  // 全量校验：四个字段分别提示
  errors.account = validateAccount()
  errors.username = validateUsername()
  errors.password = validatePassword()
  errors.confirmPassword = validateConfirmPassword()
  if (errors.account || errors.username || errors.password || errors.confirmPassword) {
    return
  }
  loading.value = true
  try {
    const res = await register({
      account: form.account.trim(),
      username: form.username.trim(),
      password: form.password
    })
    if (res && res.success) {
      errorMsg.value = ''
      alert('注册成功，请登录')
      router.push('/login')
    } else {
      errorMsg.value = (res && res.message) || '注册失败，请稍后重试'
    }
  } catch (e) {
    errorMsg.value = (e && e.response && e.response.data && e.response.data.message) || '网络异常，请稍后重试'
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
* {
  box-sizing: border-box;
}

.register-page {
  position: relative;
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
  overflow: hidden;
  font-family: 'Avenir', 'Helvetica Neue', Helvetica, Arial, sans-serif;
  background: linear-gradient(135deg, #0f0c29 0%, #302b63 50%, #24243e 100%);
}

/* ========== 背景光斑 ========== */
.bg-shapes {
  position: absolute;
  inset: 0;
  z-index: 0;
}

.shape {
  position: absolute;
  border-radius: 50%;
  filter: blur(80px);
  opacity: 0.55;
  animation: float-shape 16s ease-in-out infinite alternate;
}

.s1 {
  width: 420px;
  height: 420px;
  top: -120px;
  left: -100px;
  background: radial-gradient(circle, rgba(0, 229, 255, 0.75), transparent 70%);
}

.s2 {
  width: 380px;
  height: 380px;
  top: 20%;
  right: -140px;
  background: radial-gradient(circle, rgba(124, 58, 237, 0.8), transparent 70%);
  animation-delay: -4s;
}

.s3 {
  width: 460px;
  height: 460px;
  bottom: -180px;
  left: 30%;
  background: radial-gradient(circle, rgba(236, 72, 153, 0.65), transparent 70%);
  animation-delay: -8s;
}

.s4 {
  width: 300px;
  height: 300px;
  top: 55%;
  left: -80px;
  background: radial-gradient(circle, rgba(250, 204, 21, 0.4), transparent 70%);
  animation-delay: -12s;
}

@keyframes float-shape {
  0% {
    transform: translate(0, 0) scale(1);
  }
  100% {
    transform: translate(40px, -50px) scale(1.15);
  }
}

/* 网格叠加层 */
.grid-overlay {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(rgba(255, 255, 255, 0.04) 1px, transparent 1px),
    linear-gradient(90deg, rgba(255, 255, 255, 0.04) 1px, transparent 1px);
  background-size: 48px 48px;
  mask-image: radial-gradient(ellipse at center, rgba(0, 0, 0, 0.9), transparent 75%);
  -webkit-mask-image: radial-gradient(ellipse at center, rgba(0, 0, 0, 0.9), transparent 75%);
}

/* ========== 漂浮粒子 ========== */
.particles {
  position: absolute;
  inset: 0;
  z-index: 0;
  pointer-events: none;
}

.particle {
  position: absolute;
  border-radius: 50%;
  background: rgba(255, 255, 255, 0.85);
  box-shadow: 0 0 8px rgba(255, 255, 255, 0.6);
  animation: rise linear infinite;
}

@keyframes rise {
  0% {
    transform: translateY(0) translateX(0);
  }
  50% {
    transform: translateY(-50vh) translateX(30px);
  }
  100% {
    transform: translateY(-105vh) translateX(-20px);
  }
}

/* ========== 注册卡片 ========== */
.register-card {
  position: relative;
  z-index: 1;
  width: 100%;
  max-width: 420px;
  padding: 40px 40px 28px;
  border-radius: 22px;
  background: rgba(255, 255, 255, 0.06);
  border: 1px solid rgba(255, 255, 255, 0.14);
  backdrop-filter: blur(24px) saturate(140%);
  -webkit-backdrop-filter: blur(24px) saturate(140%);
  box-shadow:
    0 25px 60px rgba(0, 0, 0, 0.45),
    inset 0 1px 0 rgba(255, 255, 255, 0.12);
  animation: card-in 0.8s cubic-bezier(0.16, 1, 0.3, 1);
}

@keyframes card-in {
  from {
    opacity: 0;
    transform: translateY(40px) scale(0.96);
  }
  to {
    opacity: 1;
    transform: translateY(0) scale(1);
  }
}

/* 渐变描边光晕 */
.card-glow {
  position: absolute;
  inset: -2px;
  border-radius: 24px;
  padding: 2px;
  background: linear-gradient(135deg, rgba(0, 229, 255, 0.8), rgba(124, 58, 237, 0.8), rgba(236, 72, 153, 0.8));
  -webkit-mask: linear-gradient(#fff 0 0) content-box, linear-gradient(#fff 0 0);
  -webkit-mask-composite: xor;
  mask-composite: exclude;
  pointer-events: none;
  animation: glow-pulse 4s ease-in-out infinite;
}

@keyframes glow-pulse {
  0%,
  100% {
    opacity: 0.55;
  }
  50% {
    opacity: 1;
  }
}

/* ========== 头部 ========== */
.register-header {
  text-align: center;
  margin-bottom: 26px;
}

.logo {
  width: 62px;
  height: 62px;
  margin: 0 auto 14px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 18px;
  color: #fff;
  background: linear-gradient(135deg, #00e5ff, #7c3aed 55%, #ec4899);
  box-shadow: 0 10px 30px rgba(124, 58, 237, 0.45);
  animation: logo-float 3s ease-in-out infinite;
}

.logo svg {
  width: 30px;
  height: 30px;
}

@keyframes logo-float {
  0%,
  100% {
    transform: translateY(0);
  }
  50% {
    transform: translateY(-6px);
  }
}

.register-header h1 {
  margin: 0;
  font-size: 26px;
  font-weight: 700;
  color: #fff;
  letter-spacing: 1px;
}

.register-header p {
  margin: 8px 0 0;
  font-size: 14px;
  color: rgba(255, 255, 255, 0.55);
}

/* ========== 表单 ========== */
.field {
  margin-bottom: 16px;
}

.field label {
  display: block;
  margin-bottom: 8px;
  font-size: 13px;
  color: rgba(255, 255, 255, 0.75);
  letter-spacing: 0.5px;
}

.input-wrap {
  position: relative;
  display: flex;
  align-items: center;
  border-radius: 12px;
  background: rgba(255, 255, 255, 0.07);
  border: 1px solid rgba(255, 255, 255, 0.12);
  transition: all 0.3s ease;
}

.input-wrap:hover {
  background: rgba(255, 255, 255, 0.1);
}

.input-wrap.is-focused {
  background: rgba(255, 255, 255, 0.12);
  border-color: rgba(0, 229, 255, 0.8);
  box-shadow: 0 0 0 3px rgba(0, 229, 255, 0.18), 0 8px 24px rgba(0, 229, 255, 0.15);
}

.input-wrap svg {
  width: 18px;
  height: 18px;
  margin-left: 14px;
  color: rgba(255, 255, 255, 0.45);
  flex-shrink: 0;
  transition: color 0.3s ease;
}

.input-wrap.is-focused svg {
  color: #00e5ff;
}

.input-wrap input {
  flex: 1;
  padding: 13px 14px 13px 12px;
  border: none;
  outline: none;
  background: transparent;
  color: #fff;
  font-size: 14px;
  letter-spacing: 0.5px;
  min-width: 0;
}

.input-wrap input::placeholder {
  color: rgba(255, 255, 255, 0.35);
}

.pwd-toggle {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  margin-right: 6px;
  border: none;
  background: transparent;
  color: rgba(255, 255, 255, 0.45);
  cursor: pointer;
  border-radius: 10px;
  transition: color 0.3s ease, background 0.3s ease;
}

.pwd-toggle:hover {
  color: #fff;
  background: rgba(255, 255, 255, 0.08);
}

.pwd-toggle svg {
  width: 18px;
  height: 18px;
  margin: 0;
}

/* ========== 注册按钮 ========== */
.register-btn {
  position: relative;
  width: 100%;
  padding: 14px;
  margin-top: 6px;
  border: none;
  border-radius: 12px;
  font-size: 15px;
  font-weight: 700;
  letter-spacing: 6px;
  color: #fff;
  cursor: pointer;
  background: linear-gradient(120deg, #00e5ff, #7c3aed 50%, #ec4899);
  background-size: 220% 100%;
  background-position: 0% 0%;
  box-shadow: 0 10px 28px rgba(124, 58, 237, 0.4);
  transition: background-position 0.6s ease, transform 0.2s ease, box-shadow 0.3s ease;
  overflow: hidden;
}

.register-btn::before {
  content: '';
  position: absolute;
  top: 0;
  left: -100%;
  width: 60%;
  height: 100%;
  background: linear-gradient(120deg, transparent, rgba(255, 255, 255, 0.45), transparent);
  transform: skewX(-20deg);
  transition: left 0.7s ease;
}

.register-btn:hover:not(:disabled) {
  background-position: 100% 0%;
  transform: translateY(-2px);
  box-shadow: 0 14px 36px rgba(124, 58, 237, 0.55);
}

.register-btn:hover:not(:disabled)::before {
  left: 130%;
}

.register-btn:active:not(:disabled) {
  transform: translateY(0) scale(0.98);
}

.register-btn:disabled {
  opacity: 0.75;
  cursor: not-allowed;
}

.btn-text {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}

.spinner {
  width: 18px;
  height: 18px;
  border: 2px solid rgba(255, 255, 255, 0.3);
  border-top-color: #fff;
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
  display: inline-block;
  vertical-align: middle;
  margin-right: 8px;
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

/* ========== 错误提示 ========== */
/* 字段级错误：输入框红框 */
.input-wrap.is-error {
  border-color: rgba(236, 72, 153, 0.8);
  box-shadow: 0 0 0 3px rgba(236, 72, 153, 0.15);
}

.input-wrap.is-error svg {
  color: #ff8fa3;
}

/* 字段级错误：输入框下方提示文字 */
.field-error {
  margin: 6px 2px 0;
  font-size: 12px;
  line-height: 1.4;
  color: #ff8fa3;
}

.error-msg {
  margin: 14px 0 0;
  padding: 10px 14px;
  border-radius: 10px;
  font-size: 13px;
  color: #ff8fa3;
  background: rgba(236, 72, 153, 0.12);
  border: 1px solid rgba(236, 72, 153, 0.35);
  text-align: center;
}

.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.3s ease, transform 0.3s ease;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
  transform: translateY(-6px);
}

/* ========== 底部 ========== */
.footer-tip {
  margin: 22px 0 0;
  text-align: center;
  font-size: 13px;
  color: rgba(255, 255, 255, 0.5);
}

.footer-tip a {
  color: rgba(0, 229, 255, 0.85);
  text-decoration: none;
  transition: color 0.3s ease, text-shadow 0.3s ease;
}

.footer-tip a:hover {
  color: #00e5ff;
  text-shadow: 0 0 12px rgba(0, 229, 255, 0.6);
}

/* ========== 响应式 ========== */
@media (max-width: 480px) {
  .register-card {
    padding: 28px 24px 20px;
  }

  .register-header h1 {
    font-size: 22px;
  }
}
</style>
