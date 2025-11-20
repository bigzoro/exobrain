/**
 * 后台任务工具
 * 实现后台位置监控、后台同步、后台提醒检查等功能
 */
// 可选导入 Capacitor（如果未安装则使用降级方案）
let Capacitor: any = null
let App: any = null
let isNativePlatform: () => boolean = () => false

// 动态加载 Capacitor（使用全局变量检查，避免 Vite 构建时解析）
async function loadCapacitor() {
  if (Capacitor) return
  
  // 检查是否在全局作用域中可用
  if (typeof window !== 'undefined' && (window as any).Capacitor) {
    Capacitor = (window as any).Capacitor
    App = (window as any).CapacitorApp
    const capacitor = await import('./capacitor')
    isNativePlatform = capacitor.isNativePlatform
    return
  }
  
  // 尝试动态导入（如果可用）
  try {
    // @ts-ignore - 可选依赖，可能不存在
    const capacitorCore = await import('@capacitor/core')
    // 检查是否是虚拟模块
    if (capacitorCore.__isVirtualModule || capacitorCore.default?.__isVirtualModule) {
      console.warn('Capacitor App 未安装，后台任务功能将不可用')
      return
    }
    Capacitor = capacitorCore.Capacitor || capacitorCore.default?.Capacitor
    // @ts-ignore
    const capacitorApp = await import('@capacitor/app')
    // 检查是否是虚拟模块
    if (capacitorApp.__isVirtualModule || capacitorApp.default?.__isVirtualModule) {
      console.warn('Capacitor App 未安装，后台任务功能将不可用')
      return
    }
    App = capacitorApp.App || capacitorApp.default?.App || capacitorApp.CapacitorApp?.App
    const capacitor = await import('./capacitor')
    isNativePlatform = capacitor.isNativePlatform
  } catch (e) {
    console.warn('Capacitor App 未安装，后台任务功能将不可用')
  }
}

// 延迟加载，避免阻塞
if (typeof window !== 'undefined') {
  loadCapacitor().catch(() => {})
}
import { api } from '../api/api'

// 后台任务类型
export const BackgroundTaskType = {
  LOCATION_MONITOR: 'location_monitor',
  SYNC: 'sync',
  REMINDER_CHECK: 'reminder_check',
  SENSOR_DATA: 'sensor_data'
} as const

// 后台任务状态
export interface BackgroundTaskStatus {
  type: string
  running: boolean
  lastRun?: Date
  nextRun?: Date
  error?: string
}

// 后台任务配置
export interface BackgroundTaskConfig {
  type: string
  interval?: number // 执行间隔（毫秒）
  enabled?: boolean
  onRun?: () => Promise<void>
  onError?: (error: Error) => void
}

class BackgroundTaskManager {
  private tasks: Map<string, BackgroundTaskConfig> = new Map()
  private intervals: Map<string, number> = new Map()
  private statuses: Map<string, BackgroundTaskStatus> = new Map()

  /**
   * 注册后台任务
   */
  registerTask(config: BackgroundTaskConfig): void {
    this.tasks.set(config.type, config)
    this.statuses.set(config.type, {
      type: config.type,
      running: false
    })
  }

  /**
   * 启动后台任务
   */
  async startTask(type: string): Promise<boolean> {
    const task = this.tasks.get(type)
    if (!task || !task.enabled) {
      return false
    }

    // 如果已经在运行，先停止
    if (this.intervals.has(type)) {
      this.stopTask(type)
    }

    const status = this.statuses.get(type)!
    status.running = true
    status.lastRun = new Date()

    // 立即执行一次
    if (task.onRun) {
      try {
        await task.onRun()
      } catch (error) {
        status.error = error instanceof Error ? error.message : String(error)
        if (task.onError) {
          task.onError(error instanceof Error ? error : new Error(String(error)))
        }
      }
    }

    // 如果设置了间隔，启动定时器
    if (task.interval && task.interval > 0) {
      const intervalId = window.setInterval(async () => {
        status.lastRun = new Date()
        if (task.onRun) {
          try {
            await task.onRun()
            status.error = undefined
          } catch (error) {
            status.error = error instanceof Error ? error.message : String(error)
            if (task.onError) {
              task.onError(error instanceof Error ? error : new Error(String(error)))
            }
          }
        }
      }, task.interval)

      this.intervals.set(type, intervalId)
      
      // 计算下次运行时间
      status.nextRun = new Date(Date.now() + task.interval)
    }

    return true
  }

  /**
   * 停止后台任务
   */
  stopTask(type: string): void {
    const intervalId = this.intervals.get(type)
    if (intervalId) {
      clearInterval(intervalId)
      this.intervals.delete(type)
    }

    const status = this.statuses.get(type)
    if (status) {
      status.running = false
      status.nextRun = undefined
    }
  }

  /**
   * 停止所有任务
   */
  stopAllTasks(): void {
    for (const type of this.intervals.keys()) {
      this.stopTask(type)
    }
  }

  /**
   * 获取任务状态
   */
  getTaskStatus(type: string): BackgroundTaskStatus | undefined {
    return this.statuses.get(type)
  }

