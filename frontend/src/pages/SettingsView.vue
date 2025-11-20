<template>
  <div class="page">
    <h2>设置</h2>

    <section class="sec">
      <h3>周报/日报 Digest</h3>
      <div class="row">
        <label class="label">收件邮箱：</label>
        <input v-model="digestEmail" placeholder="you@example.com" class="ipt"/>
        <button class="btn" @click="saveEmail">保存</button>
        <button class="btn ghost" @click="sendWeekly">立即发送周报</button>
      </div>
      <div v-if="preview" class="preview" v-html="preview"></div>
      <div v-if="mailNote" class="muted">{{ mailNote }}</div>
    </section>

    <section class="sec">
      <h3>日历订阅（ICS）</h3>
      <div class="row" style="gap:8px; align-items:center;">
        <div class="label">订阅链接：</div>
        <input :value="icsURL" readonly class="ipt" style="flex:1"/>
        <button class="btn ghost" @click="rotate">重置 Token</button>
      </div>
      <div class="muted" style="margin-top:4px;">把该地址添加到系统日历（只读订阅）。</div>
    </section>

    <section class="sec">
      <h3>浏览器通知</h3>
      <div class="row" style="gap:8px; align-items:center;">
        <label style="display: flex; align-items: center; gap: 8px; cursor: pointer;">
          <input 
            type="checkbox" 
            v-model="notificationsEnabled"
            @change="toggleNotifications"
          />
          <span>启用提醒通知</span>
        </label>
      </div>
      <div class="muted" style="margin-top:4px;">
        启用后，当提醒到达时会显示浏览器通知。需要授予通知权限。
        <span v-if="notificationStatus" class="notification-status">
          （{{ notificationStatus }}）
        </span>
      </div>
      <button 
        v-if="!hasPermission" 
        class="btn ghost" 
        style="margin-top: 8px;"
        @click="requestPermission"
      >
        请求通知权限
      </button>
    </section>

    <section class="sec">
      <h3>主题设置</h3>
      <div class="theme-selector">
        <div class="theme-grid">
          <div
            v-for="theme in availableThemes"
            :key="theme.key"
            class="theme-option"
            :class="{ active: currentTheme === theme.key }"
            @click="selectTheme(theme.key)"
          >
            <div class="theme-icon">{{ theme.icon }}</div>
            <div class="theme-name">{{ theme.name }}</div>
          </div>
        </div>
      </div>
      <div class="muted" style="margin-top:8px;">
        选择你喜欢的主题颜色。选择"跟随系统"将根据系统设置自动切换。
      </div>
    </section>

    <section class="sec">
      <h3>智能建议偏好</h3>
      
      <div class="pref-group">
        <label class="label">通知偏好：</label>
        <select v-model="suggestionPrefs.notification_pref" class="ipt">
          <option value="quiet">安静模式（只推送最紧急的建议）</option>
          <option value="normal">普通模式（推送重要建议）</option>
          <option value="active">活跃模式（推送更多建议）</option>
        </select>
      </div>

      <div class="pref-group">
        <label class="label">工作时间：</label>
        <div class="row" style="gap:8px; align-items:center;">
          <input 
            type="number" 
            v-model.number="suggestionPrefs.work_hours.start_hour" 
            min="0" 
            max="23" 
            class="ipt" 
            style="width:80px;"
          />
          <span>点 至</span>
          <input 
            type="number" 
            v-model.number="suggestionPrefs.work_hours.end_hour" 
            min="0" 
            max="23" 
            class="ipt" 
            style="width:80px;"
          />
          <span>点</span>
        </div>
      </div>

      <div class="pref-group">
        <label class="label">工作日：</label>
        <div class="checkbox-group">
          <label v-for="(day, idx) in weekDays" :key="idx" class="checkbox-label">
            <input 
              type="checkbox" 
              :value="idx" 
              v-model="suggestionPrefs.work_hours.days"
            />
            <span>{{ day }}</span>
          </label>
        </div>
      </div>

      <div class="pref-group">
        <label class="label">偏好时间段（小时，0-23）：</label>
        <input 
          v-model="preferredTimesInput" 
          placeholder="例如：9,10,14,15" 
          class="ipt"
        />
        <div class="muted" style="margin-top:4px;">
          输入您偏好的时间段，用逗号分隔，例如：9,10,14,15
        </div>
      </div>

      <div class="pref-group">
        <label class="label">活跃的星期几：</label>
        <div class="checkbox-group">
          <label v-for="(day, idx) in weekDays" :key="idx" class="checkbox-label">
            <input 
              type="checkbox" 
              :value="idx" 
              v-model="suggestionPrefs.active_days"
            />
            <span>{{ day }}</span>
          </label>
        </div>
      </div>

      <div class="row" style="margin-top:16px;">
        <button class="btn" @click="saveSuggestionPreferences">保存偏好设置</button>
        <span v-if="suggestionPrefsSaved" class="muted" style="margin-left:8px;">已保存</span>
      </div>
    </section>
  </div>
