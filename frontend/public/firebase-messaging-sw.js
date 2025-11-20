/**
 * Firebase Cloud Messaging Service Worker
 * 用于接收后台推送通知
 */

// 导入 Firebase SDK（如果使用 CDN）
// importScripts('https://www.gstatic.com/firebasejs/9.0.0/firebase-app-compat.js')
// importScripts('https://www.gstatic.com/firebasejs/9.0.0/firebase-messaging-compat.js')

// 如果使用 npm 包，需要使用构建工具打包 Service Worker
// 这里提供一个基础版本，实际使用时需要根据项目配置调整

self.addEventListener('install', (event) => {
  console.log('Firebase Messaging Service Worker 安装中...')
  self.skipWaiting()
})

self.addEventListener('activate', (event) => {
  console.log('Firebase Messaging Service Worker 激活')
  event.waitUntil(self.clients.claim())
})

// 监听推送消息
self.addEventListener('push', (event) => {
  console.log('收到推送消息:', event)
  
  let notificationData = {
    title: '新通知',
    body: '您有一条新消息',
    icon: '/favicon.ico',
    badge: '/favicon.ico',
    tag: 'default',
    data: {}
  }

  if (event.data) {
    try {
      const payload = event.data.json()
      notificationData = {
        title: payload.notification?.title || payload.data?.title || notificationData.title,
        body: payload.notification?.body || payload.data?.body || notificationData.body,
        icon: payload.notification?.icon || payload.data?.icon || notificationData.icon,
        badge: payload.notification?.badge || notificationData.badge,
        tag: payload.data?.tag || payload.notification?.tag || notificationData.tag,
        data: payload.data || {},
        requireInteraction: payload.data?.priority === 'high',
        actions: payload.data?.actions || []
      }
    } catch (e) {
      console.error('解析推送数据失败:', e)
      const text = event.data.text()
      if (text) {
        notificationData.body = text
      }
    }
  }

  event.waitUntil(
    self.registration.showNotification(notificationData.title, {
      body: notificationData.body,
      icon: notificationData.icon,
      badge: notificationData.badge,
      tag: notificationData.tag,
      data: notificationData.data,
      requireInteraction: notificationData.requireInteraction,
      actions: notificationData.actions
    })
  )
})

// 监听通知点击
self.addEventListener('notificationclick', (event) => {
  console.log('通知被点击:', event)
  
  event.notification.close()

  const data = event.notification.data || {}
  const url = data.url || '/'

  event.waitUntil(
    clients.matchAll({ type: 'window', includeUncontrolled: true }).then((clientList) => {
      // 如果已有窗口打开，聚焦它
      for (let i = 0; i < clientList.length; i++) {
        const client = clientList[i]
        if (client.url === url && 'focus' in client) {
          return client.focus()
        }
      }
      // 否则打开新窗口
      if (clients.openWindow) {
        return clients.openWindow(url)
      }
    })
  )
})

// 监听消息（用于前台消息）
self.addEventListener('message', (event) => {
  console.log('Service Worker 收到消息:', event.data)
  
  if (event.data && event.data.type === 'PUSH_NOTIFICATION') {
    const payload = event.data.payload
    self.registration.showNotification(
      payload.notification?.title || payload.data?.title || '新通知',
      {
        body: payload.notification?.body || payload.data?.body || '',
        icon: payload.notification?.icon || payload.data?.icon || '/favicon.ico',
        badge: '/favicon.ico',
        tag: payload.data?.tag || 'default',
        data: payload.data || {},
        requireInteraction: payload.data?.priority === 'high',
        actions: payload.data?.actions || []
      }
    )
  }
})

