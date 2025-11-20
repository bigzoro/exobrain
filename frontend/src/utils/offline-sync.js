/**
 * 离线数据同步工具
 * 使用 IndexedDB 存储离线数据，后台同步到服务器
 */

const DB_NAME = 'exobrain_offline'
const DB_VERSION = 1

let db = null

/**
 * 初始化 IndexedDB
 */
export async function initOfflineDB() {
  return new Promise((resolve, reject) => {
    const request = indexedDB.open(DB_NAME, DB_VERSION)

    request.onerror = () => {
      console.error('IndexedDB 打开失败:', request.error)
      reject(request.error)
    }

    request.onsuccess = () => {
      db = request.result
      resolve(db)
    }

    request.onupgradeneeded = (event) => {
      const db = event.target.result

      // 笔记存储
      if (!db.objectStoreNames.contains('notes')) {
        const notesStore = db.createObjectStore('notes', { keyPath: 'id', autoIncrement: false })
        notesStore.createIndex('syncStatus', 'syncStatus', { unique: false })
        notesStore.createIndex('createdAt', 'createdAt', { unique: false })
      }

      // 提醒存储
      if (!db.objectStoreNames.contains('reminders')) {
        const remindersStore = db.createObjectStore('reminders', { keyPath: 'id', autoIncrement: false })
        remindersStore.createIndex('syncStatus', 'syncStatus', { unique: false })
        remindersStore.createIndex('createdAt', 'createdAt', { unique: false })
      }

      // 同步队列
      if (!db.objectStoreNames.contains('syncQueue')) {
        const syncStore = db.createObjectStore('syncQueue', { keyPath: 'id', autoIncrement: true })
        syncStore.createIndex('type', 'type', { unique: false })
        syncStore.createIndex('status', 'status', { unique: false })
      }
    }
  })
}

/**
 * 保存笔记到离线存储
 */
export async function saveNoteOffline(note) {
  if (!db) await initOfflineDB()

  return new Promise((resolve, reject) => {
    const transaction = db.transaction(['notes'], 'readwrite')
    const store = transaction.objectStore('notes')

    const noteData = {
      ...note,
      id: note.id || `offline_${Date.now()}`,
      syncStatus: note.id ? 'synced' : 'pending',
      createdAt: note.createdAt || new Date().toISOString(),
      updatedAt: new Date().toISOString()
    }

    const request = store.put(noteData)

    request.onsuccess = () => {
      // 添加到同步队列
      if (noteData.syncStatus === 'pending') {
        addToSyncQueue('note', 'create', noteData)
      }
      resolve(noteData)
    }

    request.onerror = () => {
      reject(request.error)
    }
  })
}

/**
 * 保存提醒到离线存储
 */
export async function saveReminderOffline(reminder) {
  if (!db) await initOfflineDB()

  return new Promise((resolve, reject) => {
    const transaction = db.transaction(['reminders'], 'readwrite')
    const store = transaction.objectStore('reminders')

    const reminderData = {
      ...reminder,
      id: reminder.id || `offline_${Date.now()}`,
      syncStatus: reminder.id ? 'synced' : 'pending',
      createdAt: reminder.createdAt || new Date().toISOString(),
      updatedAt: new Date().toISOString()
    }

    const request = store.put(reminderData)

    request.onsuccess = () => {
      // 添加到同步队列
      if (reminderData.syncStatus === 'pending') {
        addToSyncQueue('reminder', 'create', reminderData)
      }
      resolve(reminderData)
    }

    request.onerror = () => {
      reject(request.error)
    }
  })
}

/**
 * 从离线存储获取笔记
 */
export async function getNotesOffline() {
  if (!db) await initOfflineDB()

  return new Promise((resolve, reject) => {
    const transaction = db.transaction(['notes'], 'readonly')
    const store = transaction.objectStore('notes')
    const request = store.getAll()

    request.onsuccess = () => {
      resolve(request.result)
    }

    request.onerror = () => {
      reject(request.error)
    }
  })
}

/**
 * 从离线存储获取提醒
 */
export async function getRemindersOffline() {
  if (!db) await initOfflineDB()

  return new Promise((resolve, reject) => {
    const transaction = db.transaction(['reminders'], 'readonly')
    const store = transaction.objectStore('reminders')
    const request = store.getAll()

    request.onsuccess = () => {
      resolve(request.result)
    }

    request.onerror = () => {
      reject(request.error)
    }
  })
}

