/**
 * 增强的通知功能
 * 支持通知操作、分组、智能时间等
 */

import { showNotification, hasNotificationPermission, requestNotificationPermission } from './notifications'
import { api } from '../api/api'

// 注意：不再使用 router，改用 window.location 进行导航
// 这样可以避免在模块顶层使用 useRouter() 导致的错误

// 通知分组
const notificationGroups = new Map()

/**
 * 显示带操作的通知
 */
export async function showNotificationWithActions(title, options = {}) {
  const {
    body = '',
    actions = [],
    tag = 'default',
    onClick = null,
    ...restOptions
  } = options

  // 检查权限
  if (!hasNotificationPermission()) {
    const granted = await requestNotificationPermission()
    if (!granted) {
      console.warn('通知权限未授予')
      return null
    }
  }

  // 使用 Notification API（支持 actions）
  const notification = new Notification(title, {
    body,
    icon: restOptions.icon || '/favicon.ico',
    tag,
    requireInteraction: restOptions.requireInteraction || false,
    badge: restOptions.badge || '/favicon.ico',
    ...restOptions
  })

  // 点击通知
  notification.onclick = () => {
    window.focus()
    if (onClick) {
      onClick()
    } else if (restOptions.url) {
      // 使用 window.location 代替 router.push，避免依赖 Vue Router
      window.location.href = restOptions.url
    }
    notification.close()
  }

  // 操作按钮（如果支持）
  if (actions.length > 0 && 'actions' in Notification.prototype) {
    // 注意：某些浏览器可能不支持 actions
    try {
      // 这里可以添加操作按钮逻辑
      // 但标准 Notification API 的 actions 支持有限
    } catch (e) {
      console.warn('通知操作不支持:', e)
    }
  }

  // 自动关闭
  if (restOptions.duration) {
    setTimeout(() => {
      notification.close()
    }, restOptions.duration)
  }

  return notification
}

/**
 * 显示提醒通知（带操作）
 */
export async function showReminderNotification(reminder) {
  const actions = [
    {
      action: 'done',
      title: '完成',
      icon: '/icons/check.png'
    },
    {
      action: 'snooze',
      title: '延后10分钟',
      icon: '/icons/snooze.png'
    },
    {
      action: 'view',
      title: '查看',
      icon: '/icons/view.png'
    }
  ]

  const notification = await showNotificationWithActions('提醒', {
    body: reminder.text || '您有一个提醒',
    tag: `reminder-${reminder.id}`,
    icon: '/favicon.ico',
    requireInteraction: false,
    duration: 10000,
    url: '/reminders',
    onClick: () => {
      window.location.href = '/reminders'
    }
  })

  // 处理通知操作（通过消息传递）
  if (notification) {
    // 监听来自 Service Worker 的消息
    if ('serviceWorker' in navigator) {
      navigator.serviceWorker.addEventListener('message', (event) => {
        if (event.data && event.data.type === 'notification-action') {
          handleNotificationAction(event.data.action, reminder.id)
        }
      })
    }
  }

  return notification
}

/**
 * 处理通知操作
 */
async function handleNotificationAction(action, reminderId) {
  try {
    switch (action) {
      case 'done':
        await api.updateReminder(reminderId, { status: 'done' })
        showNotification('提醒', {
          body: '提醒已标记为完成',
          duration: 3000
        })
        break
      case 'snooze':
        // 延后10分钟
        const now = new Date()
        const snoozeTime = new Date(now.getTime() + 10 * 60 * 1000)
        await api.updateReminder(reminderId, {
          when: snoozeTime.toISOString()
        })
        showNotification('提醒', {
          body: '提醒已延后10分钟',
          duration: 3000
        })
        break
      case 'view':
        window.location.href = '/reminders'
        break
    }
  } catch (error) {
    console.error('处理通知操作失败:', error)
    showNotification('错误', {
      body: '操作失败: ' + error.message,
      duration: 5000
    })
  }
}

/**
 * 分组通知
 */
export function groupNotifications(groupId, notifications) {
  if (!notificationGroups.has(groupId)) {
    notificationGroups.set(groupId, [])
  }

  const group = notificationGroups.get(groupId)
  group.push(...notifications)

  // 如果通知数量超过阈值，显示汇总通知
  if (group.length >= 3) {
    showNotification('多个提醒', {
      body: `您有 ${group.length} 个提醒`,
      tag: `group-${groupId}`,
      onClick: () => {
        window.location.href = '/reminders'
      }
    })
  }
}

/**
 * 智能通知时间
 * 根据用户活跃时间调整通知时间
 */
export function getSmartNotificationTime() {
  // 从 localStorage 获取用户活跃时间
  const activeHours = JSON.parse(localStorage.getItem('active_hours') || '[]')
  
  if (activeHours.length === 0) {
    // 默认活跃时间：9:00 - 22:00
    return { start: 9, end: 22 }
  }

  // 计算平均活跃时间
  const avgStart = Math.min(...activeHours.map(h => h.start))
  const avgEnd = Math.max(...activeHours.map(h => h.end))

  return { start: avgStart, end: avgEnd }
}

/**
 * 记录用户活跃时间
 */
export function recordActiveTime() {
  const now = new Date()
  const hour = now.getHours()

  const activeHours = JSON.parse(localStorage.getItem('active_hours') || '[]')
  activeHours.push({
    start: hour,
    end: hour + 1,
    date: now.toISOString().split('T')[0]
  })

  // 只保留最近7天的数据
  const sevenDaysAgo = new Date(now.getTime() - 7 * 24 * 60 * 60 * 1000)
  const filtered = activeHours.filter(h => {
    const date = new Date(h.date)
    return date >= sevenDaysAgo
  })

  localStorage.setItem('active_hours', JSON.stringify(filtered))
}

/**
 * 检查是否在活跃时间内
 */
export function isInActiveTime() {
  const { start, end } = getSmartNotificationTime()
  const now = new Date()
  const hour = now.getHours()

  return hour >= start && hour < end
}

/**
 * 显示智能通知（只在活跃时间内显示）
 */
export async function showSmartNotification(title, options = {}) {
  // 记录活跃时间
  recordActiveTime()

  // 检查是否在活跃时间内
  if (!isInActiveTime() && !options.urgent) {
    // 不在活跃时间，延迟到活跃时间开始
    const { start } = getSmartNotificationTime()
    const now = new Date()
    const targetTime = new Date(now)
    targetTime.setHours(start, 0, 0, 0)
    
    if (targetTime <= now) {
      targetTime.setDate(targetTime.getDate() + 1)
    }

    const delay = targetTime.getTime() - now.getTime()
    setTimeout(() => {
      showNotificationWithActions(title, options)
    }, delay)

    return null
  }

  return showNotificationWithActions(title, options)
}

/**
 * 初始化通知增强功能
 */
export function initNotificationEnhancement() {
  // 记录活跃时间
  recordActiveTime()

  // 定期记录活跃时间（每小时）
  setInterval(recordActiveTime, 60 * 60 * 1000)
}

