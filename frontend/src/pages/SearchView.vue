<template>
  <div class="page-search">
    <div class="card">
      <h3>搜索
        <span v-if="!isOnline" class="offline-badge" title="离线模式">离线</span>
      </h3>
      <div class="search-box">
        <div class="search-input-wrapper" ref="searchInputWrapper">
          <input
            ref="searchInput"
            v-model="query"
            class="input"
            placeholder="输入关键词搜索... (或点击🎤语音搜索)"
            @keyup.enter="doSearch"
            @input="onQueryInput"
            @focus="showSuggestions = true"
          />
          <button
            v-if="speechSupported"
            class="btn-icon voice-search-btn"
            @click="startVoiceSearch"
            :title="isVoiceSearching ? '正在语音搜索...' : '语音搜索'"
          >
            {{ isVoiceSearching ? '🎤' : '🎙️' }}
          </button>
        </div>
        <button class="btn" @click="doSearch" :disabled="loading">
          {{ loading ? '搜索中...' : '搜索' }}
        </button>
        <button class="btn btn-secondary" @click="showAdvanced = !showAdvanced">
          {{ showAdvanced ? '收起' : '高级' }}
        </button>
      </div>

      <!-- 搜索建议 -->
      <div v-if="showSuggestions && (searchHistory.length > 0 || querySuggestions.length > 0)" class="search-suggestions">
        <div v-if="searchHistory.length > 0" class="suggestions-section">
          <div class="suggestions-header">
            <span>搜索历史</span>
            <button class="btn-link" @click="clearHistory">清除</button>
          </div>
          <div class="suggestions-list">
            <div
              v-for="(item, index) in searchHistory.slice(0, 5)"
              :key="index"
              class="suggestion-item"
              @click="selectHistory(item)"
            >
              <span class="suggestion-icon">🕐</span>
              <span>{{ item }}</span>
            </div>
          </div>
        </div>
        <div v-if="querySuggestions.length > 0" class="suggestions-section">
          <div class="suggestions-header">
            <span>搜索建议</span>
          </div>
          <div class="suggestions-list">
            <div
              v-for="(item, index) in querySuggestions"
              :key="index"
              class="suggestion-item"
              @click="selectSuggestion(item)"
            >
              <span class="suggestion-icon">💡</span>
              <span>{{ item }}</span>
            </div>
          </div>
        </div>
      </div>

      <!-- 高级搜索 -->
      <div v-if="showAdvanced" class="advanced-search">
        <div class="advanced-row">
          <label>类型筛选：</label>
          <div class="filter-tags">
            <label class="filter-tag">
              <input type="checkbox" v-model="filters.types" value="note" />
              <span>笔记</span>
            </label>
            <label class="filter-tag">
              <input type="checkbox" v-model="filters.types" value="reminder" />
              <span>提醒</span>
            </label>
            <label class="filter-tag">
              <input type="checkbox" v-model="filters.types" value="promise" />
              <span>承诺</span>
            </label>
            <label class="filter-tag">
              <input type="checkbox" v-model="filters.types" value="people" />
              <span>联系人</span>
            </label>
          </div>
        </div>
        <div class="advanced-row">
          <label>日期范围：</label>
          <input type="date" v-model="filters.fromDate" class="date-input" />
          <span>至</span>
          <input type="date" v-model="filters.toDate" class="date-input" />
        </div>
        <div class="advanced-row">
          <label>排序方式：</label>
          <select v-model="filters.sortBy" class="select-input">
            <option value="relevance">相关性</option>
            <option value="time">时间</option>
            <option value="type">类型</option>
          </select>
        </div>
      </div>
    </div>

    <div v-if="results.length > 0" class="card mt-3">
      <div class="results-header">
        <h4>搜索结果 ({{ results.length }})</h4>
      </div>
      <div class="results-list">
        <div
          v-for="item in results"
          :key="`${item.kind}-${item.id}`"
          class="result-item"
          @click="handleItemClick(item)"
        >
          <div class="result-header">
            <span class="result-kind" :class="`kind-${item.kind}`">
              {{ getKindLabel(item.kind) }}
            </span>
            <span class="result-score" v-if="item.score">
              相关性: {{ item.score.toFixed(2) }}
            </span>
          </div>
          <div class="result-title" v-html="renderHighlighted(item.highlighted_title || item.title, query)"></div>
          <div class="result-snippet" v-html="renderHighlighted(item.highlighted_snippet || item.snippet, query)"></div>
          <div class="result-meta">
            <span class="result-time">{{ formatTime(item.created_at) }}</span>
            <span v-if="item.source" class="result-source">{{ item.source }}</span>
            <span v-if="item.matched_terms && item.matched_terms.length > 0" class="result-terms">
              匹配: {{ item.matched_terms.join(', ') }}
            </span>
          </div>
        </div>
      </div>
    </div>

    <div v-else-if="searched && !loading" class="card mt-3">
      <div class="empty-state">暂无搜索结果</div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import api from '../api/api'
