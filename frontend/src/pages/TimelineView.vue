<template>
  <div class="card">
    <h3>时间线</h3>
    <div class="row mt-2" style="gap:8px; align-items: center;">
      <input type="date" v-model="start" class="input" style="max-width:180px;">
      <span style="opacity:.7">—</span>
      <input type="date" v-model="end" class="input" style="max-width:180px;">
      <input v-model="q" class="input" placeholder="关键词（可选）" style="max-width:240px;">
      <select v-model="types" class="select" style="max-width:180px;">
        <option value="both">笔记 + 提醒</option>
        <option value="note">仅笔记</option>
        <option value="reminder">仅提醒</option>
      </select>
      <button class="btn" @click="load">刷新</button>
    </div>
  </div>

  <div class="card mt-3">
    <div v-if="groups.length===0" class="muted">暂无数据</div>
    <!-- 时间线可视化 -->
    <div v-else class="timeline-container">
      <div class="timeline-line"></div>
      <div v-for="g in groups" :key="g.date" class="timeline-group">
        <div class="timeline-date">
          <div class="date-marker"></div>
          <div class="date-label">
            <h4>{{ g.date }}</h4>
            <small class="muted">{{ g.items.length }} 条</small>
          </div>
        </div>
        <div class="timeline-events">
          <div
            v-for="it in g.items"
            :key="it.key"
            class="timeline-event"
            :class="`event-${it.type}`"
            @click="handleEventClick(it)"
          >
            <div class="event-dot"></div>
            <div class="event-content">
              <div class="event-header">
                <span :class="`event-type type-${it.type}`">
                  {{ it.type === 'reminder' ? '提醒' : '笔记' }}
                </span>
                <small class="event-time">{{ formatEventTime(it.when) }}</small>
              </div>
              <div class="event-title">
                <template v-if="it.type==='reminder'">{{ it.title }}</template>
                <template v-else>#{{ it.id }} · {{ it.title || '（无标题）' }}</template>
              </div>
              <div v-if="it.type==='note' && it.snippet" class="event-snippet">{{ it.snippet }}</div>
              <div v-if="it.url" class="event-link">
                <a :href="it.url" target="_blank">原链接</a>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import api from '../api/api'

const router = useRouter()

const start = ref('')
const end = ref('')
const q = ref('')
const types = ref('both')
const items = ref([])

// yyyy-mm-dd（本地时区）
function dateInputValue(d = new Date()) {
  const y = d.getFullYear()
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const da = String(d.getDate()).padStart(2, '0')
  return `${y}-${m}-${da}`
}

// 将 <input type=date> 的值转换为 RFC3339；endOfDay=true 则取当天 23:59:59.999
function toRFC3339(dateStr, endOfDay = false) {
  if (!dateStr || typeof dateStr !== 'string') return null
  const m = dateStr.match(/^(\d{4})-(\d{2})-(\d{2})$/)
  if (!m) return null
  const y = parseInt(m[1], 10), mo = parseInt(m[2], 10), d = parseInt(m[3], 10)
  const dt = new Date(Date.UTC(y, mo - 1, d, endOfDay ? 23 : 0, endOfDay ? 59 : 0, endOfDay ? 59 : 0, endOfDay ? 999 : 0))
  return isNaN(dt.getTime()) ? null : dt.toISOString()
}

function toLocal(iso) {
  try { return new Date(iso).toLocaleString() } catch { return iso }
}

