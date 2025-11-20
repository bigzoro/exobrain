<template>
  <div class="image-recognize-page">
    <div class="card">
      <h3>图片识别</h3>
      <p class="muted">上传图片进行OCR识别，自动创建笔记。支持单张或多张图片，可识别普通图片和聊天截图。</p>

      <!-- 模式选择 -->
      <div class="mode-selector mt-3">
        <label class="radio-label">
          <input type="radio" v-model="mode" value="auto" />
          <span>自动识别</span>
        </label>
        <label class="radio-label">
          <input type="radio" v-model="mode" value="ocr" />
          <span>普通图片</span>
        </label>
        <label class="radio-label">
          <input type="radio" v-model="mode" value="chatshot" />
          <span>聊天截图</span>
        </label>
      </div>

      <!-- 聊天截图模式：联系人信息 -->
      <div v-if="mode === 'chatshot'" class="chatshot-fields mt-3">
        <div class="form-group">
          <label>联系人姓名 <span class="required">*</span></label>
          <input 
            v-model="person" 
            class="input" 
            placeholder="输入联系人姓名或昵称"
            @input="searchPerson"
          />
          <div v-if="personSuggestions.length > 0" class="suggestions">
            <div 
              v-for="p in personSuggestions" 
              :key="p.id"
              class="suggestion-item"
              @click="selectPerson(p.name)"
            >
              {{ p.name }}
            </div>
          </div>
        </div>
        <div class="form-group">
          <label>平台（可选）</label>
          <select v-model="platform" class="select">
            <option value="">选择平台</option>
            <option value="wechat">微信</option>
            <option value="qq">QQ</option>
            <option value="telegram">Telegram</option>
            <option value="whatsapp">WhatsApp</option>
            <option value="sms">短信</option>
            <option value="other">其他</option>
          </select>
        </div>
        <div class="form-group">
          <label>作者（可选）</label>
          <input 
            v-model="author" 
            class="input" 
            placeholder="自己或备注名称"
          />
        </div>
      </div>

      <!-- 文件上传 -->
      <div class="upload-section mt-3">
        <div class="file-input-wrapper">
          <input 
            ref="fileInput" 
            type="file" 
            accept="image/*" 
            multiple 
            @change="onFileSelect"
            class="file-input"
          />
          <div class="file-input-display" @click="$refs.fileInput.click()">
            <span v-if="files.length === 0" class="file-input-placeholder">
              点击选择图片或拖拽图片到此处
            </span>
            <div v-else class="file-list">
              <div v-for="(file, idx) in files" :key="idx" class="file-item">
                <span class="file-name">{{ file.name }}</span>
                <span class="file-size">({{ formatFileSize(file.size) }})</span>
                <button class="btn-small btn-danger" @click.stop="removeFile(idx)">移除</button>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 操作按钮 -->
      <div class="actions mt-3">
        <button 
          class="btn btn-primary" 
          :disabled="!canUpload || busy" 
          @click="upload"
        >
          <span v-if="busy">识别中...</span>
          <span v-else>开始识别</span>
        </button>
        <button 
          class="btn" 
          :disabled="busy" 
          @click="reset"
        >
          重置
        </button>
      </div>

      <!-- 提示信息 -->
      <div class="tips mt-2">
        <small class="muted">
          • 支持格式：JPG、PNG、WebP<br/>
          • 自动识别图片类型并创建笔记<br/>
          • 聊天截图会自动关联到联系人<br/>
          • 自动提取提醒、生日等信息
        </small>
      </div>
    </div>

    <!-- 识别结果 -->
    <div v-if="result && result.notes.length > 0" class="card mt-3">
      <h3>识别结果</h3>
      <div v-if="result.person_id" class="mb-2">
        <span class="muted">已关联联系人：</span>
        <RouterLink :to="`/people/${result.person_id}`" class="link">
          查看联系人详情
        </RouterLink>
      </div>
      <div class="notes-list">
        <div v-for="note in result.notes" :key="note.id" class="note-item">
          <div class="note-header">
            <span class="note-id">#{{ note.id }}</span>
            <span class="note-source badge" :class="note.source">{{ getSourceLabel(note.source) }}</span>
            <RouterLink :to="`/notes/${note.id}`" class="link">查看笔记</RouterLink>
          </div>
          <div class="note-title">{{ note.title }}</div>
          <div class="note-preview">{{ note.text.substring(0, 200) }}{{ note.text.length > 200 ? '...' : '' }}</div>
          <div class="note-time muted">{{ formatTime(note.created_at) }}</div>
        </div>
      </div>
    </div>

    <!-- 错误提示 -->
    <div v-if="error" class="card mt-3 error-card">
      <div class="error-message">{{ error }}</div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
import { RouterLink } from 'vue-router'
import { api } from '../api/api'

const mode = ref('auto')
const person = ref('')
const platform = ref('')
const author = ref('')
const files = ref([])
const busy = ref(false)
const result = ref(null)
const error = ref(null)
const fileInput = ref(null)
const personSuggestions = ref([])

const canUpload = computed(() => {
  if (files.value.length === 0) return false
  if (mode.value === 'chatshot' && !person.value.trim()) return false
  return true
})

function onFileSelect(e) {
  files.value = Array.from(e.target.files || [])
  error.value = null
}

