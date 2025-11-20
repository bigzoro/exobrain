<template>
  <div class="voice-note-view">
    <div class="page-header">
      <h1>语音笔记</h1>
      <p class="subtitle">使用语音快速记录想法和笔记</p>
    </div>

    <div class="voice-note-container">
      <!-- 录音状态 -->
      <div v-if="isRecording" class="recording-status">
        <div class="recording-indicator">
          <span class="pulse"></span>
          <span class="status-text">正在录音...</span>
        </div>
        <div v-if="interimTranscript" class="interim-transcript">
          {{ interimTranscript }}
        </div>
        <div v-if="segments.length > 0" class="segments">
          <div v-for="(segment, index) in segments" :key="index" class="segment">
            {{ segment }}
          </div>
        </div>
      </div>

      <!-- 未录音状态 -->
      <div v-else class="idle-state">
        <div class="voice-note-content">
          <div v-if="content" class="content-preview">
            <h3>当前内容：</h3>
            <div class="content-text">{{ content }}</div>
          </div>
          <div v-else class="empty-state">
            <p>点击下方按钮开始语音笔记</p>
          </div>
        </div>
      </div>

      <!-- 控制按钮 -->
      <div class="voice-controls">
        <button
          v-if="!isRecording"
          class="btn primary large"
          @click="startRecording"
          :disabled="!speechSupported || microphonePermission === 'denied'"
        >
          <span class="icon">🎙️</span>
          <span>开始录音</span>
        </button>
        <button
          v-else
          class="btn danger large"
          @click="stopRecording"
        >
          <span class="icon">⏹️</span>
          <span>停止录音</span>
        </button>
        <button
          v-if="content && !isRecording"
          class="btn secondary"
          @click="saveNote"
          :disabled="saving"
        >
          <span v-if="saving">保存中...</span>
          <span v-else>保存笔记</span>
        </button>
        <button
          v-if="content && !isRecording"
          class="btn ghost"
          @click="clearContent"
        >
          清空
        </button>
      </div>

      <!-- 权限提示 -->
      <div v-if="microphonePermission === 'denied'" class="permission-warning">
        <p>⚠️ 需要麦克风权限才能使用语音笔记</p>
        <button class="btn small" @click="requestPermission">授权麦克风</button>
      </div>
    </div>

    <!-- 最近语音笔记 -->
    <div class="recent-notes">
      <h2>最近语音笔记</h2>
      <div v-if="recentNotes.length === 0" class="empty">
        暂无语音笔记
      </div>
      <div v-else class="notes-list">
        <div
          v-for="note in recentNotes"
          :key="note.id"
          class="note-item"
          @click="viewNote(note.id)"
        >
          <div class="note-title">{{ note.title }}</div>
          <div class="note-preview">{{ note.clean.substring(0, 100) }}...</div>
          <div class="note-time">{{ formatTime(note.created_at) }}</div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { useVoiceInteraction } from '../composables/useVoiceInteraction'
import { api } from '../api/api'

const router = useRouter()

const {
  voiceNoteState,
  speechSupported,
  microphonePermission,
  startVoiceNote,
  stopVoiceNote,
  requestPermission
} = useVoiceInteraction()

const isRecording = ref(false)
const content = ref('')
const segments = ref([])
const interimTranscript = ref('')
const saving = ref(false)
const recentNotes = ref([])

// 开始录音
async function startRecording() {
  try {
    isRecording.value = true
    content.value = ''
    segments.value = []
    interimTranscript.value = ''

    await startVoiceNote({
      autoSave: false, // 手动保存
      onNoteCreated: (note) => {
        console.log('笔记已创建:', note)
        loadRecentNotes()
      }
    })

    // 监听临时转写
    const handleInterim = (event) => {
      interimTranscript.value = event.detail.text
    }
    window.addEventListener('voice-interim', handleInterim)

    // 监听分段
    const interval = setInterval(() => {
      if (voiceNoteState.value.segments) {
        segments.value = [...voiceNoteState.value.segments]
        content.value = voiceNoteState.value.content
      }
    }, 500)

    // 存储清理函数
    const cleanup = () => {
      window.removeEventListener('voice-interim', handleInterim)
      clearInterval(interval)
    }
    
    // 在组件卸载时清理
    onUnmounted(cleanup)
  } catch (error) {
    console.error('启动录音失败:', error)
    alert('启动录音失败: ' + (error?.message || String(error)))
    isRecording.value = false
  }
}

// 停止录音
async function stopRecording() {
  isRecording.value = false
  interimTranscript.value = ''
  await stopVoiceNote(false) // 不自动保存
  
  // 更新内容
  content.value = voiceNoteState.value.content
  segments.value = [...voiceNoteState.value.segments]
}

// 保存笔记
async function saveNote() {
  if (!content.value.trim()) {
    alert('没有内容可保存')
    return
  }

  saving.value = true
  try {
    const note = await api.createNote({
      title: `语音笔记 ${new Date().toLocaleString()}`,
      raw: content.value.trim(),
      clean: content.value.trim()
    })
    
    alert('笔记已保存')
    content.value = ''
    segments.value = []
    loadRecentNotes()
    
    // 跳转到笔记详情
    router.push(`/notes`)
  } catch (error) {
    console.error('保存笔记失败:', error)
    alert('保存笔记失败: ' + (error?.message || String(error)))
  } finally {
    saving.value = false
  }
}

// 清空内容
function clearContent() {
  if (confirm('确定要清空当前内容吗？')) {
    content.value = ''
    segments.value = []
  }
}

