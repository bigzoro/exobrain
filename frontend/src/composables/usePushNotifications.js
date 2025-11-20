/**
 * 推送通知组合式函数
 */
import { ref, onMounted, onUnmounted } from 'vue'
import { 
  initPushNotifications, 
  registerPushDevice, 
  unregisterPushDevice,
  isPushInitialized,
  getPushToken
} from '../utils/push-notifications'
import { api } from '../api/api'

export function usePushNotifications() {
  const initialized = ref(false)
  const registered = ref(false)
  const error = ref(null)
  const token = ref(null)

  // 初始化推送通知
  async function initialize() {
    if (initialized.value) {
      return { success: true, token: token.value }
    }

    try {
      error.value = null
      const result = await initPushNotifications()
      
      if (result.success) {
        initialized.value = true
        token.value = result.token
        
        // 自动注册设备
        await register()
        
        return result
      } else {
        error.value = result.error
        return result
      }
    } catch (err) {
      error.value = err.message
      return { success: false, error: err.message }
    }
  }

  // 注册设备
  async function register(platform = 'web') {
    if (!initialized.value) {
      const initResult = await initialize()
      if (!initResult.success) {
        return initResult
      }
    }

    try {
      const result = await registerPushDevice(platform)
      if (result.success) {
        registered.value = true
      } else {
        error.value = result.error
      }
      return result
    } catch (err) {
      error.value = err.message
      return { success: false, error: err.message }
    }
  }

  // 注销设备
  async function unregister() {
    try {
      const result = await unregisterPushDevice()
      if (result.success) {
        registered.value = false
        initialized.value = false
        token.value = null
      }
      return result
    } catch (err) {
      error.value = err.message
      return { success: false, error: err.message }
    }
  }

  // 监听推送通知事件
  function setupNotificationListener() {
    const handler = (event) => {
      const { title, body, data } = event.detail
      console.log('收到推送通知:', { title, body, data })
      
      // 可以在这里处理通知点击等逻辑
      // 例如：跳转到特定页面
      if (data?.url) {
        window.location.href = data.url
      }
    }

    window.addEventListener('push-notification', handler)
    return () => {
      window.removeEventListener('push-notification', handler)
    }
  }

  // 组件挂载时初始化
  onMounted(async () => {
    // 检查是否已初始化
    if (isPushInitialized()) {
      initialized.value = true
      token.value = getPushToken()
      registered.value = true
    } else {
      // 自动初始化（可选）
      // await initialize()
    }

    // 设置通知监听器
    const cleanup = setupNotificationListener()
    onUnmounted(cleanup)
  })

  return {
    initialized,
    registered,
    error,
    token,
    initialize,
    register,
    unregister
  }
}

