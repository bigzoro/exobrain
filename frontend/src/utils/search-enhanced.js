/**
 * 增强的搜索功能
 * 支持语音搜索、搜索历史、搜索建议等
 */

import { api } from '../api/api'
import { createEnhancedSpeechRecognition } from './speech-enhanced'

// 搜索历史（存储在 localStorage）
const SEARCH_HISTORY_KEY = 'search_history'
const MAX_HISTORY = 20

/**
 * 保存搜索历史
 */
export function saveSearchHistory(query) {
  if (!query || !query.trim()) return

  const history = getSearchHistory()
  // 移除重复项
  const filtered = history.filter(h => h.query !== query.trim())
  // 添加到开头
  filtered.unshift({
    query: query.trim(),
    timestamp: new Date().toISOString()
  })
  // 限制数量
  const limited = filtered.slice(0, MAX_HISTORY)
  localStorage.setItem(SEARCH_HISTORY_KEY, JSON.stringify(limited))
}

/**
 * 获取搜索历史
 */
export function getSearchHistory() {
  try {
    const history = localStorage.getItem(SEARCH_HISTORY_KEY)
    return history ? JSON.parse(history) : []
  } catch (e) {
    return []
  }
}

/**
 * 清除搜索历史
 */
export function clearSearchHistory() {
  localStorage.removeItem(SEARCH_HISTORY_KEY)
}

/**
 * 搜索建议（基于历史记录）
 */
export function getSearchSuggestions(query, limit = 5) {
  if (!query || !query.trim()) {
    // 返回最近搜索
    return getSearchHistory().slice(0, limit).map(h => h.query)
  }

  const history = getSearchHistory()
  const lowerQuery = query.toLowerCase()

  // 匹配历史记录
  const matches = history
    .filter(h => h.query.toLowerCase().includes(lowerQuery))
    .slice(0, limit)
    .map(h => h.query)

  return matches
}

/**
 * 语音搜索（增强版）
 */
export async function startVoiceSearchEnhanced(onResult, onError, options = {}) {
  const {
    continuous = false,
    showInterim = true,
    autoSearch = true
  } = options

  try {
    const recognition = createEnhancedSpeechRecognition({
      onResult: (text) => {
        if (autoSearch) {
          // 自动触发搜索
          globalSearch(text)
        }
        if (onResult) {
          onResult(text)
        }
      },
      onInterimResult: showInterim ? (text) => {
        // 显示实时转写
        window.dispatchEvent(new CustomEvent('voice-search-interim', {
          detail: { text }
        }))
      } : undefined,
      onError: (error) => {
        if (onError) {
          onError(error)
        }
      },
      continuous: continuous
    })

    recognition.start()
    return recognition
  } catch (error) {
    if (onError) {
      onError(error)
    }
    throw error
  }
}

/**
 * 语音搜索（原版，保持兼容）
 */
export async function startVoiceSearch(onResult, onError) {
  return startVoiceSearchEnhanced(
    (text) => {
      saveSearchHistory(text)
      if (onResult) {
        onResult(text)
      }
    },
    onError,
    {
      continuous: false,
      showInterim: true,
      autoSearch: true
    }
  )
}

/**
 * 全局搜索（搜索所有类型）
 */
export async function globalSearch(query) {
  if (!query || !query.trim()) {
    return { notes: [], reminders: [], people: [], promises: [] }
  }

  try {
    // 保存搜索历史
    saveSearchHistory(query)

    // 并行搜索
    const [notes, reminders, people, promises] = await Promise.all([
      api.listNotes(query).catch(() => []),
      api.listReminders().then(rs => 
        rs.filter(r => r.text && r.text.includes(query))
      ).catch(() => []),
      api.peopleSearch(`?q=${encodeURIComponent(query)}`).catch(() => []),
      api.listPromises(`?q=${encodeURIComponent(query)}`).catch(() => [])
    ])

    return {
      notes: notes || [],
      reminders: reminders || [],
      people: people || [],
      promises: promises || [],
      query
    }
  } catch (error) {
    console.error('全局搜索失败:', error)
    throw error
  }
}

