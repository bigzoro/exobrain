<template>
  <div class="card">
    <h3>创建提醒</h3>
    <div class="row mt-3">
      <div style="flex: 1; position: relative;">
        <input 
          class="input" 
          v-model="form.when" 
          placeholder="时间：明天下午3点 或 2025-11-30 09:00" 
          @blur="parseNaturalTime"
          @keyup.enter="parseNaturalTime"
        />
        <div v-if="timeParseResult" class="time-parse-hint">
          {{ timeParseResult.when_display }}
          <button class="btn-link" @click="applyParsedTime">使用</button>
        </div>
      </div>
      <input class="input" v-model="form.text" placeholder="提醒内容" />
      <input class="input" v-model.number="form.note_id" placeholder="关联 Note ID（可选）" />
      <select class="select" v-model="form.channel">
        <option value="app">App</option>
        <option value="email">Email</option>
      </select>
      <button class="btn" @click="create">提交</button>
    </div>
    <div class="row mt-2" style="gap: 8px; flex-wrap: wrap;">
      <label style="display: flex; align-items: center; gap: 4px;">
        <input type="checkbox" v-model="form.repeatEnabled" />
        <span>重复提醒</span>
      </label>
      <select v-if="form.repeatEnabled" class="select" v-model="form.repeatRule" style="width: auto;">
        <option value="">不重复</option>
        <option value="daily">每天</option>
        <option value="weekly">每周</option>
        <option value="monthly">每月</option>
        <option value="yearly">每年</option>
      </select>
      <input 
        v-if="form.repeatEnabled && form.repeatRule === 'daily'" 
        class="input" 
        type="number" 
        v-model.number="form.repeatInterval" 
        placeholder="每N天（默认1）"
        style="width: 120px;"
        min="1"
      />
      <input 
        v-if="form.repeatEnabled && form.repeatRule === 'weekly'" 
        class="input" 
        type="number" 
        v-model.number="form.repeatInterval" 
        placeholder="每N周（默认1）"
        style="width: 120px;"
        min="1"
      />
      <input 
        v-if="form.repeatEnabled && form.repeatRule === 'monthly'" 
        class="input" 
        type="number" 
        v-model.number="form.repeatInterval" 
        placeholder="每N月（默认1）"
        style="width: 120px;"
        min="1"
      />
      <input 
        v-if="form.repeatEnabled && form.repeatRule === 'yearly'" 
        class="input" 
        type="number" 
        v-model.number="form.repeatInterval" 
        placeholder="每N年（默认1）"
        style="width: 120px;"
        min="1"
      />
      <input 
        v-if="form.repeatEnabled" 
        class="input" 
        type="datetime-local" 
        v-model="form.repeatUntil" 
        placeholder="重复截止时间（可选）"
        style="width: 200px;"
      />
      <input 
        class="input" 
        type="number" 
        v-model.number="form.advanceMinutes" 
        placeholder="提前通知（分钟，0=不提前）"
        style="width: 150px;"
        min="0"
      />
    </div>
  </div>

  <div class="card mt-3">
    <h3>即将到来的提醒</h3>
    <table class="table mt-2">
      <thead>
      <tr><th>时间</th><th>内容</th><th>渠道</th><th>状态</th><th>重复</th><th>操作</th></tr>
      </thead>
      <tbody>
      <tr v-for="it in items" :key="it.id">
        <!-- 兼容后端字段：优先 when，旧数据用 when_at -->
        <td data-label="时间">{{ fmtDT(it.when ?? it.when_at) }}</td>
        <td data-label="内容">{{ it.text }}</td>
        <td data-label="渠道">{{ it.channel }}</td>
        <td data-label="状态"><span class="badge">{{ it.status }}</span></td>
        <td data-label="重复">
          <span v-if="it.repeat_rule" class="badge" style="background: #4CAF50; color: white;">
            🔁 {{ getRepeatLabel(it.repeat_rule) }}
          </span>
          <span v-else class="muted">—</span>
          <div v-if="it.next_occurrence" class="muted" style="font-size: 11px; margin-top: 2px;">
            下次：{{ fmtDT(it.next_occurrence) }}
          </div>
        </td>
        <td data-label="操作">
          <div class="row" style="gap: 4px;">
            <button 
              v-if="it.status === 'pending'"
              class="btn btn-ghost" 
              style="padding: 2px 6px; font-size: 11px;"
              @click="handleDone(it.id)"
              title="标记完成"
            >
              ✓
            </button>
            <button 
              class="btn btn-ghost" 
              style="padding: 2px 6px; font-size: 11px;"
              @click="handleEdit(it)"
              title="编辑提醒"
            >
              ✏️
            </button>
            <button 
              class="btn btn-ghost" 
              style="padding: 2px 6px; font-size: 11px;"
              @click="handleDelete(it.id)"
              title="删除提醒"
            >
              🗑️
            </button>
          </div>
        </td>
      </tr>
      </tbody>
    </table>
  </div>

  <!-- 编辑提醒对话框 -->
  <div v-if="editingReminder" class="edit-dialog-overlay" @click.self="cancelEdit">
    <div class="edit-dialog">
      <h3>编辑提醒</h3>
      <div class="mt-2">
        <input 
          v-model="editForm.when" 
          class="input" 
          placeholder="时间：2025-11-30 09:00 或 RFC3339"
          style="width: 100%; margin-bottom: 8px;"
        />
        <input 
          v-model="editForm.text" 
          class="input" 
          placeholder="提醒内容（必填）"
          style="width: 100%; margin-bottom: 8px;"
        />
        <select 
          v-model="editForm.channel" 
          class="select"
          style="width: 100%; margin-bottom: 8px;"
        >
          <option value="app">App</option>
          <option value="email">Email</option>
        </select>
        <select 
          v-model="editForm.status" 
          class="select"
          style="width: 100%; margin-bottom: 8px;"
        >
          <option value="pending">待办</option>
          <option value="done">已完成</option>
          <option value="canceled">已取消</option>
        </select>
        <div class="row mt-2" style="gap: 8px; flex-wrap: wrap; align-items: center;">
          <label style="display: flex; align-items: center; gap: 4px;">
            <input type="checkbox" v-model="editForm.repeatEnabled" />
            <span>重复提醒</span>
          </label>
          <select v-if="editForm.repeatEnabled" class="select" v-model="editForm.repeatRule" style="width: auto;">
            <option value="">不重复</option>
            <option value="daily">每天</option>
            <option value="weekly">每周</option>
            <option value="monthly">每月</option>
            <option value="yearly">每年</option>
          </select>
          <input 
            v-if="editForm.repeatEnabled && editForm.repeatRule" 
            class="input" 
            type="number" 
            v-model.number="editForm.repeatInterval" 
            placeholder="间隔"
            style="width: 100px;"
            min="1"
          />
          <input 
            v-if="editForm.repeatEnabled" 
            class="input" 
            type="datetime-local" 
            v-model="editForm.repeatUntil" 
            placeholder="重复截止时间（可选）"
            style="width: 200px;"
          />
        </div>
      </div>
      <div class="row mt-3" style="justify-content: flex-end; gap: 8px;">
        <button class="btn btn-ghost" @click="cancelEdit">取消</button>
        <button class="btn" @click="saveEdit" :disabled="!editForm.text">保存</button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
