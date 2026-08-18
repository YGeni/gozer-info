import { createApp } from 'vue'
import App from './App.vue'
import router from './router'
import { startIdleMonitor } from './utils/auth'

// 启动空闲监测：30 分钟无操作自动退出登录并跳回登录页
startIdleMonitor(() => {
  router.push('/')
})

createApp(App).use(router).mount('#app')