</template>

<script setup>
import { onMounted, ref, computed } from 'vue'
import api from '../api/api'
import { requestNotificationPermission, hasNotificationPermission } from '../utils/notifications'
import { getCurrentTheme, setTheme, getAvailableThemes } from '../utils/theme'

const digestEmail = ref('')
const icsToken = ref('')
const preview = ref('')
const mailNote = ref('')
const notificationsEnabled = ref(false)
const notificationStatus = ref('')
const hasPermission = ref(false)
const currentTheme = ref('dark')
const availableThemes = ref([])

// 建议偏好设置
const suggestionPrefs = ref({
  work_hours: {
    start_hour: 9,
    end_hour: 18,
    days: [1, 2, 3, 4, 5] // 周一到周五
  },
  preferred_times: [],
  active_days: [0, 1, 2, 3, 4, 5, 6], // 所有天
  notification_pref: 'normal'
})
const preferredTimesInput = ref('')
const suggestionPrefsSaved = ref(false)
const weekDays = ['周日', '周一', '周二', '周三', '周四', '周五', '周六']

const API_BASE = import.meta.env?.VITE_API_BASE || '/api'
const icsURL = computed(() => {
  const token = icsToken.value || ''
  const base = (window.location?.origin || '') + API_BASE
  return token ? `${base}/calendar.ics?token=${token}` : '(未生成)'
})

function updateNotificationStatus() {
  if (!('Notification' in window)) {
    notificationStatus.value = '浏览器不支持通知'
    hasPermission.value = false
    return
  }
  
  const permission = Notification.permission
  hasPermission.value = permission === 'granted'
  
  if (permission === 'granted') {
    notificationStatus.value = '已授予权限'
  } else if (permission === 'denied') {
    notificationStatus.value = '已拒绝权限'
  } else {
    notificationStatus.value = '未请求权限'
  }
}

function selectTheme(themeKey) {
  currentTheme.value = themeKey
  setTheme(themeKey)
}

async function load() {
  const res = await api.settingsGet()
  const s = res.data || res
  digestEmail.value = s.digest_email || ''
  icsToken.value = s.ics_token || ''
  if (!icsToken.value) {
    // 初始化生成一次
    const r = await api.rotateIcsToken()
    icsToken.value = (r.data && r.data.ics_token) || r.ics_token || ''
  }
  
  // 加载通知设置
  notificationsEnabled.value = localStorage.getItem('reminder_notifications_enabled') === 'true'
  updateNotificationStatus()
  
  // 加载主题设置
  currentTheme.value = getCurrentTheme()
  availableThemes.value = getAvailableThemes()
  
  // 加载建议偏好设置
  await loadSuggestionPreferences()
}

async function loadSuggestionPreferences() {
  try {
    const prefs = await api.getSuggestionPreferences()
    if (prefs) {
      suggestionPrefs.value = {
        work_hours: prefs.work_hours || { start_hour: 9, end_hour: 18, days: [1, 2, 3, 4, 5] },
        preferred_times: prefs.preferred_times || [],
        active_days: prefs.active_days || [0, 1, 2, 3, 4, 5, 6],
        notification_pref: prefs.notification_pref || 'normal'
      }
      preferredTimesInput.value = prefs.preferred_times?.join(',') || ''
    }
  } catch (e) {
    console.error('加载建议偏好失败:', e)
  }
}