// 加载最近笔记
async function loadRecentNotes() {
  try {
    const notes = await api.listNotes('?limit=10')
    // 过滤语音笔记（标题包含"语音笔记"）
    recentNotes.value = (notes || []).filter((n) => 
      n.title && n.title.includes('语音笔记')
    ).slice(0, 5)
  } catch (error) {
    console.error('加载笔记失败:', error)
  }
}

// 查看笔记
function viewNote(noteId) {
  router.push(`/notes`)
}

// 格式化时间
function formatTime(timeStr) {
  const date = new Date(timeStr)
  return date.toLocaleString('zh-CN')
}

let statusInterval = null

onMounted(() => {
  loadRecentNotes()
  
  // 监听语音笔记状态变化
  statusInterval = window.setInterval(() => {
    if (voiceNoteState.value.isRecording) {
      isRecording.value = true
      content.value = voiceNoteState.value.content
      segments.value = [...voiceNoteState.value.segments]
    } else {
      isRecording.value = false
    }
  }, 500)
})

onUnmounted(() => {
  if (statusInterval) {
    clearInterval(statusInterval)
  }
})
</script>

<style scoped>
.voice-note-view {
  max-width: 800px;
  margin: 0 auto;
  padding: 20px;
}

.page-header {
  margin-bottom: 24px;
}

.page-header h1 {
  font-size: 24px;
  font-weight: 600;
  margin-bottom: 8px;
}

.subtitle {
  color: var(--muted, #888);
  font-size: 14px;
}

.voice-note-container {
  background: var(--card, #fff);
  border: 1px solid var(--border, #ddd);
  border-radius: 12px;
  padding: 24px;
  margin-bottom: 24px;
}

.recording-status {
  margin-bottom: 20px;
}

.recording-indicator {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 16px;
}

.pulse {
  width: 12px;
  height: 12px;
  border-radius: 50%;
  background: var(--danger, #ff4444);
  animation: pulse 1.5s ease-in-out infinite;
}

.status-text {
  font-size: 16px;
  font-weight: 500;
  color: var(--danger, #ff4444);
}

.interim-transcript {
  padding: 12px;
  background: var(--card-2, #f5f5f5);
  border-radius: 8px;
  margin-bottom: 12px;
  color: var(--muted, #888);
  font-style: italic;
}

.segments {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.segment {
  padding: 8px 12px;
  background: var(--card-2, #f5f5f5);
  border-radius: 6px;
  border-left: 3px solid var(--primary, #007bff);
}

.idle-state {
  min-height: 200px;
}

.content-preview {
  margin-bottom: 20px;
}

.content-preview h3 {
  font-size: 16px;
  margin-bottom: 12px;
}

.content-text {
  padding: 16px;
  background: var(--card-2, #f5f5f5);
  border-radius: 8px;
  white-space: pre-wrap;
  line-height: 1.6;
}

.empty-state {
  text-align: center;
  padding: 60px 20px;
  color: var(--muted, #888);
}

.voice-controls {
  display: flex;
  gap: 12px;
  justify-content: center;
  flex-wrap: wrap;
}

.btn {
  padding: 12px 24px;
  border: none;
  border-radius: 8px;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.2s;
  display: flex;
  align-items: center;
  gap: 8px;
}

.btn.primary {
  background: var(--primary, #007bff);
  color: white;
}

.btn.primary:hover:not(:disabled) {
  background: var(--primary-dark, #0056b3);
}

.btn.danger {
  background: var(--danger, #ff4444);
  color: white;
}

.btn.danger:hover {
  background: var(--danger-dark, #cc0000);
}

.btn.secondary {
  background: var(--card-2, #f5f5f5);
  color: var(--text, #333);
  border: 1px solid var(--border, #ddd);
}

.btn.ghost {
  background: transparent;
  color: var(--text, #333);
  border: 1px solid var(--border, #ddd);
}

.btn.large {
  padding: 16px 32px;
  font-size: 16px;
}

.btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.icon {
  font-size: 18px;
}

.permission-warning {
  margin-top: 20px;
  padding: 16px;
  background: var(--warning-bg, #fff3cd);
  border: 1px solid var(--warning, #ffaa00);
  border-radius: 8px;
  text-align: center;
}

.permission-warning p {
  margin-bottom: 12px;
  color: var(--warning-text, #856404);
}

.recent-notes {
  background: var(--card, #fff);
  border: 1px solid var(--border, #ddd);
  border-radius: 12px;
  padding: 24px;
}

.recent-notes h2 {
  font-size: 18px;
  margin-bottom: 16px;
}

.notes-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.note-item {
  padding: 16px;
  background: var(--card-2, #f5f5f5);
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.2s;
}

.note-item:hover {
  background: var(--card-3, #e8e8e8);
  transform: translateY(-2px);
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.note-title {
  font-size: 16px;
  font-weight: 500;
  margin-bottom: 8px;
}

.note-preview {
  font-size: 14px;
  color: var(--muted, #888);
  margin-bottom: 8px;
  line-height: 1.5;
}

.note-time {
  font-size: 12px;
  color: var(--muted, #888);
}

.empty {
  text-align: center;
  padding: 40px;
  color: var(--muted, #888);
}

@keyframes pulse {
  0%, 100% {
    opacity: 1;
    transform: scale(1);
  }
  50% {
    opacity: 0.7;
    transform: scale(1.1);
  }
}
</style>

