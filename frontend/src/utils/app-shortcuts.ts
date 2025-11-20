/**
 * 应用快捷方式工具
 * 支持 iOS Shortcuts 和 Android App Shortcuts
 */
// 可选导入 Capacitor（如果未安装则使用降级方案）
let Capacitor: any = null
let App: any = null
let isNativePlatform: () => boolean = () => false

// 动态加载 Capacitor（使用全局变量检查，避免 Vite 构建时解析）
async function loadCapacitor() {
  if (Capacitor) return
  
  // 检查是否在全局作用域中可用（通过 window 对象）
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
      console.warn('Capacitor App 未安装，应用快捷方式功能将不可用')
      return
    }
    Capacitor = capacitorCore.Capacitor || capacitorCore.default?.Capacitor
    // @ts-ignore
    const capacitorApp = await import('@capacitor/app')
    // 检查是否是虚拟模块
    if (capacitorApp.__isVirtualModule || capacitorApp.default?.__isVirtualModule) {
      console.warn('Capacitor App 未安装，应用快捷方式功能将不可用')
      return
    }
    App = capacitorApp.App || capacitorApp.default?.App || capacitorApp.CapacitorApp?.App
    const capacitor = await import('./capacitor')
    isNativePlatform = capacitor.isNativePlatform
  } catch (e) {
    // Capacitor 未安装，功能将不可用
    console.warn('Capacitor App 未安装，应用快捷方式功能将不可用')
  }
}

// 延迟加载，避免阻塞
if (typeof window !== 'undefined') {
  loadCapacitor().catch(() => {})
}

// 快捷方式类型
export const ShortcutType = {
  CREATE_NOTE: 'create_note',
  CREATE_REMINDER: 'create_reminder',
  SEARCH: 'search',
  VIEW_TODAY: 'view_today',
  QUICK_CHAT: 'quick_chat'
} as const

// 快捷方式接口
export interface AppShortcut {
  id: string
  type: string
  title: string
  subtitle?: string
  icon?: string
  data?: Record<string, any>
}

// 快捷方式处理器
type ShortcutHandler = (data?: Record<string, any>) => void | Promise<void>

class ShortcutManager {
  private handlers: Map<string, ShortcutHandler> = new Map()

  /**
   * 注册快捷方式处理器
   */
  registerHandler(type: string, handler: ShortcutHandler): void {
    this.handlers.set(type, handler)
  }

  /**
   * 处理快捷方式
   */
  async handleShortcut(type: string, data?: Record<string, any>): Promise<void> {
    const handler = this.handlers.get(type)
    if (handler) {
      await handler(data)
    } else {
      console.warn(`未找到快捷方式处理器: ${type}`)
    }
  }

  /**
   * 初始化快捷方式监听
   */
  init(): void {
    if (!isNativePlatform()) {
      return
    }

    // 监听应用启动（可能是通过快捷方式启动）
    if (App) {
      App.addListener('appUrlOpen', (data) => {
        this.handleAppUrl(data.url)
      })
    }

    // 监听应用恢复（可能是通过快捷方式恢复）
    if (App) {
      App.addListener('appStateChange', (state) => {
        if (state.isActive) {
          // 检查是否有待处理的快捷方式
          this.checkPendingShortcut()
        }
      })
    }
  }

  /**
   * 处理应用URL（Deep Link）
   */
  private handleAppUrl(url: string): void {
    try {
      const urlObj = new URL(url)
      const type = urlObj.searchParams.get('type')
      const dataStr = urlObj.searchParams.get('data')

      if (type) {
        const data = dataStr ? JSON.parse(decodeURIComponent(dataStr)) : undefined
        this.handleShortcut(type, data)
      }
    } catch (error) {
      console.error('处理应用URL失败:', error)
    }
  }

  /**
   * 检查待处理的快捷方式
   */
  private checkPendingShortcut(): void {
    // 从localStorage读取待处理的快捷方式
    const pending = localStorage.getItem('pending_shortcut')
    if (pending) {
      try {
        const { type, data } = JSON.parse(pending)
        this.handleShortcut(type, data)
        localStorage.removeItem('pending_shortcut')
      } catch (error) {
        console.error('处理待处理快捷方式失败:', error)
        localStorage.removeItem('pending_shortcut')
      }
    }
  }
}

// 全局快捷方式管理器实例
export const shortcutManager = new ShortcutManager()

/**
 * 初始化快捷方式
 */
