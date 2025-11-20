// 浏览器通知工具

let notificationPermission = null

// 请求通知权限
export async function requestNotificationPermission() {
  if (!('Notification' in window)) {
    console.warn('此浏览器不支持通知')
    return false
  }

  if (Notification.permission === 'granted') {
    return true
  }

  if (Notification.permission === 'default') {
    const permission = await Notification.requestPermission()
    notificationPermission = permission
    return permission === 'granted'
  }

  return false
}

// 显示通知
export function showNotification(title, options = {}) {
  if (!('Notification' in window)) {
    return null
  }

  if (Notification.permission !== 'granted') {
    console.warn('通知权限未授予')
    return null
  }

  const notification = new Notification(title, {
    body: options.body || '',
    icon: options.icon || '/favicon.ico',
    tag: options.tag || 'default',
    requireInteraction: options.requireInteraction || false,
    ...options
  })

  // 点击通知时聚焦窗口
  notification.onclick = () => {
    window.focus()
    if (options.onClick) {
      options.onClick()
    }
    notification.close()
  }

  // 自动关闭（如果设置了时间）
  if (options.duration) {
    setTimeout(() => {
      notification.close()
    }, options.duration)
  }

  return notification
}

// 检查通知权限
export function hasNotificationPermission() {
  return 'Notification' in window && Notification.permission === 'granted'
}