async function saveSuggestionPreferences() {
  try {
    // 解析偏好时间段
    const preferredTimes = preferredTimesInput.value
      .split(',')
      .map(s => parseInt(s.trim()))
      .filter(n => !isNaN(n) && n >= 0 && n <= 23)
    
    const prefs = {
      ...suggestionPrefs.value,
      preferred_times: preferredTimes
    }
    
    await api.updateSuggestionPreferences(prefs)
    suggestionPrefsSaved.value = true
    setTimeout(() => {
      suggestionPrefsSaved.value = false
    }, 2000)
  } catch (e) {
    console.error('保存建议偏好失败:', e)
    alert('保存失败：' + (e.message || '未知错误'))
  }
}

function toggleNotifications() {
  localStorage.setItem('reminder_notifications_enabled', notificationsEnabled.value ? 'true' : 'false')
  if (notificationsEnabled.value && !hasPermission.value) {
    requestPermission()
  }
  // 触发页面重新加载以应用设置（或使用事件通知 App.vue）
  window.dispatchEvent(new Event('reminder-notifications-changed'))
}

async function requestPermission() {
  const granted = await requestNotificationPermission()
  updateNotificationStatus()
  if (granted) {
    notificationsEnabled.value = true
    localStorage.setItem('reminder_notifications_enabled', 'true')
    alert('通知权限已授予')
  } else {
    alert('通知权限被拒绝，请在浏览器设置中允许通知')
  }
}

async function saveEmail() {
  await api.settingsUpdate({ digest_email: digestEmail.value })
  alert('已保存')
}

async function sendWeekly() {
  preview.value = ''
  mailNote.value = ''
  const r = await api.digestSend('weekly')
  // 如果未配置Postmark，后端会返回预览HTML
  preview.value = r.preview || ''
  if (r.note) mailNote.value = r.note
}

async function rotate() {
  const r = await api.rotateIcsToken()
  icsToken.value = (r.data && r.data.ics_token) || r.ics_token || ''
}

onMounted(load)
</script>

<style scoped>
.pref-group {
  margin-bottom: 16px;
}

.pref-group .label {
  display: block;
  margin-bottom: 8px;
  font-weight: 500;
}

.checkbox-group {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  margin-top: 8px;
}

.checkbox-label {
  display: flex;
  align-items: center;
  gap: 6px;
  cursor: pointer;
  user-select: none;
}

.checkbox-label input[type="checkbox"] {
  cursor: pointer;
}
.page{ padding:16px; }
.sec{ margin-bottom:20px; }
.row{ display:flex; gap:10px; align-items:center; margin:10px 0; }
.label{ min-width:90px; color:var(--muted); }
.ipt{ flex:0 1 360px; padding:6px 10px; border:1px solid var(--border); border-radius:8px; background:var(--input); color:var(--text); }
.btn{ padding:6px 10px; border-radius:8px; border:0; background:var(--primary); color:#fff; cursor:pointer; }
.btn.ghost{ background:transparent; color:var(--primary); border:1px solid var(--primary); }
.preview{ margin-top:10px; padding:10px; border:1px solid var(--border); border-radius:12px; background:var(--card); }
.muted{ color:var(--muted); font-size:12px; }

/* 主题选择器 */
.theme-selector {
  margin-top: 12px;
}

.theme-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(100px, 1fr));
  gap: 12px;
  margin-top: 12px;
}

.theme-option {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  padding: 16px 12px;
  border: 2px solid var(--border);
  border-radius: var(--r-md);
  background: var(--card);
  cursor: pointer;
  transition: all 0.2s ease;
  text-align: center;
}

.theme-option:hover {
  border-color: var(--primary);
  background: var(--card-2);
  transform: translateY(-2px);
  box-shadow: var(--shadow-sm);
}

.theme-option.active {
  border-color: var(--primary);
  background: color-mix(in oklab, var(--primary) 15%, transparent);
  box-shadow: 0 0 0 3px color-mix(in oklab, var(--primary) 20%, transparent);
}

.theme-icon {
  font-size: 32px;
  line-height: 1;
}

.theme-name {
  font-size: 13px;
  font-weight: 500;
  color: var(--text);
}

@media (max-width: 768px) {
  .theme-grid {
    grid-template-columns: repeat(3, 1fr);
    gap: 8px;
  }
  
  .theme-option {
    padding: 12px 8px;
  }
  
  .theme-icon {
    font-size: 24px;
  }
  
  .theme-name {
    font-size: 12px;
  }
}
</style>