/**
 * 添加到同步队列
 */
async function addToSyncQueue(type, action, data) {
  if (!db) await initOfflineDB()

  return new Promise((resolve, reject) => {
    const transaction = db.transaction(['syncQueue'], 'readwrite')
    const store = transaction.objectStore('syncQueue')

    const queueItem = {
      type,
      action,
      data,
      status: 'pending',
      createdAt: new Date().toISOString(),
      retryCount: 0
    }

    const request = store.add(queueItem)

    request.onsuccess = () => {
      resolve(request.result)
      // 尝试立即同步
      if (navigator.onLine) {
        syncQueue()
      }
    }

    request.onerror = () => {
      reject(request.error)
    }
  })
}

/**
 * 同步队列到服务器
 */
export async function syncQueue() {
  if (!db) await initOfflineDB()
  if (!navigator.onLine) {
    console.log('网络不可用，跳过同步')
    return
  }

  return new Promise((resolve, reject) => {
    const transaction = db.transaction(['syncQueue'], 'readwrite')
    const store = transaction.objectStore('syncQueue')
    const index = store.index('status')
    const request = index.getAll('pending')

    request.onsuccess = async () => {
      const items = request.result
      if (items.length === 0) {
        resolve([])
        return
      }

      const results = []
      for (const item of items) {
        try {
          // 根据类型和操作调用相应的 API
          let result
          if (item.type === 'note') {
            if (item.action === 'create') {
              const { api } = await import('../api/api')
              result = await api.createNote(item.data)
            }
          } else if (item.type === 'reminder') {
            if (item.action === 'create') {
              const { api } = await import('../api/api')
              result = await api.createReminder(item.data)
            }
          }

          // 标记为已同步
          item.status = 'synced'
          item.syncedAt = new Date().toISOString()
          store.put(item)

          results.push({ success: true, item, result })
        } catch (error) {
          console.error('同步失败:', error)
          item.retryCount++
          if (item.retryCount >= 3) {
            item.status = 'failed'
          }
          store.put(item)
          results.push({ success: false, item, error })
        }
      }

      resolve(results)
    }

    request.onerror = () => {
      reject(request.error)
    }
  })
}

/**
 * 获取同步状态
 */
export async function getSyncStatus() {
  if (!db) await initOfflineDB()

  return new Promise((resolve, reject) => {
    const transaction = db.transaction(['syncQueue'], 'readonly')
    const store = transaction.objectStore('syncQueue')
    const index = store.index('status')
    
    const pendingRequest = index.count('pending')
    const syncedRequest = index.count('synced')
    const failedRequest = index.count('failed')

    Promise.all([
      new Promise((res) => {
        pendingRequest.onsuccess = () => res(pendingRequest.result)
        pendingRequest.onerror = () => res(0)
      }),
      new Promise((res) => {
        syncedRequest.onsuccess = () => res(syncedRequest.result)
        syncedRequest.onerror = () => res(0)
      }),
      new Promise((res) => {
        failedRequest.onsuccess = () => res(failedRequest.result)
        failedRequest.onerror = () => res(0)
      })
    ]).then(([pending, synced, failed]) => {
      resolve({ pending, synced, failed, total: pending + synced + failed })
    }).catch(reject)
  })
}

/**
 * 初始化后台同步
 */
export function initBackgroundSync() {
  // 监听网络状态
  window.addEventListener('online', () => {
    console.log('网络已连接，开始同步')
    syncQueue()
  })

  // 使用 Background Sync API（如果支持）
  if ('serviceWorker' in navigator && 'sync' in window.ServiceWorkerRegistration.prototype) {
    navigator.serviceWorker.ready.then(registration => {
      // 注册后台同步
      registration.sync.register('sync-data').catch(err => {
        console.log('后台同步注册失败:', err)
      })
    })
  }

  // 定期同步（每5分钟）
  setInterval(() => {
    if (navigator.onLine) {
      syncQueue()
    }
  }, 5 * 60 * 1000)
}

/**
 * 检查是否离线
 */
export function isOffline() {
  return !navigator.onLine
}

/**
 * 监听网络状态变化
 */
export function onNetworkStatusChange(callback) {
  window.addEventListener('online', () => callback(true))
  window.addEventListener('offline', () => callback(false))
}

