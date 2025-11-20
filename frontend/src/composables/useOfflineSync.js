/**
 * 离线同步组合式函数
 */
import { ref, onMounted } from 'vue'
import { 
  initOfflineDB, 
  saveNoteOffline, 
  saveReminderOffline,
  getNotesOffline,
  getRemindersOffline,
  syncQueue,
  getSyncStatus,
  initBackgroundSync,
  isOffline,
  onNetworkStatusChange
} from '../utils/offline-sync'

export function useOfflineSync() {
  const syncStatus = ref({
    pending: 0,
    synced: 0,
    failed: 0,
    total: 0
  })
  const isOnline = ref(navigator.onLine)
  const isSyncing = ref(false)

  // 保存笔记（离线优先）
  async function saveNote(note) {
    if (isOffline()) {
      // 离线：保存到本地
      await saveNoteOffline(note)
      await updateSyncStatus()
      return { success: true, offline: true }
    } else {
      // 在线：直接保存到服务器
      try {
        const { api } = await import('../api/api')
        const result = await api.createNote(note)
        return { success: true, offline: false, data: result }
      } catch (error) {
        // 失败：保存到离线
        await saveNoteOffline(note)
        await updateSyncStatus()
        return { success: true, offline: true, error: error.message }
      }
    }
  }

  // 保存提醒（离线优先）
  async function saveReminder(reminder) {
    if (isOffline()) {
      await saveReminderOffline(reminder)
      await updateSyncStatus()
      return { success: true, offline: true }
    } else {
      try {
        const { api } = await import('../api/api')
        const result = await api.createReminder(reminder)
        return { success: true, offline: false, data: result }
      } catch (error) {
        await saveReminderOffline(reminder)
        await updateSyncStatus()
        return { success: true, offline: true, error: error.message }
      }
    }
  }

  // 获取数据（离线优先）
  async function getData(type) {
    if (isOffline()) {
      // 离线：从本地获取
      if (type === 'notes') {
        return await getNotesOffline()
      } else if (type === 'reminders') {
        return await getRemindersOffline()
      }
    } else {
      // 在线：从服务器获取
      try {
        const { api } = await import('../api/api')
        if (type === 'notes') {
          return await api.listNotes()
        } else if (type === 'reminders') {
          return await api.listReminders()
        }
      } catch (error) {
        // 失败：从本地获取
        if (type === 'notes') {
          return await getNotesOffline()
        } else if (type === 'reminders') {
          return await getRemindersOffline()
        }
      }
    }
    return []
  }

  // 手动同步
  async function manualSync() {
    if (isSyncing.value) return
    if (!isOnline.value) {
      console.log('网络不可用，无法同步')
      return
    }

    isSyncing.value = true
    try {
      await syncQueue()
      await updateSyncStatus()
    } catch (error) {
      console.error('同步失败:', error)
    } finally {
      isSyncing.value = false
    }
  }

  // 更新同步状态
  async function updateSyncStatus() {
    try {
      const status = await getSyncStatus()
      syncStatus.value = status
    } catch (error) {
      console.error('获取同步状态失败:', error)
    }
  }

  onMounted(async () => {
    // 初始化离线数据库
    try {
      await initOfflineDB()
    } catch (error) {
      console.error('初始化离线数据库失败:', error)
    }

    // 初始化后台同步
    initBackgroundSync()

    // 监听网络状态
    onNetworkStatusChange((online) => {
      isOnline.value = online
      if (online) {
        // 网络恢复，自动同步
        manualSync()
      }
    })

    // 更新同步状态
    await updateSyncStatus()

    // 定期更新同步状态
    setInterval(updateSyncStatus, 60000) // 每分钟
  })

  return {
    syncStatus,
    isOnline,
    isSyncing,
    saveNote,
    saveReminder,
    getData,
    manualSync,
    updateSyncStatus
  }
}

