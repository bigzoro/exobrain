// 移动端通知增强

import { getCurrentPosition } from './location'

// 通知分组
const notificationGroups = new Map()

// 通知优先级
const NotificationPriority = {
  LOW: 'low',
  NORMAL: 'normal',
  HIGH: 'high',
  URGENT: 'urgent'
}

// 基于位置的通知
export async function showLocationBasedNotification(title, options = {}) {
  try {
    const position = await getCurrentPosition()
    const locationData = {
      latitude: position.latitude,
      longitude: position.longitude,
      accuracy: position.accuracy
    }

    return showNotification(title, {
      ...options,
      tag: options.tag || `location-${Date.now()}`,
      data: {
        ...options.data,
        location: locationData,
        type: 'location'
      },
      badge: '/favicon.ico',
      icon: options.icon || '/favicon.ico',
      requireInteraction: options.requireInteraction !== false,
    })
  } catch (error) {
    console.error('位置通知失败:', error)
    // 回退到普通通知
    return showNotification(title, options)
  }
}

// 基于时间的通知
export function showTimeBasedNotification(title, options = {}) {
  const now = new Date()
  const hour = now.getHours()

  // 根据时间调整通知优先级和内容
  let priority = NotificationPriority.NORMAL
  if (hour >= 6 && hour < 9) {
    priority = NotificationPriority.HIGH // 早上重要通知
  } else if (hour >= 22 || hour < 6) {
    priority = NotificationPriority.LOW // 夜间降低优先级
  }

  return showNotification(title, {
    ...options,
    tag: options.tag || `time-${Date.now()}`,
    data: {
      ...options.data,
      time: now.toISOString(),
      hour: hour,
      type: 'time',
      priority: priority
    },
    badge: '/favicon.ico',
    icon: options.icon || '/favicon.ico',
  })
}

// 基于上下文的通知
export function showContextBasedNotification(title, options = {}) {
  const context = {
    url: window.location.href,
    path: window.location.pathname,
    timestamp: new Date().toISOString(),
    userAgent: navigator.userAgent,
    ...options.context
  }

  return showNotification(title, {
    ...options,
    tag: options.tag || `context-${Date.now()}`,
    data: {
      ...options.data,
      context: context,
      type: 'context'
    },
    badge: '/favicon.ico',
    icon: options.icon || '/favicon.ico',
  })
}

// 带优先级的通知
export function showNotificationWithPriority(title, priority, options = {}) {
  const priorityConfig = {
    [NotificationPriority.LOW]: {
      requireInteraction: false,
      silent: true,
      vibrate: []
    },
    [NotificationPriority.NORMAL]: {
      requireInteraction: false,
      silent: false,
      vibrate: [200]
    },
    [NotificationPriority.HIGH]: {
      requireInteraction: true,
      silent: false,
      vibrate: [200, 100, 200]
    },
    [NotificationPriority.URGENT]: {
      requireInteraction: true,
      silent: false,
      vibrate: [200, 100, 200, 100, 200]
    }
  }

  const config = priorityConfig[priority] || priorityConfig[NotificationPriority.NORMAL]

  return showNotification(title, {
    ...config,
    ...options,
    tag: options.tag || `priority-${priority}-${Date.now()}`,
    data: {
      ...options.data,
      priority: priority,
      type: 'priority'
    },
    badge: '/favicon.ico',
    icon: options.icon || '/favicon.ico',
  })
}

// 分组通知
export function showGroupedNotification(groupId, title, options = {}) {
  if (!notificationGroups.has(groupId)) {
    notificationGroups.set(groupId, [])
  }

  const group = notificationGroups.get(groupId)
  group.push({
    title,
    options,
    timestamp: Date.now()
  })

  // 如果组内通知超过5个，显示汇总通知
  if (group.length >= 5) {
    const summaryTitle = `${group.length} 条新通知`
    const summaryBody = group.slice(-5).map(n => n.title).join('、')
    
    // 关闭组内其他通知
    group.slice(0, -5).forEach(notif => {
      if (notif.notification) {
        notif.notification.close()
      }
    })

    return showNotification(summaryTitle, {
      body: summaryBody,
      tag: `group-${groupId}`,
      data: {
        groupId: groupId,
        count: group.length,
        type: 'group'
      },
      badge: '/favicon.ico',
      icon: options.icon || '/favicon.ico',
      requireInteraction: true,
    })
  }

  // 显示单个通知
  return showNotification(title, {
    ...options,
    tag: `group-${groupId}-${Date.now()}`,
    data: {
      groupId: groupId,
      type: 'group'
    },
    badge: '/favicon.ico',
    icon: options.icon || '/favicon.ico',
  })
}

// 清除通知组
export function clearNotificationGroup(groupId) {
  const group = notificationGroups.get(groupId)
  if (group) {
    group.forEach(notif => {
      if (notif.notification) {
        notif.notification.close()
      }
    })
    notificationGroups.delete(groupId)
  }
}

// 基础通知函数
async function showNotification(title, options = {}) {
  if (!('Notification' in window)) {
    console.warn('浏览器不支持通知')
    return null
  }

  if (Notification.permission !== 'granted') {
    const permission = await Notification.requestPermission()
    if (permission !== 'granted') {
      console.warn('通知权限未授予')
      return null
    }
  }

  const notification = new Notification(title, {
    body: options.body || '',
    icon: options.icon || '/favicon.ico',
    badge: options.badge || '/favicon.ico',
    tag: options.tag,
    data: options.data,
    requireInteraction: options.requireInteraction || false,
    silent: options.silent || false,
    vibrate: options.vibrate,
    timestamp: Date.now(),
    ...options
  })

  // 点击通知的处理
  notification.onclick = (event) => {
    event.preventDefault()
    if (options.onClick) {
      options.onClick(event)
    } else if (options.data?.url) {
      window.focus()
      window.location.href = options.data.url
    }
    notification.close()
  }

  // 自动关闭（如果设置了duration）
  if (options.duration) {
    setTimeout(() => {
      notification.close()
    }, options.duration)
  }

  return notification
}

// 初始化移动端通知增强
export function initNotificationEnhancement() {
  // 可以在这里添加初始化逻辑
  // 例如：请求通知权限、设置默认配置等
  if ('Notification' in window && Notification.permission === 'default') {
    // 可以提示用户授予通知权限
  }
}

// 导出优先级常量
export { NotificationPriority }

