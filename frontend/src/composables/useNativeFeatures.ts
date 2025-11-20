/**
 * 原生功能组合式函数
 * 统一管理原生通知、后台任务、快捷方式等功能
 */
import { ref, onMounted, onUnmounted } from 'vue'
import { 
  showRichNotification, 
  NotificationGroups, 
  NotificationActions,
  NotificationPriority,
  requestNotificationPermissions,
  hasNotificationPermission
} from '../utils/native-notifications'
import {
  initBackgroundTasks,
  backgroundTaskManager,
  BackgroundTaskType,
  startLocationMonitoring,
  stopLocationMonitoring,
  startBackgroundSync,
  stopBackgroundSync
} from '../utils/background-tasks'
import {
  initAppShortcuts,
  shortcutManager,
  ShortcutType,
  registerShortcutHandler
} from '../utils/app-shortcuts'
import { api } from '../api/api'

export function useNativeFeatures() {
  const notificationsEnabled = ref(false)
  const locationMonitoringEnabled = ref(false)
  const backgroundSyncEnabled = ref(true)

  /**
   * 初始化原生功能
   */
  async function init() {
    // 初始化后台任务
    initBackgroundTasks()

    // 初始化快捷方式
    initAppShortcuts()

    // 检查通知权限
    const hasPermission = await hasNotificationPermission()
    notificationsEnabled.value = hasPermission

    // 从localStorage读取设置
    const savedLocationMonitoring = localStorage.getItem('location_monitoring_enabled')
    if (savedLocationMonitoring === 'true') {
      await enableLocationMonitoring()
    }

    const savedBackgroundSync = localStorage.getItem('background_sync_enabled')
    if (savedBackgroundSync === 'false') {
      disableBackgroundSync()
    }

    // 注册快捷方式处理器
    setupShortcutHandlers()
  }

  /**
   * 请求通知权限
   */
  async function requestNotificationPermission(): Promise<boolean> {
    const granted = await requestNotificationPermissions()
    notificationsEnabled.value = granted
    return granted
  }

  /**
   * 显示提醒通知（带操作按钮）
   */
  async function showReminderNotification(reminder: any) {
    if (!notificationsEnabled.value) {
      const granted = await requestNotificationPermission()
      if (!granted) return
    }

    const actions = [
      {
        id: NotificationActions.COMPLETE,
        title: '完成',
        icon: 'check'
      },
      {
        id: NotificationActions.DELAY,
        title: '延迟',
        icon: 'clock'
      },
      {
        id: NotificationActions.VIEW,
        title: '查看',
        icon: 'eye'
      }
    ]

    await showRichNotification({
      title: '提醒',
      body: reminder.text || '您有一个提醒',
      id: reminder.id,
      group: NotificationGroups.REMINDERS,
      priority: NotificationPriority.HIGH,
      actions,
      data: {
        reminder_id: reminder.id,
        type: 'reminder',
        url: '/reminders'
      }
    })
  }

  /**
   * 显示建议通知
   */
  async function showSuggestionNotification(suggestion: any) {
    if (!notificationsEnabled.value) {
      const granted = await requestNotificationPermission()
      if (!granted) return
    }

    await showRichNotification({
      title: suggestion.title || '智能建议',
      body: suggestion.content || '',
      group: NotificationGroups.SUGGESTIONS,
      priority: suggestion.priority >= 4 ? NotificationPriority.HIGH : NotificationPriority.NORMAL,
      data: {
        suggestion_id: suggestion.id,
        type: 'suggestion',
        action: suggestion.action,
        action_data: suggestion.action_data,
        url: getSuggestionUrl(suggestion)
      }
    })
  }

  /**
   * 获取建议跳转URL
   */
  function getSuggestionUrl(suggestion: any): string {
    if (suggestion.action === 'view_today_reminders' || suggestion.action === 'view_reminder') {
      return '/reminders'
    } else if (suggestion.action === 'view_promises' || suggestion.action === 'view_promise') {
      return '/promises'
    } else if (suggestion.action === 'view_person') {
      const personId = suggestion.action_data?.person_id
      return personId ? `/people/${personId}` : '/people'
    } else if (suggestion.action === 'view_activity_stats') {
      return '/dashboard'
    }
    return '/dashboard'
  }

  /**
   * 启用位置监控
   */
  async function enableLocationMonitoring(interval: number = 5 * 60 * 1000): Promise<boolean> {
    const success = await startLocationMonitoring(interval)
    if (success) {
      locationMonitoringEnabled.value = true
      localStorage.setItem('location_monitoring_enabled', 'true')
    }
    return success
  }

  /**
   * 禁用位置监控
   */
  function disableLocationMonitoring() {
    stopLocationMonitoring()
    locationMonitoringEnabled.value = false
    localStorage.setItem('location_monitoring_enabled', 'false')
  }

  /**
   * 启用后台同步
   */
  function enableBackgroundSync(interval: number = 10 * 60 * 1000) {
    startBackgroundSync(interval)
    backgroundSyncEnabled.value = true
    localStorage.setItem('background_sync_enabled', 'true')
  }

  /**
   * 禁用后台同步
   */
  function disableBackgroundSync() {
    stopBackgroundSync()
    backgroundSyncEnabled.value = false
    localStorage.setItem('background_sync_enabled', 'false')
  }

  /**
   * 设置快捷方式处理器
   */
  function setupShortcutHandlers() {
    // 创建笔记快捷方式
    registerShortcutHandler(ShortcutType.CREATE_NOTE, async (data) => {
      const event = new CustomEvent('native-shortcut-create-note', { detail: data })
      window.dispatchEvent(event)
    })

    // 创建提醒快捷方式
    registerShortcutHandler(ShortcutType.CREATE_REMINDER, async (data) => {
      const event = new CustomEvent('native-shortcut-create-reminder', { detail: data })
      window.dispatchEvent(event)
    })

    // 搜索快捷方式
    registerShortcutHandler(ShortcutType.SEARCH, async (data) => {
      const event = new CustomEvent('native-shortcut-search', { detail: data })
      window.dispatchEvent(event)
    })
  }

  /**
   * 监听通知操作
   */
  function setupNotificationActionListeners() {
    window.addEventListener('notification-action', async (event: any) => {
      const { actionId, data } = event.detail

      if (data?.type === 'reminder') {
        const reminderId = data.reminder_id

        if (actionId === NotificationActions.COMPLETE) {
          // 完成提醒
          try {
            await api.updateReminder(reminderId, { status: 'done' })
            // 显示成功通知
            await showRichNotification({
              title: '提醒已完成',
              body: '提醒已标记为完成',
              priority: NotificationPriority.LOW
            })
          } catch (error) {
            console.error('完成提醒失败:', error)
          }
        } else if (actionId === NotificationActions.DELAY) {
          // 延迟提醒（延迟1小时）
          try {
            const delayTime = new Date(Date.now() + 60 * 60 * 1000)
            await api.updateReminder(reminderId, { 
              when_at: delayTime.toISOString()
            })
            await showRichNotification({
              title: '提醒已延迟',
              body: '提醒已延迟1小时',
              priority: NotificationPriority.LOW
            })
          } catch (error) {
            console.error('延迟提醒失败:', error)
          }
        } else if (actionId === NotificationActions.VIEW) {
          // 查看提醒
          window.location.href = '/reminders'
        }
      }
    })
  }

  /**
   * 获取后台任务状态
   */
  function getBackgroundTaskStatus() {
    return backgroundTaskManager.getAllTaskStatuses()
  }

  onMounted(() => {
    init()
    setupNotificationActionListeners()

    // 监听到期提醒事件
    window.addEventListener('due-reminders', async (event: any) => {
      const { reminders } = event.detail
      for (const reminder of reminders) {
        await showReminderNotification(reminder)
      }
    })
  })

  onUnmounted(() => {
    // 清理
  })

  return {
    notificationsEnabled,
    locationMonitoringEnabled,
    backgroundSyncEnabled,
    requestNotificationPermission,
    showReminderNotification,
    showSuggestionNotification,
    enableLocationMonitoring,
    disableLocationMonitoring,
    enableBackgroundSync,
    disableBackgroundSync,
    getBackgroundTaskStatus
  }
}

