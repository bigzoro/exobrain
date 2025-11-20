<template>
  <header class="app-header">
    <div class="app-header-inner">
      <div class="brand">
        <span class="dot"></span>
        <span>Exobrain</span>
      </div>
      
      <!-- 全局搜索框 -->
      <div class="global-search" v-if="currentUser">
        <input
          ref="searchInput"
          v-model="searchQuery"
          type="text"
          class="global-search-input"
          placeholder="搜索笔记、提醒、联系人... (Ctrl+K)"
          @keyup.enter="handleGlobalSearch"
          @focus="showSearchSuggestions = true"
          @blur="setTimeout(() => showSearchSuggestions = false, 200)"
        />
        <div v-if="showSearchSuggestions && searchQuery" class="search-suggestions">
          <div class="suggestion-item" @click="handleGlobalSearch">
            <span class="suggestion-icon">🔍</span>
            <span>搜索 "{{ searchQuery }}"</span>
            <span class="suggestion-hint">Enter</span>
          </div>
        </div>
      </div>
      
      <!-- 快速创建菜单 -->
      <div class="quick-create-menu" v-if="currentUser">
        <button class="quick-create-btn" @click="showQuickCreate = !showQuickCreate">
          + 快速创建
        </button>
        <div v-if="showQuickCreate" class="quick-create-dropdown" @click.stop>
          <div class="quick-create-item" @click="quickCreateNote">
            <span class="icon">📝</span>
            <span>新建笔记</span>
          </div>
          <div class="quick-create-item" @click="quickCreateReminder">
            <span class="icon">⏰</span>
            <span>新建提醒</span>
          </div>
          <div class="quick-create-item" @click="quickCreateChat">
            <span class="icon">💬</span>
            <span>新建对话</span>
          </div>
        </div>
      </div>
      
      <nav class="topnav">
        <!-- 核心功能 -->
        <RouterLink to="/dashboard" class="nav-item">
          <span class="nav-icon">📊</span>
          <span class="nav-text">仪表盘</span>
        </RouterLink>
        <RouterLink to="/chat" class="nav-item">
          <span class="nav-icon">💬</span>
          <span class="nav-text">聊天</span>
        </RouterLink>
        <RouterLink to="/notes" class="nav-item">
          <span class="nav-icon">📝</span>
          <span class="nav-text">笔记</span>
        </RouterLink>
        <RouterLink to="/reminders" class="nav-item">
          <span class="nav-icon">⏰</span>
          <span class="nav-text">提醒</span>
        </RouterLink>
        
        <!-- 更多功能菜单 -->
        <div class="more-menu" v-if="currentUser">
          <button class="nav-item more-btn" @click="showMoreMenu = !showMoreMenu">
            <span class="nav-icon">⋯</span>
            <span class="nav-text">更多</span>
          </button>
          <div v-if="showMoreMenu" class="more-dropdown" @click.stop>
            <RouterLink to="/images" @click="showMoreMenu = false" class="more-item">
              <span class="icon">🖼️</span>
              <span>图片识别</span>
            </RouterLink>
            <RouterLink to="/graph" @click="showMoreMenu = false" class="more-item">
              <span class="icon">🕸️</span>
              <span>知识图谱</span>
            </RouterLink>
            <RouterLink to="/timeline" @click="showMoreMenu = false" class="more-item">
              <span class="icon">📅</span>
              <span>时间线</span>
            </RouterLink>
            <RouterLink to="/people" @click="showMoreMenu = false" class="more-item">
              <span class="icon">👥</span>
              <span>联系人</span>
            </RouterLink>
            <RouterLink to="/promises" @click="showMoreMenu = false" class="more-item">
              <span class="icon">🤝</span>
              <span>承诺总览</span>
            </RouterLink>
            <RouterLink to="/knowledge" @click="showMoreMenu = false" class="more-item">
              <span class="icon">📚</span>
              <span>知识中心</span>
            </RouterLink>
            <RouterLink to="/review" @click="showMoreMenu = false" class="more-item">
              <span class="icon">🧠</span>
              <span>智能复习</span>
            </RouterLink>
            <RouterLink to="/voice-note" @click="showMoreMenu = false" class="more-item">
              <span class="icon">🎙️</span>
              <span>语音笔记</span>
            </RouterLink>
            <RouterLink to="/map" @click="showMoreMenu = false" class="more-item">
              <span class="icon">🗺️</span>
              <span>地图服务</span>
            </RouterLink>
          </div>
        </div>
        
        <!-- 用户菜单 -->
        <div v-if="currentUser" class="user-menu">
          <button class="user-btn" @click="showUserMenu = !showUserMenu">
            <span class="user-avatar">{{ currentUser.username.charAt(0).toUpperCase() }}</span>
            <span class="username">{{ currentUser.username }}</span>
            <span class="dropdown-arrow">▼</span>
          </button>
          <div v-if="showUserMenu" class="user-dropdown" @click.stop>
            <RouterLink to="/settings" @click="showUserMenu = false" class="user-item">
              <span class="icon">⚙️</span>
              <span>设置</span>
            </RouterLink>
            <div class="user-item divider"></div>
            <button class="user-item" @click="handleLogout">
              <span class="icon">🚪</span>
              <span>登出</span>
            </button>
          </div>
        </div>
        <RouterLink v-else to="/login" class="nav-item">登录</RouterLink>
      </nav>
    </div>
  </header>

        <div class="container">
          <main class="mt-3">
            <RouterView />
          </main>
        </div>
        
        <!-- 浮动快捷操作按钮 -->
        <FloatingActionButton v-if="currentUser" />
        
        <!-- 离线同步指示器 -->
        <OfflineSyncIndicator v-if="currentUser" />
      </template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { api } from './api/api'