export function initAppShortcuts(): void {
  shortcutManager.init()

  // 注册默认快捷方式处理器
  registerDefaultShortcutHandlers()
}

/**
 * 注册默认快捷方式处理器
 */
function registerDefaultShortcutHandlers(): void {
  // 创建笔记
  shortcutManager.registerHandler(ShortcutType.CREATE_NOTE, async (data) => {
    const event = new CustomEvent('shortcut-create-note', { detail: data })
    window.dispatchEvent(event)
    
    // 如果应用已打开，跳转到笔记页面
    if (window.location.pathname !== '/notes') {
      window.location.href = '/notes?action=create'
    }
  })

  // 创建提醒
  shortcutManager.registerHandler(ShortcutType.CREATE_REMINDER, async (data) => {
    const event = new CustomEvent('shortcut-create-reminder', { detail: data })
    window.dispatchEvent(event)
    
    if (window.location.pathname !== '/reminders') {
      window.location.href = '/reminders?action=create'
    }
  })

  // 搜索
  shortcutManager.registerHandler(ShortcutType.SEARCH, async (data) => {
    const query = data?.query || ''
    const event = new CustomEvent('shortcut-search', { detail: { query } })
    window.dispatchEvent(event)
    
    if (window.location.pathname !== '/search') {
      window.location.href = `/search?q=${encodeURIComponent(query)}`
    }
  })

  // 查看今日
  shortcutManager.registerHandler(ShortcutType.VIEW_TODAY, async () => {
    const event = new CustomEvent('shortcut-view-today')
    window.dispatchEvent(event)
    
    if (window.location.pathname !== '/dashboard') {
      window.location.href = '/dashboard?view=today'
    }
  })

  // 快速聊天
  shortcutManager.registerHandler(ShortcutType.QUICK_CHAT, async (data) => {
    const event = new CustomEvent('shortcut-quick-chat', { detail: data })
    window.dispatchEvent(event)
    
    if (window.location.pathname !== '/chat') {
      window.location.href = '/chat'
    }
  })
}

/**
 * 创建快捷方式（需要在原生代码中实现）
 * 这个方法会触发原生代码创建快捷方式
 */
export async function createAppShortcut(shortcut: AppShortcut): Promise<boolean> {
  try {
    if (!isNativePlatform()) {
      console.warn('Web端不支持创建快捷方式')
      return false
    }

    // 这里需要调用原生插件来创建快捷方式
    // 由于Capacitor没有内置的快捷方式插件，需要自定义插件
    // 或者使用第三方插件如 @capacitor-community/app-shortcuts
    
    // 临时方案：将快捷方式信息存储到localStorage，由原生代码读取
    const shortcuts = JSON.parse(localStorage.getItem('app_shortcuts') || '[]')
    shortcuts.push(shortcut)
    localStorage.setItem('app_shortcuts', JSON.stringify(shortcuts))

    // 触发原生事件
    const event = new CustomEvent('create-shortcut', { detail: shortcut })
    window.dispatchEvent(event)

    return true
  } catch (error) {
    console.error('创建快捷方式失败:', error)
    return false
  }
}

/**
 * 获取所有快捷方式
 */
export function getAppShortcuts(): AppShortcut[] {
  try {
    const shortcuts = localStorage.getItem('app_shortcuts')
    return shortcuts ? JSON.parse(shortcuts) : []
  } catch (error) {
    console.error('获取快捷方式失败:', error)
    return []
  }
}

/**
 * 删除快捷方式
 */
export async function deleteAppShortcut(id: string): Promise<boolean> {
  try {
    const shortcuts = getAppShortcuts()
    const filtered = shortcuts.filter(s => s.id !== id)
    localStorage.setItem('app_shortcuts', JSON.stringify(filtered))

    // 触发原生事件
    const event = new CustomEvent('delete-shortcut', { detail: { id } })
    window.dispatchEvent(event)

    return true
  } catch (error) {
    console.error('删除快捷方式失败:', error)
    return false
  }
}

/**
 * 注册自定义快捷方式处理器
 */
export function registerShortcutHandler(type: string, handler: ShortcutHandler): void {
  shortcutManager.registerHandler(type, handler)
}

/**
 * 触发快捷方式（用于测试）
 */
export async function triggerShortcut(type: string, data?: Record<string, any>): Promise<void> {
  await shortcutManager.handleShortcut(type, data)
}

