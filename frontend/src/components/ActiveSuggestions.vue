<template>
  <div class="active-suggestions">
    <div class="suggestions-header">
      <h3>智能建议</h3>
      <div class="header-actions">
        <button 
          class="btn-icon" 
          @click="showFilter = !showFilter"
          :title="showFilter ? '隐藏筛选' : '筛选'"
        >
          🔍
        </button>
        <button class="btn-icon" @click="refresh" :disabled="loading">
          {{ loading ? '🔄' : '↻' }}
        </button>
      </div>
    </div>

    <!-- 筛选栏 -->
    <div v-if="showFilter" class="filter-bar">
      <select v-model="filterType" class="filter-select">
        <option value="all">全部类型</option>
        <option value="reminder">提醒</option>
        <option value="note">笔记</option>
        <option value="context">上下文</option>
        <option value="prediction">预测</option>
        <option value="recommend">推荐</option>
        <option value="insight">洞察</option>
      </select>
      <select v-model="filterPriority" class="filter-select">
        <option value="all">全部优先级</option>
        <option value="high">高优先级 (8-10)</option>
        <option value="medium">中优先级 (5-7)</option>
        <option value="low">低优先级 (1-4)</option>
      </select>
      <button class="btn-small" @click="clearFilter">清除筛选</button>
    </div>

    <div v-if="loading" class="loading">加载中...</div>
    <div v-else-if="filteredSuggestions.length === 0" class="empty">
      {{ suggestions.length === 0 ? '暂无建议' : '没有符合条件的建议' }}
    </div>
    <div v-else class="suggestions-list">
      <div
        v-for="(suggestion, index) in filteredSuggestions"
        :key="index"
        class="suggestion-item"
        :class="`priority-${suggestion.priority}`"
        @click="handleSuggestion(suggestion)"
      >
        <div class="suggestion-header">
          <span class="suggestion-type">{{ getTypeLabel(suggestion.type) }}</span>
          <div class="suggestion-meta">
            <span class="suggestion-priority">{{ '⭐'.repeat(suggestion.priority) }}</span>
            <button 
              v-if="suggestion.id"
              class="btn-icon-small" 
              @click.stop="dismissSuggestion(suggestion)"
              title="忽略"
            >
              ✕
            </button>
          </div>
        </div>
        <div class="suggestion-title">{{ suggestion.title }}</div>
        <div class="suggestion-content">{{ suggestion.content }}</div>
        <div v-if="suggestion.expires_at" class="suggestion-expires">
          有效期至：{{ formatTime(suggestion.expires_at) }}
        </div>
        <div v-if="suggestion.action_data" class="suggestion-actions">
          <button 
            v-for="(action, key) in getActionButtons(suggestion)"
            :key="key"
            class="btn-action"
            @click.stop="executeAction(suggestion, action)"
          >
            {{ action.label }}
          </button>
        </div>
      </div>
    </div>

    <!-- 操作反馈 -->
    <div v-if="actionFeedback" class="action-feedback" :class="actionFeedback.type">
      {{ actionFeedback.message }}
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '../api/api'
import { toast } from '../ui/toast'

const router = useRouter()
const suggestions = ref([])
const loading = ref(false)
const showFilter = ref(false)
const filterType = ref('all')
const filterPriority = ref('all')
const actionFeedback = ref(null)
const dismissedSuggestions = ref(new Set())

// 筛选后的建议
const filteredSuggestions = computed(() => {
  let filtered = suggestions.value.filter(s => !dismissedSuggestions.value.has(s.id))
  
  if (filterType.value !== 'all') {
    filtered = filtered.filter(s => s.type === filterType.value)
  }
  
  if (filterPriority.value !== 'all') {
    if (filterPriority.value === 'high') {
      filtered = filtered.filter(s => s.priority >= 8)
    } else if (filterPriority.value === 'medium') {
      filtered = filtered.filter(s => s.priority >= 5 && s.priority < 8)
    } else if (filterPriority.value === 'low') {
      filtered = filtered.filter(s => s.priority < 5)
    }
  }
  
  return filtered
})

let isRefreshing = false