import { requestNotificationPermission, showNotification, hasNotificationPermission } from './utils/notifications'
import FloatingActionButton from './components/FloatingActionButton.vue'
import OfflineSyncIndicator from './components/OfflineSyncIndicator.vue'
import { useNativeFeatures } from './composables/useNativeFeatures'
import { usePushNotifications } from './composables/usePushNotifications'

const router = useRouter()
const currentUser = ref(null)
const searchQuery = ref('')
const searchInput = ref(null)
const showSearchSuggestions = ref(false)
const showQuickCreate = ref(false)
const showMoreMenu = ref(false)
const showUserMenu = ref(false)

let reminderPollInterval = null
let suggestionsStreamPromise = null

// 使用原生功能
const {
  showReminderNotification,
  showSuggestionNotification
} = useNativeFeatures()

// 使用推送通知
const {
  initialized: pushInitialized,
  registered: pushRegistered,
  initialize: initPush,
  register: registerPush
} = usePushNotifications()

// 加载用户信息
async function loadUser() {
  const token = localStorage.getItem('auth_token')
  if (!token) {
    currentUser.value = null
    return
  }

  try {
    const userStr = localStorage.getItem('auth_user')
    if (userStr) {
      currentUser.value = JSON.parse(userStr)
    } else {
      // 从服务器获取用户信息
      const user = await api.getMe()
      currentUser.value = user
      localStorage.setItem('auth_user', JSON.stringify(user))
    }
    
    // 用户登录后，初始化推送通知
    if (currentUser.value && !pushInitialized.value) {
      setTimeout(async () => {
        await initPush()
        if (pushInitialized.value && !pushRegistered.value) {
          await registerPush()
        }
      }, 1000) // 延迟1秒，确保其他初始化完成
    }
  } catch (e) {
    console.error('load user error', e)
    // Token 可能已过期，清除
    localStorage.removeItem('auth_token')
    localStorage.removeItem('auth_user')
    currentUser.value = null
  }
}

// 登出
async function handleLogout() {
  try {
    await api.logout()
  } catch (e) {
    console.error('logout error', e)
  }
  currentUser.value = null
  stopSuggestionsStream()
  router.push('/login')
}

// 全局搜索
function handleGlobalSearch() {
  if (!searchQuery.value.trim()) return
  router.push(`/search?q=${encodeURIComponent(searchQuery.value.trim())}`)
  searchQuery.value = ''
  showSearchSuggestions.value = false
}

// 快捷键支持
function handleKeyDown(e) {
  // Ctrl+K 或 Cmd+K 打开搜索
  if ((e.ctrlKey || e.metaKey) && e.key === 'k') {
    e.preventDefault()
    searchInput.value?.focus()
  }
  // Esc 关闭快速创建菜单
  if (e.key === 'Escape') {
    showQuickCreate.value = false
    showSearchSuggestions.value = false
  }
}

// 快速创建
function quickCreateNote() {
  router.push('/notes')
  showQuickCreate.value = false
  // 可以添加逻辑自动打开创建表单
  setTimeout(() => {
    const noteForm = document.querySelector('.note-form')
    if (noteForm) noteForm.scrollIntoView({ behavior: 'smooth' })
  }, 100)
}

function quickCreateReminder() {
  router.push('/reminders')
  showQuickCreate.value = false
  setTimeout(() => {
    const reminderForm = document.querySelector('.reminder-form')
    if (reminderForm) reminderForm.scrollIntoView({ behavior: 'smooth' })
  }, 100)
}

