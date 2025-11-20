/**
 * 增强的离线功能组合式函数
 */

import { ref, onMounted } from 'vue'
import {
  initOfflineDBEnhanced,
  searchOffline,
  searchVectorsOffline,
  chatOffline,
  saveSearchIndex,
  saveVector,
  getSyncMetadata,
  updateSyncMetadata,
  recordConflict,
  resolveConflict,
  compressOfflineData,
  getOfflineStats
} from '../utils/offline-enhanced'
import { isOffline } from '../utils/offline-sync'

export function useOfflineEnhanced() {
  const isOnline = ref(navigator.onLine)
  const offlineStats = ref({})
  const isCompressing = ref(false)

  /**
   * 离线搜索（自动选择全文或向量搜索）
   */
  async function search(query, options = {}) {
    if (!isOffline()) {
      // 在线模式：使用API
      try {
        const { api } = await import('../api/api')
        return await api.search(`?q=${encodeURIComponent(query)}`)
      } catch (error) {
        console.warn('在线搜索失败，切换到离线搜索:', error)
      }
    }

    // 离线模式：使用本地搜索
    return await searchOffline(query, options)
  }

  /**
   * 离线AI对话
   */
  async function chat(query, options = {}) {
    if (!isOffline()) {
      // 在线模式：使用API
      try {
        const { api } = await import('../api/api')
        const result = await api.chatAsk({
          query,
          use_llm: options.useLLM !== false,
          provider: options.provider,
          model: options.model,
          thread_id: options.threadId
        })
        return {
          answer: result.answer,
          cached: false,
          source: 'api'
        }
      } catch (error) {
        console.warn('在线AI对话失败，切换到离线模式:', error)
      }
    }

    // 离线模式：使用本地AI
    return await chatOffline(query, options)
  }

  /**
   * 增量同步（只同步变更的数据）
   */
  async function incrementalSync(type = 'all') {
    if (!isOnline.value) {
      console.log('网络不可用，无法同步')
      return { success: false, error: '网络不可用' }
    }

    try {
      const metadata = await getSyncMetadata(type)
      const lastSyncAt = metadata.lastSyncAt

      // 根据类型获取增量数据
      const { api } = await import('../api/api')
      let newData = []

      if (type === 'notes' || type === 'all') {
        const params = lastSyncAt ? `?updated_after=${encodeURIComponent(lastSyncAt)}` : ''
        const notes = await api.listNotes(params)
        newData = newData.concat(notes.map(note => ({ type: 'note', data: note })))
      }

      if (type === 'reminders' || type === 'all') {
        const reminders = await api.listReminders()
        // 过滤出更新的提醒
        const updatedReminders = lastSyncAt
          ? reminders.filter(r => new Date(r.updated_at || r.created_at) > new Date(lastSyncAt))
          : reminders
        newData = newData.concat(updatedReminders.map(r => ({ type: 'reminder', data: r })))
      }

      // 保存增量数据并更新元数据
      const { saveNoteOffline, saveReminderOffline } = await import('../utils/offline-sync')
      
      for (const item of newData) {
        if (item.type === 'note') {
          await saveNoteOffline(item.data)
        } else if (item.type === 'reminder') {
          await saveReminderOffline(item.data)
        }
      }

      // 更新同步元数据
      await updateSyncMetadata(type, {
        lastSyncAt: new Date().toISOString(),
        lastSyncId: newData.length > 0 ? newData[newData.length - 1].data.id : null
      })

      return { success: true, count: newData.length }
    } catch (error) {
      console.error('增量同步失败:', error)
      return { success: false, error: error.message }
    }
  }

  /**
   * 自动压缩离线数据
   */
  async function compress() {
    if (isCompressing.value) return

    isCompressing.value = true
    try {
      const result = await compressOfflineData({
        maxCacheAge: 7 * 24 * 60 * 60 * 1000, // 7天
        maxIndexAge: 30 * 24 * 60 * 60 * 1000 // 30天
      })
      await updateStats()
      return result
    } finally {
      isCompressing.value = false
    }
  }

  /**
   * 更新离线统计
   */
  async function updateStats() {
    try {
      const stats = await getOfflineStats()
      offlineStats.value = stats
    } catch (error) {
      console.error('获取离线统计失败:', error)
    }
  }

  /**
   * 处理冲突（自动解决）
   */
  async function handleConflict(conflictId, strategy = 'latest') {
    try {
      const resolvedData = await resolveConflict(conflictId, strategy)
      return { success: true, data: resolvedData }
    } catch (error) {
      console.error('解决冲突失败:', error)
      return { success: false, error: error.message }
    }
  }

  onMounted(async () => {
    // 初始化增强的离线数据库
    try {
      await initOfflineDBEnhanced()
    } catch (error) {
      console.error('初始化增强离线数据库失败:', error)
    }

    // 监听网络状态
    window.addEventListener('online', () => {
      isOnline.value = true
      // 网络恢复时自动增量同步
      incrementalSync('all')
    })
    window.addEventListener('offline', () => {
      isOnline.value = false
    })

    // 更新统计
    await updateStats()

    // 定期压缩数据（每天一次）
    const compressInterval = setInterval(() => {
      compress()
    }, 24 * 60 * 60 * 1000)

    // 清理函数
    return () => {
      clearInterval(compressInterval)
    }
  })

  return {
    isOnline,
    offlineStats,
    isCompressing,
    search,
    chat,
    incrementalSync,
    compress,
    updateStats,
    handleConflict
  }
}

