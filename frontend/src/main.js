import { createApp } from 'vue'
import App from './App.vue'
import router from './router'
import './styles/main.scss'
import { initTheme } from './utils/theme'
import { initOfflineDB, initBackgroundSync } from './utils/offline-sync'
import { initNotificationEnhancement } from './utils/notifications-enhanced'
import { initSmartPreload } from './utils/loading-optimization'

// 初始化主题
initTheme()

// 初始化离线数据库
initOfflineDB().then(() => {
  initBackgroundSync()
}).catch(err => {
  console.error('离线数据库初始化失败:', err)
})

// 初始化通知增强
initNotificationEnhancement()

// 初始化智能预加载
initSmartPreload()

createApp(App).use(router).mount('#app')