/**
 * 高亮搜索关键词
 */
export function highlightSearchText(text, query) {
  if (!query || !text) return text

  const regex = new RegExp(`(${query})`, 'gi')
  return text.replace(regex, '<mark>$1</mark>')
}

/**
 * 搜索输入建议组件
 */
export function createSearchInputWithSuggestions(inputElement, onSearch) {
  const suggestionsContainer = document.createElement('div')
  suggestionsContainer.className = 'search-suggestions-container'
  suggestionsContainer.style.cssText = `
    position: absolute;
    top: 100%;
    left: 0;
    right: 0;
    background: var(--card, #121724);
    border: 1px solid var(--border, #1a2130);
    border-radius: 8px;
    margin-top: 4px;
    max-height: 300px;
    overflow-y: auto;
    z-index: 1000;
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.2);
  `

  let currentSuggestions = []

  function updateSuggestions(query) {
    // 清空
    suggestionsContainer.innerHTML = ''

    if (!query || !query.trim()) {
      // 显示搜索历史
      const history = getSearchHistory().slice(0, 5)
      history.forEach(item => {
        const itemEl = document.createElement('div')
        itemEl.className = 'search-suggestion-item'
        itemEl.innerHTML = `
          <span class="search-icon">🕐</span>
          <span class="search-text">${item.query}</span>
        `
        itemEl.style.cssText = `
          padding: 12px 16px;
          cursor: pointer;
          display: flex;
          align-items: center;
          gap: 12px;
          transition: background 0.2s;
        `
        itemEl.onmouseenter = () => {
          itemEl.style.background = 'var(--card-2, #0f1420)'
        }
        itemEl.onmouseleave = () => {
          itemEl.style.background = 'transparent'
        }
        itemEl.onclick = () => {
          inputElement.value = item.query
          if (onSearch) onSearch(item.query)
          suggestionsContainer.style.display = 'none'
        }
        suggestionsContainer.appendChild(itemEl)
      })
    } else {
      // 显示搜索建议
      const suggestions = getSearchSuggestions(query, 5)
      suggestions.forEach(suggestion => {
        const itemEl = document.createElement('div')
        itemEl.className = 'search-suggestion-item'
        itemEl.innerHTML = `
          <span class="search-icon">🔍</span>
          <span class="search-text">${highlightSearchText(suggestion, query)}</span>
        `
        itemEl.style.cssText = `
          padding: 12px 16px;
          cursor: pointer;
          display: flex;
          align-items: center;
          gap: 12px;
          transition: background 0.2s;
        `
        itemEl.onmouseenter = () => {
          itemEl.style.background = 'var(--card-2, #0f1420)'
        }
        itemEl.onmouseleave = () => {
          itemEl.style.background = 'transparent'
        }
        itemEl.onclick = () => {
          inputElement.value = suggestion
          if (onSearch) onSearch(suggestion)
          suggestionsContainer.style.display = 'none'
        }
        suggestionsContainer.appendChild(itemEl)
      })
    }

    if (suggestionsContainer.children.length > 0) {
      suggestionsContainer.style.display = 'block'
    } else {
      suggestionsContainer.style.display = 'none'
    }
  }

  // 监听输入
  inputElement.addEventListener('input', (e) => {
    updateSuggestions(e.target.value)
  })

  // 监听焦点
  inputElement.addEventListener('focus', () => {
    updateSuggestions(inputElement.value)
    if (suggestionsContainer.parentElement !== inputElement.parentElement) {
      inputElement.parentElement.style.position = 'relative'
      inputElement.parentElement.appendChild(suggestionsContainer)
    }
  })

  inputElement.addEventListener('blur', () => {
    // 延迟隐藏，允许点击建议项
    setTimeout(() => {
      suggestionsContainer.style.display = 'none'
    }, 200)
  })

  return {
    container: suggestionsContainer,
    update: updateSuggestions,
    destroy: () => {
      suggestionsContainer.remove()
    }
  }
}