  /**
   * 获取所有任务状态
   */
  getAllTaskStatuses(): BackgroundTaskStatus[] {
    return Array.from(this.statuses.values())
  }

  /**
   * 启用/禁用任务
   */
  setTaskEnabled(type: string, enabled: boolean): void {
    const task = this.tasks.get(type)
    if (task) {
      task.enabled = enabled
      if (enabled) {
        this.startTask(type)
      } else {
        this.stopTask(type)
      }
    }
  }
}

// 全局后台任务管理器实例
export const backgroundTaskManager = new BackgroundTaskManager()

/**
 * 初始化后台任务
 */
export function initBackgroundTasks(): void {
  // 注册位置监控任务
  backgroundTaskManager.registerTask({
    type: BackgroundTaskType.LOCATION_MONITOR,
    interval: 5 * 60 * 1000, // 5分钟
    enabled: false, // 默认禁用，需要用户授权
    onRun: async () => {
      await checkLocationReminders()
    },
    onError: (error) => {
      console.error('位置监控任务失败:', error)
    }
  })

  // 注册同步任务
  backgroundTaskManager.registerTask({
    type: BackgroundTaskType.SYNC,
    interval: 10 * 60 * 1000, // 10分钟
    enabled: true,
    onRun: async () => {
      await syncOfflineData()
    },
    onError: (error) => {
      console.error('同步任务失败:', error)
    }
  })

  // 注册提醒检查任务
  backgroundTaskManager.registerTask({
    type: BackgroundTaskType.REMINDER_CHECK,
    interval: 30 * 1000, // 30秒
    enabled: true,
    onRun: async () => {
      await checkDueReminders()
    },
    onError: (error) => {
      console.error('提醒检查任务失败:', error)
    }
  })

  // 监听应用状态变化
  loadCapacitor().then(() => {
    if (isNativePlatform() && App) {
      App.addListener('appStateChange', (state) => {
        if (state.isActive) {
          // 应用进入前台，立即执行一次任务
          backgroundTaskManager.startTask(BackgroundTaskType.SYNC)
          backgroundTaskManager.startTask(BackgroundTaskType.REMINDER_CHECK)
        } else {
          // 应用进入后台，可以调整任务间隔或暂停某些任务
          console.log('应用进入后台')
        }
      })
    }
  }).catch(() => {})
}

/**
 * 检查位置提醒
 */
async function checkLocationReminders(): Promise<void> {
  try {
    if (!navigator.geolocation) {
      return
    }

    // 获取当前位置
    const position = await new Promise<GeolocationPosition>((resolve, reject) => {
      navigator.geolocation.getCurrentPosition(resolve, reject, {
        enableHighAccuracy: false,
        timeout: 10000,
        maximumAge: 60000
      })
    })

    // 检查位置提醒
    await api.checkLocation({
      latitude: position.coords.latitude,
      longitude: position.coords.longitude
    })
  } catch (error) {
    console.error('检查位置提醒失败:', error)
  }
}

/**
 * 同步离线数据
 */
async function syncOfflineData(): Promise<void> {
  try {
    // 触发离线同步
    const event = new CustomEvent('background-sync')
    window.dispatchEvent(event)
  } catch (error) {
    console.error('同步离线数据失败:', error)
  }
}

/**
 * 检查到期提醒
 */
async function checkDueReminders(): Promise<void> {
  try {
    const reminders = await api.pullDueReminders({
      limit: 10,
      cooldown: 60,
      claim: true
    })

    if (reminders && reminders.length > 0) {
      // 触发提醒通知事件
      const event = new CustomEvent('due-reminders', {
        detail: { reminders }
      })
      window.dispatchEvent(event)
    }
  } catch (error) {
    console.error('检查到期提醒失败:', error)
  }
}

/**
 * 启动后台位置监控
 */
export async function startLocationMonitoring(interval: number = 5 * 60 * 1000): Promise<boolean> {
  // 检查位置权限
  if (!navigator.geolocation) {
    console.warn('设备不支持地理位置')
    return false
  }

  // 更新任务配置
  const task = backgroundTaskManager['tasks'].get(BackgroundTaskType.LOCATION_MONITOR)
  if (task) {
    task.interval = interval
    task.enabled = true
  }

  return backgroundTaskManager.startTask(BackgroundTaskType.LOCATION_MONITOR)
}

/**
 * 停止后台位置监控
 */
export function stopLocationMonitoring(): void {
  backgroundTaskManager.stopTask(BackgroundTaskType.LOCATION_MONITOR)
}

/**
 * 启动后台同步
 */
export function startBackgroundSync(interval: number = 10 * 60 * 1000): void {
  const task = backgroundTaskManager['tasks'].get(BackgroundTaskType.SYNC)
  if (task) {
    task.interval = interval
    task.enabled = true
  }
  backgroundTaskManager.startTask(BackgroundTaskType.SYNC)
}

/**
 * 停止后台同步
 */
export function stopBackgroundSync(): void {
  backgroundTaskManager.stopTask(BackgroundTaskType.SYNC)
}