function refresh() {
  // 防止重复刷新
  if (isRefreshing || loading.value) {
    return
  }
  
  isRefreshing = true
  loading.value = true
  
  api.getActiveSuggestions()
    .then(data => {
      suggestions.value = data || []
    })
    .catch(err => {
      console.error('获取建议失败:', err)
      // 429 错误不显示错误提示，避免干扰用户
      if (!err.message || !err.message.includes('请求过于频繁')) {
        showFeedback('error', '获取建议失败: ' + err.message)
      }
    })
    .finally(() => {
      loading.value = false
      isRefreshing = false
    })
}

function handleSuggestion(suggestion) {
  executeAction(suggestion, { action: suggestion.action, data: suggestion.action_data })
}

function executeAction(suggestion, action) {
  const actionType = action.action || suggestion.action
  const actionData = action.data || suggestion.action_data
  
  try {
    switch (actionType) {
      case 'view_reminders':
        router.push('/reminders')
        showFeedback('success', '已跳转到提醒页面')
        break
      case 'create_reminder_from_note':
        if (actionData?.note_id) {
          router.push(`/notes/${actionData.note_id}`)
          showFeedback('success', '已跳转到笔记页面')
        }
        break
      case 'view_meeting_prep':
        if (actionData?.reminder_id) {
          router.push('/reminders')
          showFeedback('success', '已跳转到提醒页面')
        }
        break
      case 'create_daily_summary':
        router.push('/knowledge')
        showFeedback('success', '已跳转到知识中心')
        break
      case 'view_promises':
        router.push('/promises')
        showFeedback('success', '已跳转到承诺页面')
        break
      case 'view_today':
        router.push('/')
        showFeedback('success', '已跳转到今日视图')
        break
      case 'view_week_plan':
        router.push('/calendar')
        showFeedback('success', '已跳转到日历页面')
        break
      case 'view_people':
        router.push('/people')
        showFeedback('success', '已跳转到联系人页面')
        break
      default:
        console.log('未处理的操作:', actionType)
        showFeedback('info', '操作已执行')
    }
  } catch (err) {
    showFeedback('error', '执行操作失败: ' + err.message)
  }
}

function getActionButtons(suggestion) {
  const buttons = []
  
  if (suggestion.action === 'view_reminders') {
    buttons.push({ label: '查看提醒', action: 'view_reminders' })
  } else if (suggestion.action === 'view_promises') {
    buttons.push({ label: '查看承诺', action: 'view_promises' })
  } else if (suggestion.action === 'create_daily_summary') {
    buttons.push({ label: '创建总结', action: 'create_daily_summary' })
  } else if (suggestion.action === 'view_today') {
    buttons.push({ label: '查看今日', action: 'view_today' })
  } else if (suggestion.action === 'view_week_plan') {
    buttons.push({ label: '查看周计划', action: 'view_week_plan' })
  } else if (suggestion.action === 'view_people') {
    buttons.push({ label: '查看联系人', action: 'view_people' })
  }
  
  return buttons
}

function dismissSuggestion(suggestion) {
  if (suggestion.id) {
    dismissedSuggestions.value.add(suggestion.id)
    showFeedback('info', '已忽略该建议')
    
    // 3秒后自动清除反馈
    setTimeout(() => {
      actionFeedback.value = null
    }, 3000)
  }
}

function clearFilter() {
  filterType.value = 'all'
  filterPriority.value = 'all'
}

function showFeedback(type, message) {
  actionFeedback.value = { type, message }
  setTimeout(() => {
    actionFeedback.value = null
  }, 3000)
}

function getTypeLabel(type) {
  const labels = {
    reminder: '提醒',
    note: '笔记',
    context: '上下文',
    prediction: '预测',
    recommend: '推荐',
    insight: '洞察'
  }
  return labels[type] || type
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

let refreshInterval = null

onMounted(() => {
  refresh()
  // 每5分钟自动刷新（避免频繁请求）
  refreshInterval = setInterval(() => {
    // 检查是否正在加载，避免重复请求
    if (!loading.value) {
      refresh()
    }
  }, 5 * 60 * 1000)
})

onUnmounted(() => {
  if (refreshInterval) {
    clearInterval(refreshInterval)
    refreshInterval = null
  }
})
</script>

<style scoped>
.active-suggestions {
  padding: 16px;
}

.suggestions-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}

