/**
 * 增强的离线功能
 * 包括：离线搜索、离线AI对话、增量同步、冲突解决、数据压缩
 */

import { initOfflineDB, isOffline } from './offline-sync'

const DB_NAME = 'exobrain_offline'
const DB_VERSION = 2 // 升级版本号

let db = null

/**
 * 初始化增强的离线数据库
 */
export async function initOfflineDBEnhanced() {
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
      const oldVersion = event.oldVersion

      // 如果从版本1升级，需要创建新的对象存储
      if (oldVersion < 2) {
        // 聊天消息存储
        if (!db.objectStoreNames.contains('chatMessages')) {
          const chatStore = db.createObjectStore('chatMessages', { keyPath: 'id', autoIncrement: false })
          chatStore.createIndex('threadId', 'threadId', { unique: false })
          chatStore.createIndex('createdAt', 'createdAt', { unique: false })
          chatStore.createIndex('syncStatus', 'syncStatus', { unique: false })
        }

        // 搜索索引存储（用于离线全文搜索）
        if (!db.objectStoreNames.contains('searchIndex')) {
          const searchStore = db.createObjectStore('searchIndex', { keyPath: 'id', autoIncrement: false })
          searchStore.createIndex('type', 'type', { unique: false })
          searchStore.createIndex('content', 'content', { unique: false })
        }

        // 向量数据存储（用于离线向量搜索）
        if (!db.objectStoreNames.contains('vectors')) {
          const vectorStore = db.createObjectStore('vectors', { keyPath: 'id', autoIncrement: false })
          vectorStore.createIndex('type', 'type', { unique: false })
          vectorStore.createIndex('entityId', 'entityId', { unique: false })
        }

        // AI对话缓存（用于离线AI对话）
        if (!db.objectStoreNames.contains('aiCache')) {
          const cacheStore = db.createObjectStore('aiCache', { keyPath: 'key', autoIncrement: false })
          cacheStore.createIndex('createdAt', 'createdAt', { unique: false })
        }

        // 同步元数据（用于增量同步）
        if (!db.objectStoreNames.contains('syncMetadata')) {
          const metaStore = db.createObjectStore('syncMetadata', { keyPath: 'type', autoIncrement: false })
        }

        // 冲突记录（用于冲突解决）
        if (!db.objectStoreNames.contains('conflicts')) {
          const conflictStore = db.createObjectStore('conflicts', { keyPath: 'id', autoIncrement: true })
          conflictStore.createIndex('type', 'type', { unique: false })
          conflictStore.createIndex('status', 'status', { unique: false })
        }
      }
    }
  })
}

/**
 * 离线全文搜索
 */
export async function searchOffline(query, options = {}) {
  if (!db) await initOfflineDBEnhanced()
  if (!query || !query.trim()) return []

  const { type = 'all', limit = 20 } = options
  const queryLower = query.toLowerCase()
  const terms = queryLower.split(/\s+/).filter(t => t.length > 0)

  return new Promise((resolve, reject) => {
    const transaction = db.transaction(['searchIndex', 'notes'], 'readonly')
    const searchStore = transaction.objectStore('searchIndex')
    const notesStore = transaction.objectStore('notes')

    const results = []
    let processed = 0

    // 搜索索引
    const indexRequest = searchStore.getAll()
    indexRequest.onsuccess = () => {
      const items = indexRequest.result
      for (const item of items) {
        if (type !== 'all' && item.type !== type) continue

        const content = (item.content || '').toLowerCase()
        const title = (item.title || '').toLowerCase()
        
        // 计算匹配分数
        let score = 0
        for (const term of terms) {
          if (title.includes(term)) score += 10
          if (content.includes(term)) score += 1
        }

        if (score > 0) {
          results.push({
            ...item,
            score,
            matchType: 'index'
          })
        }
      }

      // 如果索引结果不足，从笔记中搜索
      if (results.length < limit) {
        const notesRequest = notesStore.getAll()
        notesRequest.onsuccess = () => {
          const notes = notesRequest.result
          for (const note of notes) {
            if (type !== 'all' && note.type !== type) continue

            const title = (note.title || '').toLowerCase()
            const raw = (note.raw || '').toLowerCase()
            const clean = (note.clean || '').toLowerCase()

            let score = 0
            for (const term of terms) {
              if (title.includes(term)) score += 10
              if (raw.includes(term)) score += 5
              if (clean.includes(term)) score += 3
            }

            if (score > 0) {
              results.push({
                id: note.id,
                type: 'note',
                title: note.title,
                content: note.raw || note.clean,
                score,
                matchType: 'note',
                createdAt: note.createdAt
              })
            }
          }

          // 按分数排序并限制数量
          results.sort((a, b) => b.score - a.score)
          resolve(results.slice(0, limit))
        }
        notesRequest.onerror = () => reject(notesRequest.error)
      } else {
        results.sort((a, b) => b.score - a.score)
        resolve(results.slice(0, limit))
      }
    }
    indexRequest.onerror = () => reject(indexRequest.error)
  })
}