function removeFile(index) {
  files.value.splice(index, 1)
  if (fileInput.value) {
    // 重新设置文件输入的值
    fileInput.value.value = ''
    const dt = new DataTransfer()
    files.value.forEach(file => dt.items.add(file))
    fileInput.value.files = dt.files
  }
}

async function searchPerson() {
  if (!person.value.trim()) {
    personSuggestions.value = []
    return
  }
  try {
    const people = await api.peopleSearch(`?q=${encodeURIComponent(person.value)}`)
    personSuggestions.value = people.slice(0, 5)
  } catch (e) {
    // 忽略搜索错误
    personSuggestions.value = []
  }
}

function selectPerson(name) {
  person.value = name
  personSuggestions.value = []
}

async function upload() {
  if (!canUpload.value) return

  error.value = null
  busy.value = true
  result.value = null

  try {
    const formData = new FormData()
    
    // 添加文件
    files.value.forEach(file => {
      formData.append('files', file, file.name)
    })
    
    // 添加元数据
    if (mode.value) formData.append('mode', mode.value)
    if (person.value) formData.append('person', person.value)
    if (platform.value) formData.append('platform', platform.value)
    if (author.value) formData.append('author', author.value)

    const res = await api.imageRecognize(formData)
    result.value = res

    // 成功后清空文件（但保留其他设置）
    files.value = []
    if (fileInput.value) fileInput.value.value = ''
    
    // 如果是聊天截图模式，保留联系人信息以便继续上传
    if (mode.value !== 'chatshot') {
      reset()
    }
  } catch (e) {
    error.value = e.message || '识别失败，请重试'
    console.error('Image recognize error:', e)
  } finally {
    busy.value = false
  }
}

function reset() {
  mode.value = 'auto'
  person.value = ''
  platform.value = ''
  author.value = ''
  files.value = []
  result.value = null
  error.value = null
  personSuggestions.value = []
  if (fileInput.value) fileInput.value.value = ''
}

function formatFileSize(bytes) {
  if (bytes < 1024) return bytes + ' B'
  if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB'
  return (bytes / (1024 * 1024)).toFixed(1) + ' MB'
}

function formatTime(timeStr) {
  const date = new Date(timeStr)
  return date.toLocaleString('zh-CN')
}

function getSourceLabel(source) {
  const labels = {
    'ocr': '普通图片',
    'chatshot': '聊天截图',
  }
  return labels[source] || source
}
</script>

<style scoped>
.image-recognize-page {
  max-width: 800px;
}

.mode-selector {
  display: flex;
  gap: 16px;
  flex-wrap: wrap;
}

.radio-label {
  display: flex;
  align-items: center;
  gap: 6px;
  cursor: pointer;
}

.radio-label input[type="radio"] {
  cursor: pointer;
}

.form-group {
  margin-bottom: 12px;
}

.form-group label {
  display: block;
  margin-bottom: 4px;
  font-size: 14px;
  font-weight: 500;
}

.required {
  color: var(--danger);
}

.suggestions {
  margin-top: 4px;
  border: 1px solid var(--border);
  border-radius: 4px;
  background: var(--bg);
  max-height: 200px;
  overflow-y: auto;
}

.suggestion-item {
  padding: 8px 12px;
  cursor: pointer;
  transition: background 0.2s;
}

.suggestion-item:hover {
  background: var(--hover);
}

.file-input-wrapper {
  position: relative;
}

.file-input {
  position: absolute;
  opacity: 0;
  width: 0;
  height: 0;
}

.file-input-display {
  border: 2px dashed var(--border);
  border-radius: 8px;
  padding: 24px;
  text-align: center;
  cursor: pointer;
  transition: all 0.2s;
  background: var(--bg);
}

.file-input-display:hover {
  border-color: var(--primary);
  background: var(--hover);
}

.file-input-placeholder {
  color: var(--muted);
}

.file-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.file-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px;
  background: var(--hover);
  border-radius: 4px;
}

.file-name {
  flex: 1;
  font-weight: 500;
}

.file-size {
  color: var(--muted);
  font-size: 12px;
}

.btn-small {
  padding: 4px 8px;
  font-size: 12px;
}

.actions {
  display: flex;
  gap: 8px;
}

.tips {
  padding: 12px;
  background: var(--hover);
  border-radius: 4px;
}

.notes-list {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.note-item {
  padding: 16px;
  background: var(--hover);
  border-radius: 8px;
  border-left: 3px solid var(--primary);
}

.note-header {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
}

.note-id {
  font-weight: 600;
  color: var(--primary);
}

.badge {
  padding: 2px 8px;
  border-radius: 12px;
  font-size: 12px;
  font-weight: 500;
}

.badge.ocr {
  background: var(--primary);
  color: white;
}

.badge.chatshot {
  background: var(--success);
  color: white;
}

.note-title {
  font-weight: 600;
  margin-bottom: 8px;
  font-size: 16px;
}

.note-preview {
  color: var(--text);
  line-height: 1.6;
  margin-bottom: 8px;
  white-space: pre-wrap;
}

.note-time {
  font-size: 12px;
}

.error-card {
  border-left: 3px solid var(--danger);
}

.error-message {
  color: var(--danger);
  font-weight: 500;
}

.muted {
  color: var(--muted);
  font-size: 14px;
}
</style>