import { createSearchInputWithSuggestions, startVoiceSearch as startVoiceSearchUtil, globalSearch } from '../utils/search-enhanced'
import { useOfflineEnhanced } from '../composables/useOfflineEnhanced'

const router = useRouter()
const query = ref('')
const results = ref([])
const loading = ref(false)
const searched = ref(false)
const searchInput = ref(null)
const searchInputWrapper = ref(null)
const speechSupported = ref(false)
const isVoiceSearching = ref(false)
const showSuggestions = ref(false)
const showAdvanced = ref(false)
const querySuggestions = ref([])
const searchHistory = ref([])
const filters = ref({
  types: [],
  fromDate: '',
  toDate: '',
  sortBy: 'relevance'
})
let searchSuggestions = null
let voiceRecognition = null

// 使用增强的离线功能
const { search: searchOffline, isOnline } = useOfflineEnhanced()

// 加载搜索历史
function loadSearchHistory() {
  try {
    const history = localStorage.getItem('search_history')
    if (history) {
      searchHistory.value = JSON.parse(history)
    }
  } catch (err) {
    console.error('加载搜索历史失败:', err)
  }
}

// 保存搜索历史
function saveSearchHistory(query) {
  if (!query || !query.trim()) return
  
  const trimmed = query.trim()
  // 移除重复项
  searchHistory.value = searchHistory.value.filter(item => item !== trimmed)
  // 添加到开头
  searchHistory.value.unshift(trimmed)
  // 限制数量
  if (searchHistory.value.length > 20) {
    searchHistory.value = searchHistory.value.slice(0, 20)
  }
  // 保存到localStorage
  try {
    localStorage.setItem('search_history', JSON.stringify(searchHistory.value))
  } catch (err) {
    console.error('保存搜索历史失败:', err)
  }
}

// 清除搜索历史
function clearHistory() {
  if (confirm('确定要清除所有搜索历史吗？')) {
    searchHistory.value = []
    localStorage.removeItem('search_history')
  }
}

// 选择历史记录
function selectHistory(item) {
  query.value = item
  showSuggestions.value = false
  doSearch(item)
}

// 选择建议
function selectSuggestion(item) {
  query.value = item
  showSuggestions.value = false
  doSearch(item)
}

// 查询输入时显示建议
function onQueryInput() {
  if (!query.value || query.value.trim().length < 2) {
    querySuggestions.value = []
    return
  }
  
  // 从历史记录中匹配
  const matched = searchHistory.value
    .filter(item => item.toLowerCase().includes(query.value.toLowerCase()))
    .slice(0, 5)
  querySuggestions.value = matched
}

