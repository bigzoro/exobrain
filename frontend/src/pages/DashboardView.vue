<template>
  <div class="dashboard-page">
    <h2>个人仪表盘</h2>
    
    <!-- 统计卡片 -->
    <div class="stats-grid">
      <div class="stat-card">
        <div class="stat-icon">⏰</div>
        <div class="stat-content">
          <div class="stat-label">今日提醒</div>
          <div class="stat-value">{{ stats.todayReminders }}</div>
        </div>
      </div>
      
      <div class="stat-card">
        <div class="stat-icon">📝</div>
        <div class="stat-content">
          <div class="stat-label">本周笔记</div>
          <div class="stat-value">{{ stats.weekNotes }}</div>
        </div>
      </div>
      
      <div class="stat-card">
        <div class="stat-icon">👥</div>
        <div class="stat-content">
          <div class="stat-label">联系人</div>
          <div class="stat-value">{{ stats.totalPeople }}</div>
        </div>
      </div>
      
      <div class="stat-card">
        <div class="stat-icon">✅</div>
        <div class="stat-content">
          <div class="stat-label">待办承诺</div>
          <div class="stat-value">{{ stats.pendingPromises }}</div>
        </div>
      </div>
    </div>

    <!-- 今日提醒 -->
    <div class="card mt-3">
      <h3>今日提醒</h3>
      <div v-if="todayReminders.length > 0" class="reminder-list">
        <div 
          v-for="r in todayReminders" 
          :key="r.id" 
          class="reminder-item"
          @click="goToReminders"
        >
          <div class="reminder-time">{{ formatTime(r.when || r.when_at) }}</div>
          <div class="reminder-text">{{ r.text }}</div>
          <div class="reminder-status">
            <span class="badge" :class="`badge-${r.status}`">{{ r.status }}</span>
          </div>
        </div>
      </div>
      <div v-else class="empty-state">今日暂无提醒</div>
    </div>

    <!-- 最近笔记 -->
    <div class="card mt-3">
      <h3>最近笔记</h3>
      <div v-if="recentNotes.length > 0" class="note-list">
        <div 
          v-for="n in recentNotes" 
          :key="n.id" 
          class="note-item"
          @click="goToNote(n.id)"
        >
          <div class="note-title">{{ n.title }}</div>
          <div class="note-preview">{{ n.raw.slice(0, 100) }}...</div>
          <div class="note-meta">{{ formatTime(n.created_at) }}</div>
        </div>
      </div>
      <div v-else class="empty-state">暂无笔记</div>
    </div>

    <!-- 最近联系人 -->
    <div class="card mt-3">
      <h3>最近联系人</h3>
      <div v-if="recentPeople.length > 0" class="people-list">
        <div 
          v-for="p in recentPeople" 
          :key="p.id" 
          class="people-item"
          @click="goToPerson(p.id)"
        >
          <div class="people-name">{{ p.name }}</div>
        </div>
      </div>
      <div v-else class="empty-state">暂无联系人</div>
    </div>

    <!-- 智能建议 -->
    <div class="card mt-3">
      <ActiveSuggestions />
    </div>

    <!-- 位置服务（移动端） -->
    <div v-if="isMobile" class="card mt-3">
      <LocationServices />
    </div>

    <!-- 传感器监控（移动端） -->
    <div v-if="isMobile" class="card mt-3">
      <SensorMonitor />
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onActivated } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '../api/api'
import { createSkeletonScreen, removeSkeletonScreen, getPreloadedData, initSmartPreload } from '../utils/loading-optimization'
import ActiveSuggestions from '../components/ActiveSuggestions.vue'
import LocationServices from '../components/LocationServices.vue'
import SensorMonitor from '../components/SensorMonitor.vue'

const router = useRouter()

const stats = ref({
  todayReminders: 0,
  weekNotes: 0,
  totalPeople: 0,
  pendingPromises: 0
})

const todayReminders = ref([])
const recentNotes = ref([])
const recentPeople = ref([])

function formatTime(timeStr) {
  if (!timeStr) return ''
  const d = new Date(timeStr)
  return d.toLocaleString('zh-CN', { 
    month: '2-digit', 
    day: '2-digit', 
    hour: '2-digit', 
    minute: '2-digit' 
  })
}

function goToReminders() {
  router.push('/reminders')
}

function goToNote(id) {
  router.push(`/notes`)
}

function goToPerson(id) {
  router.push(`/people/${id}`)
}

let isLoadingDashboard = false
let lastLoadTime = 0
const MIN_LOAD_INTERVAL = 2000 // 最小加载间隔：2秒

