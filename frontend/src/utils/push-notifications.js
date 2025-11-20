/**
 * 推送通知工具
 * 支持 FCM (Firebase Cloud Messaging) 和 Web Push API
 */

let messaging = null
let serviceWorkerRegistration = null
let fcmToken = null
let isInitialized = false

/**
 * 初始化推送通知
 */
export async function initPushNotifications() {
  if (isInitialized) {
    return { success: true, token: fcmToken }
  }

  try {
    // 检查浏览器支持
    if (!('Notification' in window)) {
      console.warn('此浏览器不支持通知')
      return { success: false, error: '浏览器不支持通知' }
    }

    // 检查 Service Worker 支持
    if (!('serviceWorker' in navigator)) {
      console.warn('此浏览器不支持 Service Worker')
      return { success: false, error: '浏览器不支持 Service Worker' }
    }

    // 注册 Service Worker
    try {
      const registration = await navigator.serviceWorker.register('/firebase-messaging-sw.js')
      serviceWorkerRegistration = registration
      console.log('Service Worker 注册成功', registration)
    } catch (error) {
      console.error('Service Worker 注册失败:', error)
      // 如果 Firebase Service Worker 不存在，尝试注册通用 Service Worker
      try {
        const registration = await navigator.serviceWorker.register('/sw.js')
        serviceWorkerRegistration = registration
      } catch (err) {
        console.error('通用 Service Worker 注册也失败:', err)
        return { success: false, error: 'Service Worker 注册失败' }
      }
    }

    // 请求通知权限
    const permission = await Notification.requestPermission()
    if (permission !== 'granted') {
      return { success: false, error: '通知权限被拒绝' }
    }

    // 尝试初始化 Firebase Messaging
    try {
      // 动态导入 Firebase（如果已安装）
      let initializeApp, getApps, getMessaging, getToken, onMessage
      
      // 检查是否在全局作用域中可用
      if (typeof window !== 'undefined' && window.firebase) {
        const firebase = window.firebase
        initializeApp = firebase.initializeApp
        getApps = firebase.apps
        getMessaging = firebase.messaging
        getToken = firebase.messaging?.getToken
        onMessage = firebase.messaging?.onMessage
      } else {
        // 尝试动态导入
        try {
          // @ts-ignore - 可选依赖，可能不存在
          const firebaseApp = await import('firebase/app')
          // @ts-ignore
          const firebaseMessaging = await import('firebase/messaging')
          // 检查是否是虚拟模块
          if (firebaseApp.__isVirtualModule || firebaseApp.default?.__isVirtualModule || 
              firebaseApp.firebaseApp?.__isVirtualModule) {
            // 这是虚拟模块，使用 Web Push API
            console.warn('Firebase 未安装，使用 Web Push API')
            return await initWebPushAPI()
          }
          // 处理不同的导出方式
          const firebaseAppObj = firebaseApp.firebaseApp || firebaseApp.default || firebaseApp
          const firebaseMessagingObj = firebaseMessaging.firebaseMessaging || firebaseMessaging.default || firebaseMessaging
          initializeApp = firebaseAppObj.initializeApp
          getApps = firebaseAppObj.getApps
          getMessaging = firebaseMessagingObj.getMessaging
          getToken = firebaseMessagingObj.getToken
          onMessage = firebaseMessagingObj.onMessage
        } catch (importError) {
          // Firebase 未安装，使用 Web Push API
          console.warn('Firebase 未安装，使用 Web Push API')
          return await initWebPushAPI()
        }
      }
      
      // 检查是否已初始化
      if (!initializeApp || !getApps || !getMessaging) {
        console.warn('Firebase 功能不可用，使用 Web Push API')
        return await initWebPushAPI()
      }
      
      let app
      const apps = getApps()
      if (apps.length === 0) {
        // 从环境变量或配置获取 Firebase 配置
        const firebaseConfig = getFirebaseConfig()
        if (!firebaseConfig) {
          console.warn('Firebase 配置未找到，使用 Web Push API')
          return await initWebPushAPI()
        }
        app = initializeApp(firebaseConfig)
      } else {
        app = apps[0]
      }

      messaging = getMessaging(app)
      
      // 获取 FCM Token
      const token = await getToken(messaging, {
        vapidKey: firebaseConfig?.vapidKey,
        serviceWorkerRegistration: serviceWorkerRegistration
      })

      if (token) {
        fcmToken = token
        console.log('FCM Token 获取成功:', token)
        
        // 监听前台消息
        onMessage(messaging, (payload) => {
          console.log('收到前台消息:', payload)
          showNotificationFromPayload(payload)
        })

        isInitialized = true
        return { success: true, token, platform: 'fcm' }
      } else {
        console.warn('无法获取 FCM Token，使用 Web Push API')
        return await initWebPushAPI()
      }
    } catch (error) {
      console.warn('Firebase 初始化失败，使用 Web Push API:', error)
      return await initWebPushAPI()
    }
  } catch (error) {
    console.error('推送通知初始化失败:', error)
    return { success: false, error: error.message }
  }
}

/**
 * 初始化 Web Push API（备用方案）
 */