function quickCreateChat() {
  router.push('/chat')
  showQuickCreate.value = false
}

// 点击外部关闭菜单
function handleClickOutside(e) {
  if (!e.target.closest('.quick-create-menu')) {
    showQuickCreate.value = false
  }
  if (!e.target.closest('.more-menu')) {
    showMoreMenu.value = false
  }
  if (!e.target.closest('.user-menu')) {
    showUserMenu.value = false
  }
}

function closeAllMenus() {
  showQuickCreate.value = false
  showMoreMenu.value = false
  showUserMenu.value = false
  showSearchSuggestions.value = false
}

// 提醒通知轮询
async function startReminderPolling() {
  // 检查是否启用通知
  const enabled = localStorage.getItem('reminder_notifications_enabled') === 'true'
  if (!enabled) return

  // 请求通知权限
  if (!hasNotificationPermission()) {
    const granted = await requestNotificationPermission()
    if (!granted) {
      console.log('通知权限未授予')
      return
    }
  }

  // 立即检查一次
  checkDueReminders()

  // 每30秒检查一次
  reminderPollInterval = setInterval(() => {
    checkDueReminders()
  }, 30000)
}

async function checkDueReminders() {
  try {
    const reminders = await api.pullDueReminders({
      limit: 10,
      cooldown: 60,
      claim: true
    })

    if (reminders && reminders.length > 0) {
      reminders.forEach(reminder => {
        // 使用原生通知（带操作按钮）
        showReminderNotification(reminder)
      })
    }
  } catch (error) {
    console.error('检查提醒失败:', error)
  }
}

function stopReminderPolling() {
  if (reminderPollInterval) {
    clearInterval(reminderPollInterval)
    reminderPollInterval = null
  }
}

// 启动建议推送流
function startSuggestionsStream() {
  if (!currentUser.value) return

  // 如果已经有连接，先停止
  stopSuggestionsStream()

  // 启动新的SSE连接
  suggestionsStreamPromise = api.suggestionsStream(
    (event, data) => {
      if (event === 'connected') {
        console.log('建议推送连接已建立:', data)
      } else if (event === 'suggestion') {
        // 显示建议通知（使用原生通知）
        const suggestion = data
        if (suggestion.priority >= 4) {
          showSuggestionNotification(suggestion)
        }
      }
    },
    (error) => {
      console.error('建议推送连接错误:', error)
      // 5秒后重连
      setTimeout(() => {
        if (currentUser.value) {
          startSuggestionsStream()
        }
      }, 5000)
    }
  )
}

// 停止建议推送流
function stopSuggestionsStream() {
  // 注意：fetch + ReadableStream 方式无法直接关闭，但Promise会自然结束
  suggestionsStreamPromise = null
}

onMounted(() => {
  loadUser()
  document.addEventListener('keydown', handleKeyDown)
  document.addEventListener('click', handleClickOutside)
  
  // 启动提醒通知（延迟一下，等用户信息加载完成）
  setTimeout(() => {
    if (currentUser.value) {
      startReminderPolling()
      startSuggestionsStream()
    }
  }, 1000)
  
  // 监听通知设置变化
  window.addEventListener('reminder-notifications-changed', () => {
    stopReminderPolling()
    if (currentUser.value) {
      startReminderPolling()
    }
  })
  
  // 监听用户登录状态变化（用于重新连接建议推送）
  const checkUserAndConnect = () => {
    if (currentUser.value && !suggestionsStreamPromise) {
      startSuggestionsStream()
    } else if (!currentUser.value) {
      stopSuggestionsStream()
    }
  }
  
  // 定期检查用户状态（用于处理token刷新等情况）
  setInterval(checkUserAndConnect, 30000) // 每30秒检查一次
})

onUnmounted(() => {
  document.removeEventListener('keydown', handleKeyDown)
  document.removeEventListener('click', handleClickOutside)
  stopReminderPolling()
  stopSuggestionsStream()
})
</script>

<style scoped>
/* 局部只保留激活态强调，其他样式在 main.scss */
.topnav a.router-link-active { font-weight: 700; }

/* 导航项样式 */
.nav-item {
  display: flex;
  align-items: center;
  gap: 6px;
  text-decoration: none;
  white-space: nowrap;
}

.nav-icon {
  font-size: 16px;
  line-height: 1;
  flex-shrink: 0;
}

.nav-text {
  font-size: 14px;
}


/* 更多菜单 */
.more-menu {
  position: relative;
}

.more-btn {
  background: none;
  border: none;
  cursor: pointer;
  padding: 0;
}

