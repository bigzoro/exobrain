/**
 * 原生通知增强工具
 * 使用 Capacitor LocalNotifications 实现富媒体通知、通知分组、通知操作
 */
// 可选导入 Capacitor（如果未安装则使用降级方案）
let LocalNotifications: any = null
let isNativePlatform: () => boolean = () => false

// 动态加载（使用全局变量检查，避免 Vite 构建时解析）
async function loadCapacitor() {
  if (LocalNotifications) return
  
  // 检查是否在全局作用域中可用
  if (typeof window !== 'undefined' && (window as any).CapacitorLocalNotifications) {
    LocalNotifications = (window as any).CapacitorLocalNotifications
    const capacitor = await import('./capacitor')
    isNativePlatform = capacitor.isNativePlatform
    return
  }
  
  // 尝试动态导入（如果可用）
  try {
    // @ts-ignore - 可选依赖，可能不存在
    const capacitorLocalNotifications = await import('@capacitor/local-notifications')
    // 检查是否是虚拟模块
    if (capacitorLocalNotifications.__isVirtualModule || capacitorLocalNotifications.default?.__isVirtualModule) {
      console.warn('Capacitor LocalNotifications 未安装，使用浏览器通知')
      return
    }
    LocalNotifications = capacitorLocalNotifications.LocalNotifications || capacitorLocalNotifications.default?.LocalNotifications
    const capacitor = await import('./capacitor')
    isNativePlatform = capacitor.isNativePlatform
  } catch (e) {
    // Capacitor 未安装，使用降级方案
    console.warn('Capacitor LocalNotifications 未安装，使用浏览器通知')
  }
}

// 延迟加载，避免阻塞
if (typeof window !== 'undefined') {
  loadCapacitor().catch(() => {})
}

// 通知分组ID
export const NotificationGroups = {
  REMINDERS: 'reminders',
  SUGGESTIONS: 'suggestions',
  SYSTEM: 'system',
  CHAT: 'chat'
} as const

// 通知操作类型
export const NotificationActions = {
  COMPLETE: 'complete',
  DELAY: 'delay',
  VIEW: 'view',
  DISMISS: 'dismiss'
} as const

// 通知优先级
export const NotificationPriority = {
  MIN: 0,
  LOW: 1,
  DEFAULT: 2,
  HIGH: 3,
  MAX: 4
} as const

// 通知选项接口
export interface RichNotificationOptions {
  title: string
  body: string
  id?: number
  group?: string
  priority?: number
  image?: string // 图片URL或base64
  largeIcon?: string
  sound?: string
  vibrate?: number[]
  actions?: NotificationAction[]
  data?: Record<string, any>
  schedule?: Date
  ongoing?: boolean // Android: 持续通知
  autoCancel?: boolean
  channelId?: string // Android: 通知渠道
}

// 通知操作接口
export interface NotificationAction {
  id: string
  title: string
  icon?: string
}

/**
 * 请求通知权限
 */
export async function requestNotificationPermissions(): Promise<boolean> {
  try {
    if (!isNativePlatform()) {
      // Web端使用浏览器通知
      if ('Notification' in window) {
        const permission = await Notification.requestPermission()
        return permission === 'granted'
      }
      return false
    }

    await loadCapacitor()
    if (!LocalNotifications) {
      return false
    }
    const result = await LocalNotifications.requestPermissions()
    return result.display === 'granted'
  } catch (error) {
    console.error('请求通知权限失败:', error)
    return false
  }
}

/**
 * 检查通知权限
 */
export async function hasNotificationPermission(): Promise<boolean> {
  try {
    await loadCapacitor()
    if (!isNativePlatform() || !LocalNotifications) {
      return 'Notification' in window && Notification.permission === 'granted'
    }

    const result = await LocalNotifications.checkPermissions()
    return result.display === 'granted'
  } catch (error) {
    console.error('检查通知权限失败:', error)
    return false
  }
}

/**
 * 显示富媒体通知
 */
export async function showRichNotification(options: RichNotificationOptions): Promise<number | null> {
  try {
    // 检查权限
    const hasPermission = await hasNotificationPermission()
    if (!hasPermission) {
      const granted = await requestNotificationPermissions()
      if (!granted) {
        console.warn('通知权限未授予')
        return null
      }
    }

    if (!isNativePlatform()) {
      // Web端回退到浏览器通知
      return showWebNotification(options)
    }

    // 原生通知
    const notificationId = options.id || Date.now()
    
    const notification: any = {
      title: options.title,
      body: options.body,
      id: notificationId,
      sound: options.sound || 'default',
      extra: {
        ...options.data,
        group: options.group,
        priority: options.priority || NotificationPriority.DEFAULT,
        image: options.image,
        actions: options.actions
      }
    }

    await loadCapacitor()
    if (!isNativePlatform() || !LocalNotifications) {
      return showWebNotification(options)
    }
    
    const { getPlatform } = await import('./capacitor')
    const platform = getPlatform()
    
    // Android特定选项
    if (platform === 'android') {
      notification.largeIcon = options.largeIcon || options.image
      notification.channelId = options.channelId || 'default'
      notification.ongoing = options.ongoing || false
      notification.autoCancel = options.autoCancel !== false
      notification.priority = options.priority || NotificationPriority.DEFAULT
      
      // 通知操作（Android）
      if (options.actions && options.actions.length > 0) {
        notification.actions = options.actions.map(action => ({
          id: action.id,
          title: action.title,
          icon: action.icon
        }))
      }
    }

    // iOS特定选项
    if (platform === 'ios') {
      notification.attachments = options.image ? [{ id: 'image', url: options.image }] : undefined
    }

    // 调度通知
    if (options.schedule) {
      notification.schedule = { at: options.schedule }
    }

    await LocalNotifications.schedule({
      notifications: [notification]
    })

    // 监听通知操作
    if (options.actions && options.actions.length > 0) {
      await setupNotificationActionHandlers(notificationId, options.actions, options.data)
    }

    return notificationId
  } catch (error) {
    console.error('显示通知失败:', error)
    return null
  }
}