// 渲染高亮文本（将后端返回的标记转换为HTML）
function renderHighlighted(text, query) {
  if (!text) return ''
  if (!query) return escapeHtml(text)
  
  // 如果后端已经返回了高亮标记，直接转换
  if (text.includes('{{HIGHLIGHT_START}}')) {
    return text
      .replace(/\{\{HIGHLIGHT_START\}\}/g, '<mark>')
      .replace(/\{\{HIGHLIGHT_END\}\}/g, '</mark>')
  }
  
  // 否则前端自己高亮
  const escaped = escapeHtml(text)
  const terms = query.trim().split(/\s+/).filter(t => t)
  if (terms.length === 0) return escaped
  
  let highlighted = escaped
  terms.forEach(term => {
    const regex = new RegExp(`(${escapeRegex(term)})`, 'gi')
    highlighted = highlighted.replace(regex, '<mark>$1</mark>')
  })
  
  return highlighted
}

function escapeHtml(text) {
  const div = document.createElement('div')
  div.textContent = text
  return div.innerHTML
}

function escapeRegex(str) {
  return str.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
}

function getKindLabel(kind) {
  const labels = {
    note: '笔记',
    reminder: '提醒',
    promise: '承诺'
  }
  return labels[kind] || kind
}

function formatTime(timeStr) {
  if (!timeStr) return ''
  try {
    const date = new Date(timeStr)
    return date.toLocaleString('zh-CN')
  } catch {
    return timeStr
  }
}

function handleItemClick(item) {
  if (item.kind === 'note') {
    router.push(`/notes/${item.id}`)
  } else if (item.kind === 'reminder') {
    router.push(`/reminders`)
  } else if (item.kind === 'promise') {
    router.push(`/promises`)
  }
}

async function doSearch(searchQuery = null) {
  const q = searchQuery || query.value.trim()
  if (!q) {
    results.value = []
    searched.value = false
    return
  }
  
  query.value = q
  loading.value = true
  searched.value = true
  showSuggestions.value = false
  
  // 保存搜索历史
  saveSearchHistory(q)
  
  try {
    // 构建搜索参数
    const searchOptions = { limit: 50 }
    
    // 应用筛选
    if (filters.value.types.length > 0) {
      searchOptions.type = filters.value.types[0] // 简化：只支持单个类型
    }
    
    // 优先使用增强的离线搜索（自动处理在线/离线）
    let searchResult = await searchOffline(q, searchOptions)
    
    // 转换结果格式
    let allResults = []
    if (Array.isArray(searchResult)) {
      allResults = searchResult.map(item => ({
        ...item,
        kind: item.type || 'note',
        title: item.title || '',
        snippet: item.content ? item.content.substring(0, 200) : '',
        created_at: item.createdAt
      }))
    } else {
      // 兼容旧格式
      allResults = [
        ...(searchResult.notes || []).map(n => ({ ...n, kind: 'note' })),
        ...(searchResult.reminders || []).map(r => ({ ...r, kind: 'reminder' })),
        ...(searchResult.people || []).map(p => ({ ...p, kind: 'people' })),
        ...(searchResult.promises || []).map(pr => ({ ...pr, kind: 'promise' }))
      ]
    }
    
    // 应用类型筛选
    if (filters.value.types.length > 0) {
      allResults = allResults.filter(item => filters.value.types.includes(item.kind))
    }
    
    // 应用日期筛选
    if (filters.value.fromDate) {
      const fromDate = new Date(filters.value.fromDate)
      allResults = allResults.filter(item => {
        if (!item.created_at) return false
        return new Date(item.created_at) >= fromDate
      })
    }
    if (filters.value.toDate) {
      const toDate = new Date(filters.value.toDate)
      toDate.setHours(23, 59, 59, 999)
      allResults = allResults.filter(item => {
        if (!item.created_at) return false
        return new Date(item.created_at) <= toDate
      })
    }
    
    // 应用排序
    if (filters.value.sortBy === 'time') {
      allResults.sort((a, b) => {
        const timeA = new Date(a.created_at || 0).getTime()
        const timeB = new Date(b.created_at || 0).getTime()
        return timeB - timeA
      })
    } else if (filters.value.sortBy === 'type') {
      allResults.sort((a, b) => {
        if (a.kind !== b.kind) {
          return a.kind.localeCompare(b.kind)
        }
        return (b.score || 0) - (a.score || 0)
      })
    } else {
      // 相关性排序（默认）
      allResults.sort((a, b) => (b.score || 0) - (a.score || 0))
    }
    
    results.value = allResults
  } catch (e) {
    console.error('搜索失败:', e)
    // 回退到原API或全局搜索
    try {
      const searchResult = await globalSearch(q)
      results.value = [
        ...(searchResult.notes || []).map(n => ({ ...n, kind: 'note' })),
        ...(searchResult.reminders || []).map(r => ({ ...r, kind: 'reminder' })),
        ...(searchResult.people || []).map(p => ({ ...p, kind: 'people' })),
        ...(searchResult.promises || []).map(pr => ({ ...pr, kind: 'promise' }))
      ]
    } catch (e2) {
      try {
        const res = await api.search(`?q=${encodeURIComponent(q)}&limit=50`)
        results.value = res.items || res || []
      } catch (e3) {
        alert('搜索失败: ' + (e3.message || e3))
        results.value = []
      }
    }
  } finally {
    loading.value = false
  }
}

