// 提醒通知组合式函数
import { ref, onMounted, onUnmounted } from 'vue'
import { requestNotificationPermission, showNotification, hasNotificationPermission } from '../utils/notifications'
import { showReminderNotification, showSmartNotification, initNotificationEnhancement } from '../utils/notifications-enhanced'
import { showTimeBasedNotification, showLocationBasedNotification, showContextBasedNotification, showNotificationWithPriority, NotificationPriority } from '../utils/notifications-mobile'
import { api } from '../api/api'

let pollInterval = null

export function useReminderNotifications() {
  const enabled = ref(false)
  const polling = ref(false)

  // 开始轮询提醒
  async function startPolling() {
    if (polling.value) return

    // 请求通知权限
    if (!hasNotificationPermission()) {
      const granted = await requestNotificationPermission()
      if (!granted) {
        alert('需要通知权限才能接收提醒通知')
        return
      }
    }

    enabled.value = true
    polling.value = true

    // 立即检查一次
    checkReminders()

    // 每30秒检查一次
    pollInterval = setInterval(() => {
      checkReminders()
    }, 30000)
  }

  // 停止轮询
  function stopPolling() {
    if (pollInterval) {
      clearInterval(pollInterval)
      pollInterval = null
    }
    polling.value = false
  }

  // 检查到期的提醒
  async function checkReminders() {
    try {
      const reminders = await api.pullDueReminders({
        limit: 10,
        cooldown: 60,
        claim: true
      })

      if (reminders && reminders.length > 0) {
        reminders.forEach(reminder => {
          // 使用移动端增强的通知功能（基于时间、上下文）
          showTimeBasedNotification('提醒', {
            body: reminder.text || '您有一个提醒',
            tag: `reminder-${reminder.id}`,
            icon: '/favicon.ico',
            requireInteraction: false,
            duration: 10000,
            url: '/reminders',
            onClick: () => {
              window.location.href = '/reminders'
            },
            data: {
              reminder_id: reminder.id,
              type: 'reminder'
            }
          })
        })
      }
    } catch (error) {
      console.error('检查提醒失败:', error)
    }
  }

  // 初始化
  onMounted(async () => {
    // 初始化通知增强功能
    initNotificationEnhancement()
    
    // 检查是否已启用通知
    const saved = localStorage.getItem('reminder_notifications_enabled')
    if (saved === 'true') {
      await startPolling()
    }
  })

  onUnmounted(() => {
    stopPolling()
  })

  return {
    enabled,
    polling,
    startPolling,
    stopPolling,
    checkReminders
  }
}