/**
 * Web端通知（回退方案）
 */
function showWebNotification(options: RichNotificationOptions): number | null {
  if (!('Notification' in window) || Notification.permission !== 'granted') {
    return null
  }

  const notificationId = options.id || Date.now()
  
  const notification = new Notification(options.title, {
    body: options.body,
    icon: options.image || options.largeIcon || '/favicon.ico',
    badge: '/favicon.ico',
    tag: options.group || 'default',
    data: options.data,
    requireInteraction: options.priority === NotificationPriority.HIGH || options.priority === NotificationPriority.MAX,
    silent: options.priority === NotificationPriority.MIN || options.priority === NotificationPriority.LOW,
    vibrate: options.vibrate
  })

  // 点击通知
  notification.onclick = () => {
    if (options.data?.url) {
      window.location.href = options.data.url
    }
    notification.close()
  }

  return notificationId
}

/**
 * 显示分组通知
 */
export async function showGroupedNotification(
  groupId: string,
  title: string,
  body: string,
  options: Omit<RichNotificationOptions, 'title' | 'body' | 'group'> = {}
): Promise<number | null> {
  return showRichNotification({
    ...options,
    title,
    body,
    group: groupId
  })
}

/**
 * 显示带操作按钮的通知
 */
export async function showNotificationWithActions(
  title: string,
  body: string,
  actions: NotificationAction[],
  options: Omit<RichNotificationOptions, 'title' | 'body' | 'actions'> = {}
): Promise<number | null> {
  return showRichNotification({
    ...options,
    title,
    body,
    actions
  })
}

/**
 * 设置通知操作处理器
 */
async function setupNotificationActionHandlers(
  notificationId: number,
  actions: NotificationAction[],
  data?: Record<string, any>
) {
  await loadCapacitor()
  if (!LocalNotifications) {
    return
  }
  // 监听通知操作事件
  LocalNotifications.addListener('localNotificationActionPerformed', (result) => {
    if (result.notification.id === notificationId) {
      const actionId = result.actionId
      const action = actions.find(a => a.id === actionId)
      
      if (action) {
        handleNotificationAction(actionId, data)
      }
    }
  })
}

/**
 * 处理通知操作
 */
function handleNotificationAction(actionId: string, data?: Record<string, any>) {
  // 触发自定义事件，让组件处理
  window.dispatchEvent(new CustomEvent('notification-action', {
    detail: { actionId, data }
  }))
}

/**
 * 取消通知
 */
export async function cancelNotification(notificationId: number): Promise<void> {
  try {
    if (isNativePlatform()) {
      await loadCapacitor()
      if (LocalNotifications) {
        await LocalNotifications.cancel({ notifications: [{ id: notificationId }] })
      }
    }
  } catch (error) {
    console.error('取消通知失败:', error)
  }
}

/**
 * 取消所有通知
 */
export async function cancelAllNotifications(): Promise<void> {
  try {
    if (isNativePlatform()) {
      await loadCapacitor()
      if (LocalNotifications) {
        await LocalNotifications.cancel({ notifications: [] })
      }
    }
  } catch (error) {
    console.error('取消所有通知失败:', error)
  }
}

/**
 * 取消分组通知
 */
export async function cancelGroupNotifications(groupId: string): Promise<void> {
  try {
    if (isNativePlatform()) {
      // 获取所有待发送的通知
      await loadCapacitor()
      if (!LocalNotifications) {
        return
      }
      const pending = await LocalNotifications.getPending()
      
      // 过滤出该分组的通知并取消
      const toCancel = pending.notifications
        .filter(n => n.extra?.group === groupId)
        .map(n => ({ id: n.id }))
      
      if (toCancel.length > 0) {
        if (LocalNotifications) {
          await LocalNotifications.cancel({ notifications: toCancel })
        }
      }
    }
  } catch (error) {
    console.error('取消分组通知失败:', error)
  }
}

/**
 * 获取待发送的通知
 */
export async function getPendingNotifications() {
  try {
    if (isNativePlatform()) {
      await loadCapacitor()
      if (LocalNotifications) {
        return await LocalNotifications.getPending()
      }
    }
    return { notifications: [] }
  } catch (error) {
    console.error('获取待发送通知失败:', error)
    return { notifications: [] }
  }
}

/**
 * 创建通知渠道（Android）
 */
export async function createNotificationChannel(
  channelId: string,
  name: string,
  description: string,
  importance: number = NotificationPriority.DEFAULT
): Promise<void> {
  try {
    await loadCapacitor()
    const { getPlatform } = await import('./capacitor')
    if (isNativePlatform() && getPlatform() === 'android') {
      // 注意：LocalNotifications插件可能不支持动态创建渠道
      // 需要在原生代码中配置，这里只是占位
      console.log('创建通知渠道:', { channelId, name, description, importance })
    }
  } catch (error) {
    console.error('创建通知渠道失败:', error)
  }
}