function formatEventTime(iso) {
  try {
    const date = new Date(iso)
    const now = new Date()
    const diff = now - date
    const days = Math.floor(diff / (1000 * 60 * 60 * 24))
    
    if (days === 0) {
      return date.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
    } else if (days === 1) {
      return '昨天 ' + date.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
    } else if (days < 7) {
      return `${days}天前`
    } else {
      return date.toLocaleString('zh-CN', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' })
    }
  } catch {
    return iso
  }
}

function handleEventClick(it) {
  if (it.type === 'note') {
    router.push(`/notes/${it.id}`)
  } else if (it.type === 'reminder') {
    router.push('/reminders')
  }
}

// 构造查询串（注意：后端参数名是 types，值为 "note" / "reminder"；both 时不传）
const qs = computed(() => {
  const parts = []
  const sISO = toRFC3339(start.value, false)
  const eISO = toRFC3339(end.value, true)
  if (sISO) parts.push(`start=${encodeURIComponent(sISO)}`)
  if (eISO) parts.push(`end=${encodeURIComponent(eISO)}`)
  if (q.value && q.value.trim()) parts.push(`q=${encodeURIComponent(q.value.trim())}`)
  if (types.value && types.value !== 'both') parts.push(`types=${encodeURIComponent(types.value)}`)
  return parts.length ? ('?' + parts.join('&')) : ''
})

async function load() {
  // api.timeline 返回 { items, range }
  items.value = await api.timeline(qs.value)
}

const groups = computed(() => {
  const arr = []
  const byDate = new Map()
  const list = (items.value?.items) || (items.value?.data?.items) || []

  for (const it of list) {
    const d = new Date(it.when)
    if (isNaN(d.getTime())) continue
    const date = dateInputValue(d) // yyyy-mm-dd
    if (!byDate.has(date)) byDate.set(date, [])
    byDate.get(date).push({
      key: `${it.type}:${it.id}:${it.when}`,
      ...it,
    })
  }

  for (const [date, arrItems] of byDate.entries()) {
    arrItems.sort((a, b) => new Date(b.when) - new Date(a.when))
    arr.push({ date, items: arrItems })
  }

  // 日期分组倒序（近→远）
  arr.sort((a, b) => b.date.localeCompare(a.date))
  return arr
})

onMounted(() => {
  const now = new Date()
  const startD = new Date(now); startD.setDate(startD.getDate() - 7)
  const endD = new Date(now); endD.setDate(endD.getDate() + 7)
  start.value = dateInputValue(startD)
  end.value = dateInputValue(endD)
  load()
})
</script>

<style scoped>
.tag { display:inline-block; background:#ffc857; color:#111; padding:2px 6px; border-radius:6px; font-size:12px; }
.tag.alt { background:#47d18c; color:#0b0d12; }
.muted { color: var(--muted); }

/* 时间线可视化样式 */
.timeline-container {
  position: relative;
  padding-left: 40px;
}

.timeline-line {
  position: absolute;
  left: 15px;
  top: 0;
  bottom: 0;
  width: 2px;
  background: linear-gradient(to bottom, #6aa1ff, #47d18c);
  border-radius: 1px;
}

.timeline-group {
  position: relative;
  margin-bottom: 32px;
}

.timeline-date {
  display: flex;
  align-items: center;
  margin-bottom: 16px;
}

.date-marker {
  position: absolute;
  left: -25px;
  width: 12px;
  height: 12px;
  border-radius: 50%;
  background: #6aa1ff;
  border: 2px solid #fff;
  box-shadow: 0 0 0 2px #6aa1ff;
  z-index: 2;
}

.date-label {
  display: flex;
  align-items: baseline;
  gap: 8px;
}

.date-label h4 {
  margin: 0;
  font-size: 18px;
  font-weight: 600;
}

.timeline-events {
  margin-left: 20px;
}

.timeline-event {
  position: relative;
  margin-bottom: 16px;
  padding: 12px;
  background: var(--card-bg, #fff);
  border: 1px solid var(--border, #eee);
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.2s;
}

.timeline-event:hover {
  background: var(--hover-bg, #f5f5f5);
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  transform: translateX(4px);
}

.event-dot {
  position: absolute;
  left: -28px;
  top: 16px;
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: #47d18c;
  border: 2px solid #fff;
  box-shadow: 0 0 0 2px #47d18c;
}

.event-reminder .event-dot {
  background: #ffc857;
  box-shadow: 0 0 0 2px #ffc857;
}

.event-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 6px;
}

.event-type {
  display: inline-block;
  padding: 2px 8px;
  border-radius: 4px;
  font-size: 12px;
  font-weight: 500;
}

.type-note {
  background: #47d18c;
  color: #0b0d12;
}

.type-reminder {
  background: #ffc857;
  color: #0b0d12;
}

.event-time {
  color: var(--muted, #888);
  font-size: 12px;
}

.event-title {
  font-size: 15px;
  font-weight: 600;
  margin-bottom: 4px;
  line-height: 1.4;
}

.event-snippet {
  font-size: 13px;
  color: var(--muted, #666);
  line-height: 1.5;
  margin-top: 6px;
}

.event-link {
  margin-top: 6px;
}

.event-link a {
  color: #6aa1ff;
  text-decoration: none;
  font-size: 12px;
}

.event-link a:hover {
  text-decoration: underline;
}
</style>