// 兼容你的 api 导出方式（默认导出或命名导出）
import apiDefault, { api as apiNamed } from '../api/api'
const api = apiDefault || apiNamed

const form = ref({ 
  when: '', 
  text: '', 
  note_id: undefined, 
  channel: 'app',
  repeatEnabled: false,
  repeatRule: '',
  repeatInterval: 1,
  repeatUntil: '',
  advanceMinutes: 0
})
const items = ref([])
const timeParseResult = ref(null)
const editingReminder = ref(null)
const editForm = ref({
  when: '',
  text: '',
  channel: 'app',
  status: 'pending',
  repeatEnabled: false,
  repeatRule: '',
  repeatInterval: 1,
  repeatUntil: ''
})

/** 把“YYYY-MM-DD HH:mm”转为本地 RFC3339（带时区），若入参本就为 RFC3339 直接返回 */
function toRFC3339Local(s) {
  if (!s) return s
  if (/[Tt]/.test(s)) return s.trim() // 已是 ISO/RFC 字符串
  const m = s.trim().match(/^(\d{4})-(\d{2})-(\d{2})[ T](\d{2}):(\d{2})(?::(\d{2}))?$/)
  if (!m) return s
  const [ , Y, M, D, h, min, sec ] = m
  const d = new Date(Number(Y), Number(M) - 1, Number(D), Number(h), Number(min), Number(sec || 0))
  const tzMin = -d.getTimezoneOffset()
  const sign = tzMin >= 0 ? '+' : '-'
  const tzH = String(Math.floor(Math.abs(tzMin) / 60)).padStart(2, '0')
  const tzM = String(Math.abs(tzMin) % 60).padStart(2, '0')
  const mm = String(d.getMonth() + 1).padStart(2, '0')
  const dd = String(d.getDate()).padStart(2, '0')
  const hh = String(d.getHours()).padStart(2, '0')
  const mi = String(d.getMinutes()).padStart(2, '0')
  const ss = String(d.getSeconds()).padStart(2, '0')
  return `${d.getFullYear()}-${mm}-${dd}T${hh}:${mi}:${ss}${sign}${tzH}:${tzM}`
}