/**
 * 离线向量搜索（简化版，使用余弦相似度）
 */
export async function searchVectorsOffline(queryVector, options = {}) {
  if (!db) await initOfflineDBEnhanced()
  if (!queryVector || queryVector.length === 0) return []

  const { type = 'all', limit = 20 } = options

  return new Promise((resolve, reject) => {
    const transaction = db.transaction(['vectors'], 'readonly')
    const store = transaction.objectStore('vectors')
    const request = store.getAll()

    request.onsuccess = () => {
      const vectors = request.result
      const results = []

      for (const vec of vectors) {
        if (type !== 'all' && vec.type !== type) continue
        if (!vec.vector || vec.vector.length !== queryVector.length) continue

        // 计算余弦相似度
        const similarity = cosineSimilarity(queryVector, vec.vector)
        if (similarity > 0.5) { // 相似度阈值
          results.push({
            ...vec,
            similarity
          })
        }
      }

      // 按相似度排序
      results.sort((a, b) => b.similarity - a.similarity)
      resolve(results.slice(0, limit))
    }

    request.onerror = () => reject(request.error)
  })
}

/**
 * 计算余弦相似度
 */
function cosineSimilarity(a, b) {
  if (a.length !== b.length) return 0

  let dotProduct = 0
  let normA = 0
  let normB = 0

  for (let i = 0; i < a.length; i++) {
    dotProduct += a[i] * b[i]
    normA += a[i] * a[i]
    normB += b[i] * b[i]
  }

  if (normA === 0 || normB === 0) return 0
  return dotProduct / (Math.sqrt(normA) * Math.sqrt(normB))
}

/**
 * 离线AI对话（使用缓存和规则）
 */
export async function chatOffline(query, options = {}) {
  if (!db) await initOfflineDBEnhanced()

  const { threadId, useCache = true } = options

  // 1. 检查缓存
  if (useCache) {
    const cached = await getAICache(query)
    if (cached) {
      return {
        answer: cached.answer,
        cached: true,
        source: 'cache'
      }
    }
  }

  // 2. 使用规则匹配（离线模式）
  const ruleAnswer = matchOfflineRules(query)
  if (ruleAnswer) {
    // 保存到缓存
    await saveAICache(query, ruleAnswer)
    return {
      answer: ruleAnswer,
      cached: false,
      source: 'rules'
    }
  }

  // 3. 从本地数据中搜索相关答案
  const searchResults = await searchOffline(query, { limit: 5 })
  if (searchResults.length > 0) {
    const answer = generateAnswerFromSearch(query, searchResults)
    await saveAICache(query, answer)
    return {
      answer,
      cached: false,
      source: 'local_search'
    }
  }

  // 4. 默认回复
  return {
    answer: '抱歉，当前处于离线模式，无法访问AI服务。请检查网络连接或稍后再试。',
    cached: false,
    source: 'default'
  }
}

/**
 * 规则匹配（离线AI对话）
 */
function matchOfflineRules(query) {
  const q = query.toLowerCase().trim()

  // 问候语
  if (q.match(/^(你好|hello|hi|早上好|下午好|晚上好)/)) {
    return '你好！我是你的AI助手。当前处于离线模式，我可以帮你搜索本地数据。'
  }

  // 时间查询
  if (q.match(/(现在|当前|今天|明天|昨天).*时间/)) {
    const now = new Date()
    return `当前时间是：${now.toLocaleString('zh-CN')}`
  }

  // 帮助
  if (q.match(/(帮助|help|怎么用|如何使用)/)) {
    return '离线模式下，我可以：\n1. 搜索本地笔记和提醒\n2. 回答常见问题\n3. 查看本地数据\n\n请尝试搜索或询问具体问题。'
  }

  return null
}

/**
 * 从搜索结果生成答案
 */
function generateAnswerFromSearch(query, results) {
  if (results.length === 0) return null

  let answer = '根据本地数据，我找到以下相关内容：\n\n'
  
  for (let i = 0; i < Math.min(3, results.length); i++) {
    const item = results[i]
    answer += `${i + 1}. ${item.title || '未命名'}\n`
    if (item.content) {
      const preview = item.content.substring(0, 100)
      answer += `   ${preview}${item.content.length > 100 ? '...' : ''}\n`
    }
    answer += '\n'
  }

  return answer
}