async function loadDashboard() {
  // 防止重复加载
  if (isLoadingDashboard) {
    return
  }
  
  // 检查是否在最小加载间隔内
  const now = Date.now()
  if (now - lastLoadTime < MIN_LOAD_INTERVAL) {
    return
  }
  
  isLoadingDashboard = true
  lastLoadTime = now
  
  // 显示骨架屏
  const container = document.querySelector('.dashboard-page')
  const skeleton = container ? createSkeletonScreen(container, 'dashboard') : null

  try {
    // 尝试使用预加载数据
    const preloaded = getPreloadedData()
    
    // 加载提醒（添加错误处理，避免 429 错误导致页面崩溃）
    let reminders = []
    try {
      if (preloaded && preloaded.reminders) {
        reminders = preloaded.reminders
      } else {
        reminders = await api.listReminders()
      }
    } catch (err) {
      console.warn('加载提醒失败:', err)
      // 429 错误时不抛出，使用空数组继续
      if (err.message && err.message.includes('请求过于频繁')) {
        reminders = []
      } else {
        throw err
      }
    }
    const now = new Date()
    const todayStart = new Date(now.getFullYear(), now.getMonth(), now.getDate())
    const todayEnd = new Date(todayStart)
    todayEnd.setDate(todayEnd.getDate() + 1)
    
    todayReminders.value = reminders.filter(r => {
      const when = new Date(r.when || r.when_at)
      return when >= todayStart && when < todayEnd && r.status === 'pending'
    }).slice(0, 5)
    
    stats.value.todayReminders = todayReminders.value.length

    // 加载笔记（添加错误处理）
    let notes = []
    try {
      if (preloaded && preloaded.notes) {
        notes = preloaded.notes
      } else {
        notes = await api.listNotes()
      }
    } catch (err) {
      console.warn('加载笔记失败:', err)
      if (err.message && err.message.includes('请求过于频繁')) {
        notes = []
      } else {
        throw err
      }
    }
    
    const weekAgo = new Date()
    weekAgo.setDate(weekAgo.getDate() - 7)
    
    recentNotes.value = notes.filter(n => {
      const created = new Date(n.created_at)
      return created >= weekAgo
    }).slice(0, 5)
    
    stats.value.weekNotes = recentNotes.value.length

    // 加载联系人（添加错误处理）
    let people = []
    try {
      people = await api.peopleSearch('?limit=10')
      recentPeople.value = people.slice(0, 5)
      stats.value.totalPeople = people.length
    } catch (err) {
      console.warn('加载联系人失败:', err)
      if (err.message && err.message.includes('请求过于频繁')) {
        people = []
      }
    }

    // 加载承诺（如果有API）
    try {
      const promises = await api.promisesOverview()
      if (promises && promises.pending) {
        stats.value.pendingPromises = promises.pending.length || 0
      }
    } catch (e) {
      // 忽略错误
    }
  } catch (error) {
    console.error('加载仪表盘失败:', error)
    // 429 错误不显示错误提示，避免干扰用户
    if (!error.message || !error.message.includes('请求过于频繁')) {
      // 其他错误可以显示提示
    }
  } finally {
    // 延迟重置加载标志，避免频繁加载
    setTimeout(() => {
      isLoadingDashboard = false
    }, 500)
    // 移除骨架屏
    if (skeleton) {
      removeSkeletonScreen(skeleton)
    }
  }
}

// 防止重复加载的标志
let hasLoaded = false
let mountedTime = 0

onMounted(() => {
  mountedTime = Date.now()
  if (!hasLoaded) {
    hasLoaded = true
    // 延迟加载，避免与其他初始化冲突
    setTimeout(() => {
      loadDashboard()
      // 初始化智能预加载
      initSmartPreload()
    }, 100)
  }
})

// 使用 onActivated 处理 keep-alive 情况
onActivated(() => {
  // 如果组件被激活但还没有加载过，则加载
  // 或者距离上次加载超过5分钟，则重新加载
  const now = Date.now()
  if (!hasLoaded || (now - mountedTime > 5 * 60 * 1000)) {
    hasLoaded = true
    mountedTime = now
    setTimeout(() => {
      loadDashboard()
    }, 100)
  }
})
</script>

<style scoped>
.dashboard-page {
  padding: 16px;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 16px;
  margin-top: 16px;
}

.stat-card {
  background: var(--card);
  border: 1px solid var(--border);
  border-radius: var(--r-lg);
  padding: 20px;
  display: flex;
  align-items: center;
  gap: 16px;
  transition: transform 0.2s, box-shadow 0.2s;
}

.stat-card:hover {
  transform: translateY(-2px);
  box-shadow: var(--shadow-md);
}

.stat-icon {
  font-size: 32px;
}

.stat-content {
  flex: 1;
}

.stat-label {
  font-size: 14px;
  color: var(--muted);
  margin-bottom: 4px;
}

.stat-value {
  font-size: 28px;
  font-weight: 700;
  color: var(--text);
}

.reminder-list,
.note-list,
.people-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin-top: 12px;
}

.reminder-item,
.note-item,
.people-item {
  padding: 12px;
  border: 1px solid var(--border);
  border-radius: var(--r-sm);
  cursor: pointer;
  transition: background 0.2s;
}

.reminder-item:hover,
.note-item:hover,
.people-item:hover {
  background: var(--card-2);
}

.reminder-item {
  display: flex;
  align-items: center;
  gap: 12px;
}

.reminder-time {
  font-size: 14px;
  color: var(--muted);
  min-width: 80px;
}

.reminder-text {
  flex: 1;
  font-size: 14px;
}

.reminder-status {
  margin-left: auto;
}

.note-title {
  font-size: 16px;
  font-weight: 600;
  margin-bottom: 4px;
}

.note-preview {
  font-size: 14px;
  color: var(--muted);
  margin-bottom: 4px;
}

.note-meta {
  font-size: 12px;
  color: var(--muted);
}

.people-name {
  font-size: 16px;
  font-weight: 500;
}

.empty-state {
  text-align: center;
  padding: 40px;
  color: var(--muted);
}

.badge {
  padding: 4px 8px;
  border-radius: 4px;
  font-size: 12px;
}

.badge-pending {
  background: var(--warning);
  color: #000;
}

.badge-done {
  background: var(--success);
  color: #000;
}
</style>