// 语音搜索
async function startVoiceSearch() {
  if (isVoiceSearching.value) {
    if (voiceRecognition) {
      voiceRecognition.stop()
    }
    return
  }

  try {
    isVoiceSearching.value = true
    voiceRecognition = await startVoiceSearchUtil(
      (text) => {
        query.value = text
        doSearch(text)
        isVoiceSearching.value = false
      },
      (error) => {
        console.error('语音搜索失败:', error)
        alert('语音搜索失败: ' + error)
        isVoiceSearching.value = false
      }
    )
  } catch (error) {
    console.error('启动语音搜索失败:', error)
    alert('启动语音搜索失败: ' + error.message)
    isVoiceSearching.value = false
  }
}

// 检查语音支持
function checkSpeechSupport() {
  speechSupported.value = 'webkitSpeechRecognition' in window || 'SpeechRecognition' in window
}

onMounted(() => {
  checkSpeechSupport()
  loadSearchHistory()
  
  // 初始化搜索建议
  if (searchInput.value && searchInputWrapper.value) {
    searchSuggestions = createSearchInputWithSuggestions(searchInput.value, (q) => {
      doSearch(q)
    })
  }

  // 监听语音搜索事件
  window.addEventListener('voice-search', (e) => {
    if (e.detail && e.detail.query) {
      doSearch(e.detail.query)
    }
  })
  
  // 点击外部关闭建议
  document.addEventListener('click', (e) => {
    if (!searchInputWrapper.value?.contains(e.target)) {
      showSuggestions.value = false
    }
  })
})

onUnmounted(() => {
  if (searchSuggestions) {
    searchSuggestions.destroy()
  }
  if (voiceRecognition) {
    voiceRecognition.stop()
  }
})
</script>

<style scoped>
.page-search {
  padding: 16px;
}

.search-box {
  display: flex;
  gap: 8px;
  margin-top: 12px;
}

.search-box {
  display: flex;
  gap: 8px;
  margin-top: 12px;
}

.search-input-wrapper {
  position: relative;
  flex: 1;
  display: flex;
  align-items: center;
}