.suggestions-header h3 {
  margin: 0;
  font-size: 18px;
}

.btn-icon {
  background: transparent;
  border: none;
  font-size: 20px;
  cursor: pointer;
  padding: 4px 8px;
}

.suggestions-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.suggestion-item {
  padding: 16px;
  background: var(--card, #121724);
  border: 1px solid var(--border, #1a2130);
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.2s;
}

.suggestion-item:hover {
  background: var(--card-2, #0f1420);
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.2);
}

.suggestion-item.priority-5 {
  border-left: 4px solid var(--danger, #ff6b6b);
}

.suggestion-item.priority-4 {
  border-left: 4px solid var(--warning, #ffc857);
}

.suggestion-item.priority-3 {
  border-left: 4px solid var(--primary, #6aa1ff);
}

.suggestion-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}

.suggestion-type {
  font-size: 12px;
  color: var(--muted, #9aa4b2);
  padding: 2px 8px;
  background: var(--card-2, #0f1420);
  border-radius: 4px;
}

.suggestion-priority {
  font-size: 12px;
}

.suggestion-title {
  font-size: 16px;
  font-weight: 600;
  margin-bottom: 8px;
  color: var(--text, #e8edf7);
}

.suggestion-content {
  font-size: 14px;
  color: var(--muted, #9aa4b2);
  line-height: 1.5;
  white-space: pre-wrap;
}

.suggestion-expires {
  margin-top: 8px;
  font-size: 12px;
  color: var(--muted, #9aa4b2);
}

.loading, .empty {
  text-align: center;
  padding: 40px;
  color: var(--muted, #9aa4b2);
}

.header-actions {
  display: flex;
  gap: 8px;
  align-items: center;
}

.filter-bar {
  display: flex;
  gap: 8px;
  margin-bottom: 16px;
  padding: 12px;
  background: var(--card-2, #0f1420);
  border-radius: 8px;
  flex-wrap: wrap;
}

.filter-select {
  padding: 6px 12px;
  border: 1px solid var(--border, #1a2130);
  border-radius: 6px;
  background: var(--card, #121724);
  color: var(--text, #e8edf7);
  font-size: 14px;
  cursor: pointer;
}

.btn-small {
  padding: 6px 12px;
  border: 1px solid var(--border, #1a2130);
  border-radius: 6px;
  background: var(--card, #121724);
  color: var(--text, #e8edf7);
  font-size: 12px;
  cursor: pointer;
}

.btn-small:hover {
  background: var(--card-2, #0f1420);
}

.suggestion-meta {
  display: flex;
  align-items: center;
  gap: 8px;
}

.btn-icon-small {
  background: transparent;
  border: none;
  color: var(--muted, #9aa4b2);
  font-size: 14px;
  cursor: pointer;
  padding: 2px 4px;
  border-radius: 4px;
}

.btn-icon-small:hover {
  background: var(--card-2, #0f1420);
  color: var(--text, #e8edf7);
}

.suggestion-actions {
  display: flex;
  gap: 8px;
  margin-top: 12px;
  flex-wrap: wrap;
}

.btn-action {
  padding: 6px 12px;
  border: 1px solid var(--border, #1a2130);
  border-radius: 6px;
  background: var(--primary, #6aa1ff);
  color: white;
  font-size: 12px;
  cursor: pointer;
  transition: all 0.2s;
}

.btn-action:hover {
  background: var(--primary-hover, #5a91ef);
  transform: translateY(-1px);
}

.action-feedback {
  position: fixed;
  bottom: 20px;
  right: 20px;
  padding: 12px 20px;
  border-radius: 8px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.3);
  z-index: 1000;
  animation: slideIn 0.3s ease-out;
}

.action-feedback.success {
  background: #10b981;
  color: white;
}

.action-feedback.error {
  background: #ef4444;
  color: white;
}

.action-feedback.info {
  background: #6aa1ff;
  color: white;
}

@keyframes slideIn {
  from {
    transform: translateX(100%);
    opacity: 0;
  }
  to {
    transform: translateX(0);
    opacity: 1;
  }
}
</style>