/**
 * 获取AI缓存
 */
async function getAICache(query) {
  if (!db) await initOfflineDBEnhanced()

  return new Promise((resolve, reject) => {
    const transaction = db.transaction(['aiCache'], 'readonly')
    const store = transaction.objectStore('aiCache')
    const key = hashQuery(query)
    const request = store.get(key)

    request.onsuccess = () => {
      const cached = request.result
      if (cached && Date.now() - new Date(cached.createdAt).getTime() < 24 * 60 * 60 * 1000) {
        resolve(cached)
      } else {
        resolve(null)
      }
    }

    request.onerror = () => reject(request.error)
  })
}

/**
 * 保存AI缓存
 */
async function saveAICache(query, answer) {
  if (!db) await initOfflineDBEnhanced()

  return new Promise((resolve, reject) => {
    const transaction = db.transaction(['aiCache'], 'readwrite')
    const store = transaction.objectStore('aiCache')
    const key = hashQuery(query)

    const cacheItem = {
      key,
      query,
      answer,
      createdAt: new Date().toISOString()
    }

    const request = store.put(cacheItem)
    request.onsuccess = () => resolve()
    request.onerror = () => reject(request.error)
  })
}

/**
 * 简单的查询哈希
 */
function hashQuery(query) {
  let hash = 0
  for (let i = 0; i < query.length; i++) {
    const char = query.charCodeAt(i)
    hash = ((hash << 5) - hash) + char
    hash = hash & hash // 转换为32位整数
  }
  return `q_${Math.abs(hash)}`
}

/**
 * 保存搜索索引
 */
export async function saveSearchIndex(item) {
  if (!db) await initOfflineDBEnhanced()

  return new Promise((resolve, reject) => {
    const transaction = db.transaction(['searchIndex'], 'readwrite')
    const store = transaction.objectStore('searchIndex')

    const indexItem = {
      id: item.id || `idx_${Date.now()}`,
      type: item.type || 'note',
      title: item.title || '',
      content: (item.content || item.raw || item.clean || '').substring(0, 10000), // 限制长度
      entityId: item.entityId,
      createdAt: item.createdAt || new Date().toISOString(),
      updatedAt: new Date().toISOString()
    }

    const request = store.put(indexItem)
    request.onsuccess = () => resolve(indexItem)
    request.onerror = () => reject(request.error)
  })
}

/**
 * 保存向量数据
 */
export async function saveVector(vectorData) {
  if (!db) await initOfflineDBEnhanced()

  return new Promise((resolve, reject) => {
    const transaction = db.transaction(['vectors'], 'readwrite')
    const store = transaction.objectStore('vectors')

    const vectorItem = {
      id: vectorData.id || `vec_${Date.now()}`,
      type: vectorData.type || 'note',
      entityId: vectorData.entityId,
      vector: vectorData.vector,
      metadata: vectorData.metadata || {},
      createdAt: new Date().toISOString()
    }

    const request = store.put(vectorItem)
    request.onsuccess = () => resolve(vectorItem)
    request.onerror = () => reject(request.error)
  })
}

/**
 * 获取同步元数据（用于增量同步）
 */
export async function getSyncMetadata(type) {
  if (!db) await initOfflineDBEnhanced()

  return new Promise((resolve, reject) => {
    const transaction = db.transaction(['syncMetadata'], 'readonly')
    const store = transaction.objectStore('syncMetadata')
    const request = store.get(type)

    request.onsuccess = () => {
      resolve(request.result || { type, lastSyncAt: null, lastSyncId: null })
    }
    request.onerror = () => reject(request.error)
  })
}

/**
 * 更新同步元数据
 */
export async function updateSyncMetadata(type, metadata) {
  if (!db) await initOfflineDBEnhanced()

  return new Promise((resolve, reject) => {
    const transaction = db.transaction(['syncMetadata'], 'readwrite')
    const store = transaction.objectStore('syncMetadata')

    const metaItem = {
      type,
      lastSyncAt: metadata.lastSyncAt || new Date().toISOString(),
      lastSyncId: metadata.lastSyncId || null,
      version: (metadata.version || 0) + 1,
      updatedAt: new Date().toISOString()
    }

    const request = store.put(metaItem)
    request.onsuccess = () => resolve(metaItem)
    request.onerror = () => reject(request.error)
  })
}

/**
 * 记录冲突
 */
