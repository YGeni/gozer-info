// ========== 登录态管理 ==========
// 使用 sessionStorage：关闭浏览器/标签页后自动清空，重新进入必须登录
const TOKEN_KEY = 'token'
const ACCOUNT_KEY = 'account'
const USERNAME_KEY = 'username'
const ROLE_KEY = 'role'
const LAST_ACTIVITY_KEY = 'last_activity'

// 空闲超时时间（毫秒），默认 30 分钟无操作自动退出
const IDLE_TIMEOUT = 30 * 60 * 1000

let checkTimer = null

export function getToken() {
  return sessionStorage.getItem(TOKEN_KEY) || ''
}

export function getAccount() {
  return sessionStorage.getItem(ACCOUNT_KEY) || ''
}

export function getUsername() {
  return sessionStorage.getItem(USERNAME_KEY) || ''
}

export function getRole() {
  return sessionStorage.getItem(ROLE_KEY) || ''
}

// 登录成功后写入凭证，并记录最后操作时间
export function setLogin(token, account, username, role) {
  sessionStorage.setItem(TOKEN_KEY, token)
  sessionStorage.setItem(ACCOUNT_KEY, account || '')
  sessionStorage.setItem(USERNAME_KEY, username || '')
  sessionStorage.setItem(ROLE_KEY, role || 'user')
  touch()
}

// 退出登录：清除所有登录相关状态
export function clearLogin() {
  sessionStorage.removeItem(TOKEN_KEY)
  sessionStorage.removeItem(ACCOUNT_KEY)
  sessionStorage.removeItem(USERNAME_KEY)
  sessionStorage.removeItem(ROLE_KEY)
  sessionStorage.removeItem(LAST_ACTIVITY_KEY)
}

export function isLoggedIn() {
  return !!getToken()
}

// 记录最后操作时间
export function touch() {
  sessionStorage.setItem(LAST_ACTIVITY_KEY, String(Date.now()))
}

// 是否超过空闲时限
export function isIdleExpired() {
  const last = Number(sessionStorage.getItem(LAST_ACTIVITY_KEY) || 0)
  return last > 0 && Date.now() - last > IDLE_TIMEOUT
}

// 启动空闲监测：监听用户操作刷新时间，超时后回调
export function startIdleMonitor(onTimeout) {
  const events = ['mousemove', 'mousedown', 'keydown', 'touchstart', 'scroll']
  const handler = () => touch()
  events.forEach(evt => window.addEventListener(evt, handler, { passive: true }))

  // 页面每次加载也算一次操作，避免刷新后被立即判定超时
  touch()

  checkTimer = setInterval(() => {
    if (isLoggedIn() && isIdleExpired()) {
      clearLogin()
      stopIdleMonitor()
      onTimeout && onTimeout()
    }
  }, 60 * 1000)
}

export function stopIdleMonitor() {
  if (checkTimer) {
    clearInterval(checkTimer)
    checkTimer = null
  }
}