.search-box .input {
  flex: 1;
  padding: 8px 12px;
  border: 1px solid var(--border, #ddd);
  border-radius: 8px;
  font-size: 14px;
}

.voice-search-btn {
  position: absolute;
  right: 8px;
  background: transparent;
  border: none;
  cursor: pointer;
  font-size: 18px;
  padding: 4px;
}

.results-header {
  margin-bottom: 16px;
}

.results-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.result-item {
  padding: 12px;
  border: 1px solid var(--border, #eee);
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.2s;
}

.result-item:hover {
  background: var(--hover-bg, #f5f5f5);
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.result-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}

.result-kind {
  display: inline-block;
  padding: 2px 8px;
  border-radius: 4px;
  font-size: 12px;
  font-weight: 500;
}

.kind-note {
  background: #47d18c;
  color: #0b0d12;
}

.kind-reminder {
  background: #ffc857;
  color: #0b0d12;
}

.kind-promise {
  background: #6aa1ff;
  color: #fff;
}

.result-score {
  font-size: 12px;
  color: var(--muted, #888);
}

.result-title {
  font-size: 16px;
  font-weight: 600;
  margin-bottom: 6px;
  line-height: 1.4;
}

.result-title :deep(mark) {
  background: #ffeb3b;
  color: #000;
  padding: 2px 4px;
  border-radius: 3px;
}

.result-snippet {
  font-size: 14px;
  color: var(--muted, #666);
  line-height: 1.5;
  margin-bottom: 8px;
}

.result-snippet :deep(mark) {
  background: #ffeb3b;
  color: #000;
  padding: 2px 4px;
  border-radius: 3px;
  font-weight: 500;
}

.result-meta {
  display: flex;
  gap: 12px;
  font-size: 12px;
  color: var(--muted, #888);
}

.result-time,
.result-source,
.result-terms {
  display: inline-block;
}

.empty-state {
  text-align: center;
  padding: 40px;
  color: var(--muted, #888);
}

.offline-badge {
  display: inline-block;
  margin-left: 8px;
  padding: 2px 8px;
  background: #ff9800;
  color: #fff;
  border-radius: 4px;
  font-size: 12px;
  font-weight: normal;
}

.search-suggestions {
  margin-top: 8px;
  background: var(--card, #121724);
  border: 1px solid var(--border, #1a2130);
  border-radius: 8px;
  padding: 12px;
  max-height: 300px;
  overflow-y: auto;
}

.suggestions-section {
  margin-bottom: 12px;
}

.suggestions-section:last-child {
  margin-bottom: 0;
}

.suggestions-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
  font-size: 12px;
  color: var(--muted, #9aa4b2);
}

.btn-link {
  background: transparent;
  border: none;
  color: var(--primary, #6aa1ff);
  font-size: 12px;
  cursor: pointer;
  padding: 0;
}

.btn-link:hover {
  text-decoration: underline;
}

.suggestions-list {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.suggestion-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
  border-radius: 6px;
  cursor: pointer;
  transition: background 0.2s;
}

.suggestion-item:hover {
  background: var(--card-2, #0f1420);
}

.suggestion-icon {
  font-size: 14px;
}

.advanced-search {
  margin-top: 16px;
  padding: 16px;
  background: var(--card-2, #0f1420);
  border-radius: 8px;
  border: 1px solid var(--border, #1a2130);
}

.advanced-row {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 12px;
  flex-wrap: wrap;
}

.advanced-row:last-child {
  margin-bottom: 0;
}

.advanced-row label {
  font-size: 14px;
  color: var(--text, #e8edf7);
  min-width: 80px;
}

.filter-tags {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.filter-tag {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 4px 8px;
  border: 1px solid var(--border, #1a2130);
  border-radius: 6px;
  cursor: pointer;
  font-size: 12px;
  transition: all 0.2s;
}

.filter-tag:hover {
  background: var(--card, #121724);
}

.filter-tag input[type="checkbox"] {
  margin: 0;
  cursor: pointer;
}

.filter-tag input[type="checkbox"]:checked + span {
  color: var(--primary, #6aa1ff);
}

.date-input, .select-input {
  padding: 6px 12px;
  border: 1px solid var(--border, #1a2130);
  border-radius: 6px;
  background: var(--card, #121724);
  color: var(--text, #e8edf7);
  font-size: 14px;
}

.btn-secondary {
  background: var(--card-2, #0f1420);
  color: var(--text, #e8edf7);
  border: 1px solid var(--border, #1a2130);
}
</style>