/** 稳健解析 RFC3339/ISO；必要时移除时区冒号再试；失败则回退原字符串的简化版 */
function fmtDT(iso) {
  if (!iso) return '—'
  let d = new Date(iso)
  if (isNaN(d.getTime())) {
    const fixed = String(iso).replace(/([+-]\d{2}):?(\d{2})$/, '$1$2') // +08:00 -> +0800
    d = new Date(fixed)
    if (isNaN(d.getTime())) {
      return String(iso).replace('T', ' ').replace(/Z$/, '').replace(/\.\d+([+-].*)$/, '$1')
    }
  }
  const y = d.getFullYear()
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  const hh = String(d.getHours()).padStart(2, '0')
  const mm = String(d.getMinutes()).padStart(2, '0')
  return `${y}-${m}-${day} ${hh}:${mm}`
}

function getRepeatLabel(rule) {
  const labels = {
    daily: '每天',
    weekly: '每周',
    monthly: '每月',
    yearly: '每年'
  }
  return labels[rule] || rule
}

// 解析自然语言时间
async function parseNaturalTime() {
  if (!form.value.when || form.value.when.trim() === '') {
    timeParseResult.value = null
    return
  }
  
  // 如果已经是标准格式，不解析
  if (/^\d{4}-\d{2}-\d{2}/.test(form.value.when.trim())) {
    timeParseResult.value = null
    return
  }
  
  try {
    const result = await api.parseNaturalTime(form.value.when.trim())
    if (result.found) {
      timeParseResult.value = result
    } else {
      timeParseResult.value = null
    }
  } catch (err) {
    timeParseResult.value = null
  }
}

function applyParsedTime() {
  if (timeParseResult.value && timeParseResult.value.when) {
    form.value.when = timeParseResult.value.when
    if (timeParseResult.value.content && !form.value.text) {
      form.value.text = timeParseResult.value.content
    }
    timeParseResult.value = null
  }
}

async function create() {
  const payload = {
    when: toRFC3339Local(form.value.when),
    text: form.value.text,
    note_id: form.value.note_id || undefined,
    channel: form.value.channel,
    advance_minutes: form.value.advanceMinutes || 0
  }
  
  // 如果启用了重复提醒
  if (form.value.repeatEnabled && form.value.repeatRule) {
    payload.repeat_rule = form.value.repeatRule
    payload.repeat_config = {
      interval: form.value.repeatInterval || 1
    }
    if (form.value.repeatUntil) {
      // 将datetime-local格式转换为RFC3339
      const untilDate = new Date(form.value.repeatUntil)
      payload.repeat_until = untilDate.toISOString()
    }
  }
  
  await api.createReminder(payload)
  form.value = { 
    when: '', 
    text: '', 
    note_id: undefined, 
    channel: 'app',
    repeatEnabled: false,
    repeatRule: '',
    repeatInterval: 1,
    repeatUntil: '',
    advanceMinutes: 0
  }
  await load()
}

async function load() {
  const list = await api.listReminders()
  // 如果需要按时间排序（最近在前/后），开启下面一行：
  // list.sort((a,b) => (new Date(a.when ?? a.when_at)) - (new Date(b.when ?? b.when_at)))
  items.value = list
}

async function handleDone(id) {
  try {
    await fetch('/api/reminders/' + id + '/done', { method: 'POST' })
    await load()
  } catch (err) {
    alert('操作失败: ' + err.message)
  }
}