.more-dropdown {
  position: absolute;
  top: 100%;
  left: 0;
  margin-top: 8px;
  background: var(--card);
  border: 1px solid var(--border);
  border-radius: var(--r-md);
  box-shadow: var(--shadow-md);
  z-index: 1000;
  min-width: 160px;
  overflow: hidden;
}

.more-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 16px;
  text-decoration: none;
  color: var(--text);
  transition: background 0.2s;
}

.more-item:hover {
  background: var(--card-2);
}

.more-item .icon {
  font-size: 16px;
  width: 20px;
  text-align: center;
}

/* 用户菜单 */
.user-menu {
  position: relative;
  margin-left: auto;
}

.user-btn {
  display: flex;
  align-items: center;
  gap: 8px;
  background: none;
  border: none;
  color: var(--text);
  cursor: pointer;
  padding: 6px 12px;
  border-radius: var(--r-sm);
  transition: background 0.2s;
}

.user-btn:hover {
  background: var(--card-2);
}

.user-avatar {
  width: 28px;
  height: 28px;
  border-radius: 50%;
  background: var(--primary);
  color: white;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 12px;
  font-weight: 600;
}

.username {
  font-size: 14px;
}

.dropdown-arrow {
  font-size: 10px;
  opacity: 0.6;
  transition: transform 0.2s;
}

.user-btn:hover .dropdown-arrow {
  opacity: 1;
}

.user-dropdown {
  position: absolute;
  top: 100%;
  right: 0;
  margin-top: 8px;
  background: var(--card);
  border: 1px solid var(--border);
  border-radius: var(--r-md);
  box-shadow: var(--shadow-md);
  z-index: 1000;
  min-width: 180px;
  overflow: hidden;
}

.user-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 16px;
  text-decoration: none;
  color: var(--text);
  background: none;
  border: none;
  width: 100%;
  text-align: left;
  cursor: pointer;
  font-size: 14px;
  transition: background 0.2s;
}

.user-item:hover {
  background: var(--card-2);
}

.user-item .icon {
  font-size: 16px;
  width: 20px;
  text-align: center;
}

.user-item.divider {
  height: 1px;
  padding: 0;
  margin: 4px 0;
  background: var(--border);
  cursor: default;
}

.user-item.divider:hover {
  background: var(--border);
}

/* 全局搜索框 */
.global-search {
  position: relative;
  flex: 1;
  max-width: 400px;
  margin: 0 16px;
}

.global-search-input {
  width: 100%;
  padding: 8px 12px;
  border: 1px solid var(--border, #ddd);
  border-radius: 8px;
  font-size: 14px;
  background: var(--bg, #fff);
}

.global-search-input:focus {
  outline: none;
  border-color: var(--primary, #007bff);
  box-shadow: 0 0 0 3px rgba(0, 123, 255, 0.1);
}

.search-suggestions {
  position: absolute;
  top: 100%;
  left: 0;
  right: 0;
  margin-top: 4px;
  background: white;
  border: 1px solid var(--border, #ddd);
  border-radius: 8px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
  z-index: 1000;
  max-height: 300px;
  overflow-y: auto;
}

.suggestion-item {
  display: flex;
  align-items: center;
  padding: 12px;
  cursor: pointer;
  gap: 8px;
}

.suggestion-item:hover {
  background: var(--hover-bg, #f5f5f5);
}

.suggestion-icon {
  font-size: 16px;
}

.suggestion-hint {
  margin-left: auto;
  font-size: 12px;
  color: var(--muted, #888);
  padding: 2px 6px;
  background: var(--bg-secondary, #f0f0f0);
  border-radius: 4px;
}

/* 快速创建菜单 */
.quick-create-menu {
  position: relative;
  margin-right: 12px;
}

.quick-create-btn {
  padding: 8px 16px;
  background: var(--primary, #007bff);
  color: white;
  border: none;
  border-radius: 6px;
  cursor: pointer;
  font-size: 14px;
  font-weight: 500;
}

.quick-create-btn:hover {
  background: var(--primary-dark, #0056b3);
}

.quick-create-dropdown {
  position: absolute;
  top: 100%;
  right: 0;
  margin-top: 8px;
  background: white;
  border: 1px solid var(--border, #ddd);
  border-radius: 8px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
  z-index: 1000;
  min-width: 180px;
  overflow: hidden;
}

.quick-create-item {
  display: flex;
  align-items: center;
  padding: 12px 16px;
  cursor: pointer;
  gap: 12px;
  transition: background 0.2s;
}

.quick-create-item:hover {
  background: var(--hover-bg, #f5f5f5);
}

.quick-create-item .icon {
  font-size: 18px;
}

</style>
