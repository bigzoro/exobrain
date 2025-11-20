/**
 * 可选依赖的虚拟模块
 * 当可选依赖未安装时，提供空实现以避免构建错误
 */

// Firebase 虚拟模块
const firebaseApp = {
  initializeApp: () => ({ name: 'default' }),
  getApps: () => [],
  // 添加标记以便检测虚拟模块
  __isVirtualModule: true
}

const firebaseMessaging = {
  getMessaging: () => null,
  getToken: () => Promise.resolve(null),
  onMessage: () => {}
}

// Capacitor 虚拟模块
const Capacitor = {
  isNativePlatform: () => false,
  getPlatform: () => 'web',
  // 添加标记以便检测虚拟模块
  __isVirtualModule: true
}

const CapacitorApp = {
  App: {
    addListener: () => ({ remove: () => {} })
  }
}

const CapacitorCamera = {
  Camera: {
    getPhoto: () => Promise.reject(new Error('Camera not available'))
  }
}

const CapacitorFilesystem = {
  Filesystem: {
    writeFile: () => Promise.reject(new Error('Filesystem not available')),
    readFile: () => Promise.reject(new Error('Filesystem not available'))
  },
  Directory: {},
  Encoding: {}
}

const CapacitorLocalNotifications = {
  LocalNotifications: {
    requestPermissions: () => Promise.resolve({ display: 'denied' }),
    checkPermissions: () => Promise.resolve({ display: 'denied' }),
    schedule: () => Promise.resolve(),
    cancel: () => Promise.resolve(),
    getPending: () => Promise.resolve({ notifications: [] }),
    addListener: () => ({ remove: () => {} })
  }
}

const CapacitorShare = {
  Share: {
    share: () => Promise.reject(new Error('Share not available'))
  }
}

const CapacitorClipboard = {
  Clipboard: {
    write: () => Promise.reject(new Error('Clipboard not available')),
    read: () => Promise.reject(new Error('Clipboard not available'))
  }
}

// 导出为默认导出和命名导出，以兼容不同的导入方式
export default {
  firebaseApp,
  firebaseMessaging,
  Capacitor,
  CapacitorApp,
  CapacitorCamera,
  CapacitorFilesystem,
  CapacitorLocalNotifications,
  CapacitorShare,
  CapacitorClipboard,
  __isVirtualModule: true
}

// 命名导出（用于 firebase/app, firebase/messaging）
export { firebaseApp, firebaseMessaging }

// 命名导出（用于 @capacitor/*）
export { 
  Capacitor,
  CapacitorApp,
  CapacitorCamera,
  CapacitorFilesystem,
  CapacitorLocalNotifications,
  CapacitorShare,
  CapacitorClipboard
}