function handleEdit(reminder) {
  editingReminder.value = reminder
  // 格式化时间显示
  const whenTime = reminder.when || reminder.when_at
  if (whenTime) {
    const d = new Date(whenTime)
    const year = d.getFullYear()
    const month = String(d.getMonth() + 1).padStart(2, '0')
    const day = String(d.getDate()).padStart(2, '0')
    const hours = String(d.getHours()).padStart(2, '0')
    const minutes = String(d.getMinutes()).padStart(2, '0')
    editForm.value.when = `${year}-${month}-${day} ${hours}:${minutes}`
  } else {
    editForm.value.when = ''
  }
  editForm.value.text = reminder.text || ''
  editForm.value.channel = reminder.channel || 'app'
  editForm.value.status = reminder.status || 'pending'
  
  // 设置重复提醒信息
  editForm.value.repeatEnabled = !!reminder.repeat_rule
  editForm.value.repeatRule = reminder.repeat_rule || ''
  if (reminder.repeat_config) {
    try {
      const config = typeof reminder.repeat_config === 'string' 
        ? JSON.parse(reminder.repeat_config) 
        : reminder.repeat_config
      editForm.value.repeatInterval = config.interval || 1
    } catch (e) {
      editForm.value.repeatInterval = 1
    }
  } else {
    editForm.value.repeatInterval = 1
  }
  if (reminder.repeat_until) {
    const d = new Date(reminder.repeat_until)
    const year = d.getFullYear()
    const month = String(d.getMonth() + 1).padStart(2, '0')
    const day = String(d.getDate()).padStart(2, '0')
    const hours = String(d.getHours()).padStart(2, '0')
    const minutes = String(d.getMinutes()).padStart(2, '0')
    editForm.value.repeatUntil = `${year}-${month}-${day}T${hours}:${minutes}`
  } else {
    editForm.value.repeatUntil = ''
  }
}

function cancelEdit() {
  editingReminder.value = null
  editForm.value = { 
    when: '', 
    text: '', 
    channel: 'app', 
    status: 'pending',
    repeatEnabled: false,
    repeatRule: '',
    repeatInterval: 1,
    repeatUntil: ''
  }
}

async function saveEdit() {
  if (!editForm.value.text) {
    alert('提醒内容不能为空')
    return
  }
  
  try {
    const payload = {
      text: editForm.value.text,
      channel: editForm.value.channel,
      status: editForm.value.status
    }
    
    // 如果时间有更新，添加到payload
    if (editForm.value.when) {
      payload.when = toRFC3339Local(editForm.value.when)
    }
    
    // 如果启用了重复提醒
    if (editForm.value.repeatEnabled && editForm.value.repeatRule) {
      payload.repeat_rule = editForm.value.repeatRule
      payload.repeat_config = {
        interval: editForm.value.repeatInterval || 1
      }
      if (editForm.value.repeatUntil) {
        const untilDate = new Date(editForm.value.repeatUntil)
        payload.repeat_until = untilDate.toISOString()
      }
    } else if (!editForm.value.repeatEnabled) {
      // 如果取消重复，清空重复规则
      payload.repeat_rule = ''
      payload.repeat_config = null
      payload.repeat_until = null
    }
    
    await api.updateReminder(editingReminder.value.id, payload)
    editingReminder.value = null
    await load()
  } catch (err) {
    alert('更新失败: ' + err.message)
  }
}

async function handleDelete(id) {
  if (!confirm('确定要删除这条提醒吗？此操作不可恢复。')) {
    return
  }
  
  try {
    await api.deleteReminder(id)
    await load()
  } catch (err) {
    alert('删除失败: ' + err.message)
  }
}

onMounted(load)
</script>

<style scoped>
.edit-dialog-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}

.edit-dialog {
  background: white;
  padding: 24px;
  border-radius: 12px;
  max-width: 500px;
  width: 90%;
  max-height: 80vh;
  overflow-y: auto;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.3);
}

.edit-dialog h3 {
  margin: 0 0 16px 0;
}

.input, .select {
  padding: 8px 12px;
  border: 1px solid #ddd;
  border-radius: 6px;
  font-size: 14px;
  width: 100%;
}

.select {
  background-color: white;
  cursor: pointer;
}

.time-parse-hint {
  position: absolute;
  top: 100%;
  left: 0;
  right: 0;
  margin-top: 4px;
  padding: 8px 12px;
  background: var(--card-2, #0f1420);
  border: 1px solid var(--border);
  border-radius: var(--r-sm);
  font-size: 14px;
  color: var(--text);
  display: flex;
  align-items: center;
  justify-content: space-between;
  z-index: 10;
}

.btn-link {
  background: none;
  border: none;
  color: var(--primary);
  cursor: pointer;
  text-decoration: underline;
  padding: 0;
  margin-left: 8px;
}

.btn-link:hover {
  opacity: 0.8;
}
</style>