async function initWebPushAPI() {
  try {
    // 使用 Web Push API
    if (!('PushManager' in window)) {
      return { success: false, error: '浏览器不支持 Push API' }
    }

    const registration = serviceWorkerRegistration || await navigator.serviceWorker.ready
    
    // 检查是否已有订阅
    let subscription = await registration.pushManager.getSubscription()
    
    if (!subscription) {
      // 创建新的订阅
      // 注意：需要从服务器获取 VAPID 公钥
      const vapidPublicKey = await getVAPIDPublicKey()
      if (!vapidPublicKey) {
        return { success: false, error: '无法获取 VAPID 公钥' }
      }

      subscription = await registration.pushManager.subscribe({
        userVisibleOnly: true,
        applicationServerKey: urlBase64ToUint8Array(vapidPublicKey)
      })
    }

    // 将订阅信息转换为 token 格式（用于统一接口）
    const token = btoa(JSON.stringify(subscription))
    fcmToken = token
    isInitialized = true

    // 监听推送消息
    navigator.serviceWorker.addEventListener('message', (event) => {
      if (event.data && event.data.type === 'PUSH_NOTIFICATION') {
        showNotificationFromPayload(event.data.payload)
      }
    })

    return { success: true, token, platform: 'webpush' }
  } catch (error) {
    console.error('Web Push API 初始化失败:', error)
    return { success: false, error: error.message }
  }
}

/**
 * 获取 Firebase 配置
 */
function getFirebaseConfig() {
  // 从环境变量或全局配置获取
  if (window.FIREBASE_CONFIG) {
    return window.FIREBASE_CONFIG
  }
  
  // 从 .env 或配置文件中读取
  const config = {
    apiKey: import.meta.env.VITE_FIREBASE_API_KEY,
    authDomain: import.meta.env.VITE_FIREBASE_AUTH_DOMAIN,
    projectId: import.meta.env.VITE_FIREBASE_PROJECT_ID,
    storageBucket: import.meta.env.VITE_FIREBASE_STORAGE_BUCKET,
    messagingSenderId: import.meta.env.VITE_FIREBASE_MESSAGING_SENDER_ID,
    appId: import.meta.env.VITE_FIREBASE_APP_ID,
    vapidKey: import.meta.env.VITE_FIREBASE_VAPID_KEY
  }

  // 检查是否有必要的配置
  if (config.apiKey && config.projectId) {
    return config
  }

  return null
}

/**
 * 从服务器获取 VAPID 公钥
 */
async function getVAPIDPublicKey() {
  try {
    const { api } = await import('../api/api')
    const response = await api.getVAPIDKey()
    return response?.vapid_key || response
  } catch (error) {
    console.error('获取 VAPID 公钥失败:', error)
    // 如果服务器不支持，返回null，使用FCM
    return null
  }
}

/**
 * 将 base64 URL 转换为 Uint8Array
 */
function urlBase64ToUint8Array(base64String) {
  const padding = '='.repeat((4 - base64String.length % 4) % 4)
  const base64 = (base64String + padding)
    .replace(/\-/g, '+')
    .replace(/_/g, '/')

  const rawData = window.atob(base64)
  const outputArray = new Uint8Array(rawData.length)

  for (let i = 0; i < rawData.length; ++i) {
    outputArray[i] = rawData.charCodeAt(i)
  }
  return outputArray
}

/**
 * 注册设备到服务器
 */
export async function registerPushDevice(platform = 'web', deviceId = null, appVersion = null) {
  try {
    const { api } = await import('../api/api')
    
    const token = fcmToken || (await initPushNotifications()).token
    if (!token) {
      return { success: false, error: '无法获取推送 token' }
    }

    // 生成设备ID（如果未提供）
    if (!deviceId) {
      deviceId = getDeviceId()
    }

    const response = await api.post('/push/device/register', {
      platform,
      token,
      device_id: deviceId,
      app_version: appVersion || getAppVersion()
    })

    return { success: true, device: response }
  } catch (error) {
    console.error('注册推送设备失败:', error)
    return { success: false, error: error.message }
  }
}

/**
 * 注销设备
 */
export async function unregisterPushDevice() {
  try {
    if (!fcmToken) {
      return { success: false, error: '未找到推送 token' }
    }

    const { api } = await import('../api/api')
    await api.post('/push/device/unregister', {
      token: fcmToken
    })

    fcmToken = null
    isInitialized = false
    return { success: true }
  } catch (error) {
    console.error('注销推送设备失败:', error)
    return { success: false, error: error.message }
  }
}

/**
 * 显示来自推送的消息
 */
function showNotificationFromPayload(payload) {
  const title = payload.notification?.title || payload.data?.title || '新通知'
  const body = payload.notification?.body || payload.data?.body || ''
  const icon = payload.notification?.icon || payload.data?.icon || '/favicon.ico'
  const data = payload.data || {}

  const options = {
    body,
    icon,
    badge: '/favicon.ico',
    tag: data.tag || 'default',
    data: data,
    requireInteraction: data.priority === 'high',
    actions: data.actions || []
  }

  if (serviceWorkerRegistration) {
    serviceWorkerRegistration.showNotification(title, options)
  } else {
    new Notification(title, options)
  }

  // 触发自定义事件
  window.dispatchEvent(new CustomEvent('push-notification', {
    detail: { title, body, data }
  }))
}

/**
 * 获取设备ID
 */
function getDeviceId() {
  let deviceId = localStorage.getItem('device_id')
  if (!deviceId) {
    // 生成唯一设备ID
    deviceId = 'web_' + Date.now() + '_' + Math.random().toString(36).substr(2, 9)
    localStorage.setItem('device_id', deviceId)
  }
  return deviceId
}

/**
 * 获取应用版本
 */
function getAppVersion() {
  return import.meta.env.VITE_APP_VERSION || '1.0.0'
}

/**
 * 检查推送通知是否已初始化
 */
export function isPushInitialized() {
  return isInitialized && fcmToken !== null
}

/**
 * 获取当前推送 token
 */
export function getPushToken() {
  return fcmToken
}