export async function recordConflict(conflict) {
  if (!db) await initOfflineDBEnhanced()

  return new Promise((resolve, reject) => {
    const transaction = db.transaction(['conflicts'], 'readwrite')
    const store = transaction.objectStore('conflicts')

    const conflictItem = {
      type: conflict.type,
      entityId: conflict.entityId,
      localData: conflict.localData,
      remoteData: conflict.remoteData,
      status: 'pending', // pending/resolved/ignored
      createdAt: new Date().toISOString(),
      resolvedAt: null
    }

    const request = store.add(conflictItem)
    request.onsuccess = () => resolve(request.result)
    request.onerror = () => reject(request.error)
  })
}

/**
 * 解决冲突（自动策略：保留最新版本）
 */
export async function resolveConflict(conflictId, strategy = 'latest') {
  if (!db) await initOfflineDBEnhanced()

  return new Promise((resolve, reject) => {
    const transaction = db.transaction(['conflicts'], 'readwrite')
    const store = transaction.objectStore('conflicts')
    const request = store.get(conflictId)

    request.onsuccess = () => {
      const conflict = request.result
      if (!conflict) {
        reject(new Error('Conflict not found'))
        return
      }

      let resolvedData = null

      if (strategy === 'latest') {
        // 保留最新版本
        const localTime = new Date(conflict.localData?.updatedAt || 0).getTime()
        const remoteTime = new Date(conflict.remoteData?.updatedAt || 0).getTime()
        resolvedData = localTime > remoteTime ? conflict.localData : conflict.remoteData
      } else if (strategy === 'local') {
        resolvedData = conflict.localData
      } else if (strategy === 'remote') {
        resolvedData = conflict.remoteData
      } else if (strategy === 'merge') {
        // 合并策略（简单合并）
        resolvedData = {
          ...conflict.remoteData,
          ...conflict.localData,
          updatedAt: new Date().toISOString()
        }
      }

      conflict.status = 'resolved'
      conflict.resolvedAt = new Date().toISOString()
      conflict.resolvedData = resolvedData

      const updateRequest = store.put(conflict)
      updateRequest.onsuccess = () => resolve(resolvedData)
      updateRequest.onerror = () => reject(updateRequest.error)
    }

    request.onerror = () => reject(request.error)
  })
}

/**
 * 压缩数据（清理旧缓存和索引）
 */
export async function compressOfflineData(options = {}) {
  if (!db) await initOfflineDBEnhanced()

  const { maxCacheAge = 7 * 24 * 60 * 60 * 1000, maxIndexAge = 30 * 24 * 60 * 60 * 1000 } = options
  const now = Date.now()

  return new Promise((resolve, reject) => {
    const transaction = db.transaction(['aiCache', 'searchIndex', 'conflicts'], 'readwrite')
    
    // 清理旧缓存
    const cacheStore = transaction.objectStore('aiCache')
    const cacheRequest = cacheStore.index('createdAt').openCursor()
    
    let deletedCount = 0

    cacheRequest.onsuccess = (event) => {
      const cursor = event.target.result
      if (cursor) {
        const item = cursor.value
        const age = now - new Date(item.createdAt).getTime()
        if (age > maxCacheAge) {
          cursor.delete()
          deletedCount++
        }
        cursor.continue()
      } else {
        // 清理已解决的冲突（保留30天）
        const conflictStore = transaction.objectStore('conflicts')
        const conflictRequest = conflictStore.index('status').openCursor(IDBKeyRange.only('resolved'))
        
        conflictRequest.onsuccess = (event) => {
          const cursor = event.target.result
          if (cursor) {
            const item = cursor.value
            const age = now - new Date(item.resolvedAt).getTime()
            if (age > 30 * 24 * 60 * 60 * 1000) {
              cursor.delete()
              deletedCount++
            }
            cursor.continue()
          } else {
            resolve({ deletedCount })
          }
        }
        conflictRequest.onerror = () => reject(conflictRequest.error)
      }
    }
    cacheRequest.onerror = () => reject(cacheRequest.error)
  })
}

/**
 * 获取离线数据统计
 */
export async function getOfflineStats() {
  if (!db) await initOfflineDBEnhanced()

  return new Promise((resolve, reject) => {
    const stores = ['notes', 'reminders', 'chatMessages', 'searchIndex', 'vectors', 'aiCache', 'conflicts']
    const stats = {}

    let completed = 0
    const total = stores.length

    stores.forEach(storeName => {
      const transaction = db.transaction([storeName], 'readonly')
      const store = transaction.objectStore(storeName)
      const request = store.count()

      request.onsuccess = () => {
        stats[storeName] = request.result
        completed++
        if (completed === total) {
          resolve(stats)
        }
      }

      request.onerror = () => {
        stats[storeName] = 0
        completed++
        if (completed === total) {
          resolve(stats)
        }
      }
    })
  })
}

