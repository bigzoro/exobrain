<template>
  <div class="chat-page">
    <div class="chat-wrap">
      <!-- 左侧：线程列表 -->
      <div class="sidebar card">
        <div class="sidebar-header">
          <h2>对话</h2>
          <button class="btn ghost" @click="newThread">新建</button>
        </div>
        <div class="thread-list">
          <div
              v-for="t in threads"
              :key="t.id"
              class="thread-item"
              :class="{ active: t.id === currentThreadId }"
              @click="selectThread(t.id)"
          >
            <div class="thread-title">
              {{ t.title || '未命名对话' }}
            </div>
            <div class="thread-meta">
              <span class="time">
                {{ formatTime(t.updated_at || t.created_at) }}
              </span>
              <span class="actions" @click.stop>
                <button class="link" @click="renameThread(t)">重命名</button>
                <button class="link danger" @click="deleteThread(t.id)">删除</button>
              </span>
            </div>
          </div>
          <div v-if="!threads.length" class="empty">
            暂无对话，点击右上角「新建」开始。
          </div>
        </div>
      </div>

      <!-- 右侧：对话内容 -->
      <div class="main card">
        <div class="main-header">
          <div class="main-title">
            {{ currentThreadTitle || '对话' }}
            <span v-if="useLLM" class="badge badge-agent">Agent 模式</span>
            <span v-else class="badge badge-local">本地规则</span>
          </div>
          <div class="llm-config">
            <label class="llm-switch">
              <input type="checkbox" v-model="useLLM" @change="persistLLM" />
              <span>使用 LLM Agent</span>
            </label>

            <select
                v-model="provider"
                class="select"
                :disabled="!useLLM"
                @change="persistProvider"
            >
              <option value="qwen">通义千问</option>
              <option value="deepseek">DeepSeek</option>
              <option value="openai">OpenAI</option>
            </select>

            <input
                class="input model-input"
                v-model="model"
                :disabled="!useLLM"
                placeholder="模型名，如 qwen-plus / deepseek-chat / gpt-4o-mini"
                @change="persistModel"
            />

            <span class="llm-hint" v-if="useLLM">
              Agent 会自动调用日程 / 提醒 / 笔记搜索等工具。
            </span>
            <span class="llm-hint muted" v-else>
              当前使用本地规则问答，不访问外部大模型。
            </span>
            
            <!-- 自动播放语音开关 -->
            <label v-if="ttsSupported" class="llm-switch" style="margin-left: 12px;">
              <input type="checkbox" v-model="autoPlayTTS" @change="persistAutoPlayTTS" />
              <span>自动播放AI回答</span>
            </label>
            
            <!-- 音色选择 -->
            <div v-if="ttsSupported" class="voice-selector-wrapper" style="margin-left: 12px; position: relative;">
              <button 
                  class="btn-icon voice-selector-btn" 
                  @click.stop="showVoiceSelector = !showVoiceSelector"
                  title="选择音色"
              >
                🎭 音色
              </button>
              <!-- 音色选择下拉菜单 -->
              <div v-if="showVoiceSelector" class="voice-selector-dropdown" @click.stop>
                <div class="voice-selector-header">选择音色</div>
                <div class="voice-list">
                  <div 
                      v-for="voice in availableVoices" 
                      :key="voice.voiceURI"
                      class="voice-item"
                      :class="{ 'selected': selectedVoiceURI === voice.voiceURI }"
                  >
                    <div class="voice-info" @click="selectVoice(voice.voiceURI)">
                      <span class="voice-name">{{ voice.name }}</span>
                      <span class="voice-lang">{{ voice.lang }}</span>
                    </div>
                    <div class="voice-actions">
                      <button 
                          class="btn-icon voice-test-btn" 
                          @click.stop="testVoice(voice)"
                          title="试听"
                      >
                        🔊
                      </button>
                      <span v-if="selectedVoiceURI === voice.voiceURI" class="voice-check">✓</span>
                    </div>
                  </div>
                  <div 
                      v-if="availableVoices.length === 0"
                      class="voice-item empty"
                  >
                    暂无可用音色
                  </div>
                </div>
              </div>
            </div>
            
            <!-- 实时通话按钮 -->
            <button
                v-if="speechSupported && ttsSupported && useLLM"
                class="btn"
                :class="{ 'btn-voice-active': isVoiceCallActive }"
                @click="toggleVoiceCall"
                :disabled="pending"
            >
              <span v-if="isVoiceCallActive">🔴 通话中</span>
              <span v-else>📞 实时通话</span>
            </button>
          </div>
        </div>

        <div class="main-body" ref="listRef">
          <!-- 主动建议卡片 -->
          <div v-if="suggestions.length > 0 && !messages.length" class="suggestions-section">
            <div class="suggestions-header">
              <h3>💡 智能建议</h3>
              <button class="btn-icon" @click="loadSuggestions" title="刷新">🔄</button>
            </div>
            <div class="suggestions-list">
              <div
                  v-for="s in suggestions"
                  :key="s.type + '-' + (s.related_id || '')"
                  class="suggestion-card"
                  :class="'priority-' + s.priority"
                  @click="handleSuggestionAction(s)"
              >
                <div class="suggestion-icon">
                  <span v-if="s.type === 'birthday'">🎂</span>
                  <span v-else-if="s.type === 'promise'">📋</span>
                  <span v-else-if="s.type === 'reminder'">⏰</span>
                  <span v-else-if="s.type === 'prediction'">🔮</span>
                  <span v-else-if="s.type === 'pattern'">
                    <span v-if="s.action_data?.pattern === 'meeting'">📅</span>
                    <span v-else-if="s.action_data?.pattern === 'time'">🕐</span>
                    <span v-else-if="s.action_data?.pattern === 'workday'">💼</span>
                    <span v-else-if="s.action_data?.pattern === 'learning'">📚</span>
                    <span v-else-if="s.action_data?.pattern === 'social'">👥</span>
                    <span v-else-if="s.action_data?.pattern === 'periodic'">🔄</span>
                    <span v-else-if="s.action_data?.pattern === 'topic'">🏷️</span>
                    <span v-else>🔄</span>
                  </span>
                  <span v-else>💡</span>
                </div>
                <div class="suggestion-content">
                  <div class="suggestion-title">{{ s.title }}</div>
                  <div class="suggestion-text">{{ s.content }}</div>
                  <div v-if="s.due_at" class="suggestion-time">
                    {{ formatTime(s.due_at) }}
                  </div>
                </div>
              </div>
            </div>
          </div>
          
          <div v-if="!messages.length && !suggestions.length" class="empty-main">
            <p>还没有消息，你可以直接尝试这样问：</p>
            <ul>
              <li>"明天有什么安排？"</li>
              <li>"帮我记一下后天晚上 8 点给小李打电话"</li>
              <li>"小王的生日什么时候？"</li>
              <li>"帮我找一下外脑项目的笔记"</li>
            </ul>
          </div>
          <div v-else class="message-list">
            <div
                v-for="m in messages"
                :key="m.id"
                class="msg"
                :class="m.role === 'user' ? 'msg-user' : 'msg-assistant'"
                @mouseenter="hoveredMessageId = m.id"
                @mouseleave="hoveredMessageId = null"
                @click="handleMessageClick(m.id)"
            >
              <div class="msg-avatar">
                {{ m.role === 'user' ? '我' : '助理' }}
              </div>
              <div class="msg-content">
                <!-- 编辑模式 -->
                <div v-if="editingMessageId === m.id" class="msg-edit">
                  <textarea
                      v-model="editingContent"
                      class="edit-textarea"
                      rows="3"
                      @keydown.ctrl.enter.prevent="saveEdit(m.id)"
                      @keydown.esc.prevent="cancelEdit"
                  />
                  <div class="edit-actions">
                    <button class="btn small primary" @click="saveEdit(m.id)">保存</button>
                    <button class="btn small ghost" @click="cancelEdit">取消</button>
                  </div>
                </div>
                <!-- 显示模式 -->
                <template v-else>
                  <div class="msg-text" v-html="formatMessage(m.content)" />
                  <div class="msg-meta">
                    <div class="msg-time">
                      {{ formatTime(m.created_at) }}
                      <span v-if="m.edited_at" class="edited-badge" title="已编辑">已编辑</span>
                      <span v-if="m.edit_count > 0" class="edit-count">({{ m.edit_count }}次)</span>
                    </div>
                    <!-- 操作按钮（悬停或点击时显示） -->
                    <div 
                        v-if="hoveredMessageId === m.id" 
                        class="msg-actions"
                        @click.stop
                    >
                      <!-- AI消息的语音播放按钮 -->
                      <button 
                          v-if="m.role === 'assistant' && ttsSupported" 
                          class="btn-icon" 
                          @click.stop="toggleSpeech(m)"
                          :title="getSpeechButtonTitle(m.id)"
                      >
                        {{ getSpeechButtonIcon(m.id) }}
                      </button>
                      <button 
                          v-if="m.role === 'user'" 
                          class="btn-icon" 
                          @click.stop="startEdit(m)"
                          title="编辑"
                      >
                        ✏️
                      </button>
                      <button 
                          class="btn-icon danger" 
                          @click.stop="deleteMessage(m.id)"
                          title="删除"
                      >
                        🗑️
                      </button>
                    </div>
                  </div>
                </template>
              </div>
            </div>
          </div>
        </div>

        <div class="main-footer">
          <div class="tip" v-if="!messages.length && !suggestions.length">
            小提示：你可以直接说"明天有什么安排？"、"帮我记一下后天晚上 8 点给小李打电话"、"小王的生日什么时候？"等。
          </div>
          <div class="input-row">
            <div class="input-wrapper">
              <textarea
                  v-model="content"
                  class="textarea"
                  rows="2"
                  placeholder="输入你的问题或指令，Enter 发送，Ctrl+Enter 也可发送"
                  @keydown.enter.exact.prevent="ask"
                  @keydown.ctrl.enter.prevent="ask"
              />
              <!-- 语音输入按钮 -->
              <button
                  v-if="speechSupported"
                  class="voice-btn"
                  :class="{ 
                    'recording': isRecording, 
                    'error': speechError,
                    'permission-denied': microphonePermission === 'denied'
                  }"
                  @mousedown="startVoiceInput"
                  @mouseup="stopVoiceInput"
                  @mouseleave="stopVoiceInput"
                  :title="isRecording ? '正在录音，松开结束' : microphonePermission === 'denied' ? '点击授权麦克风权限' : '按住说话'"
              >
                <span v-if="isRecording" class="voice-icon recording">🎤</span>
                <span v-else-if="speechError || microphonePermission === 'denied'" class="voice-icon error">⚠️</span>
                <span v-else class="voice-icon">🎙️</span>
              </button>
            </div>
            <button
                class="btn primary"
                :disabled="pending || !content.trim()"
                @click="ask"
            >
              {{ pending ? (useLLM ? 'Agent 思考中…' : '本地分析中…') : '发送' }}
            </button>
          </div>
          <!-- 语音识别状态提示 -->
          <div v-if="isRecording && !isVoiceCallActive" class="voice-status">
            <span class="voice-pulse"></span>
            <span>{{ interimTranscript || '正在聆听...' }}</span>
          </div>
          
          <!-- 实时通话状态提示 -->
          <div v-if="isVoiceCallActive" class="voice-call-status">
            <span>
              <span class="voice-pulse"></span>
              <span>实时通话中...</span>
            </span>
            <span v-if="interimTranscript" class="voice-call-transcript">{{ interimTranscript }}</span>
            <span v-if="isProcessingVoiceCall" class="voice-call-processing">AI正在回答...</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted, nextTick } from 'vue'
import { api } from '../api/api'
import { 
  isSpeechRecognitionSupported, 
  createSpeechRecognition,
  requestMicrophonePermission,
  checkMicrophonePermission
} from '../utils/speech'
import { useOfflineEnhanced } from '../composables/useOfflineEnhanced'
import { 
  createEnhancedSpeechRecognition,
  parseVoiceCommand,
  executeVoiceCommand
} from '../utils/speech-enhanced'
import { 
  isSpeechSynthesisSupported, 
  speakText, 
  stopSpeaking, 
  pauseSpeaking, 
  resumeSpeaking,
  isSpeaking,
  isPaused,
  getAvailableVoices,
  findVoiceByNameOrURI
} from '../utils/tts'
import QuickReplies from '../components/QuickReplies.vue'

const threads = ref([])
const currentThreadId = ref(null)
const currentThreadTitle = ref('')
const messages = ref([])
const content = ref('')
const pending = ref(false)
const listRef = ref(null)

// 使用增强的离线功能
const { chat: chatOffline, isOnline } = useOfflineEnhanced()

// 消息编辑和删除相关
const hoveredMessageId = ref(null)
const editingMessageId = ref(null)
const editingContent = ref('')

// 建议相关
const suggestions = ref([])

// 默认启用 LLM（Agent 模式）
const useLLM = ref(JSON.parse(localStorage.getItem('chat.useLLM') || 'true'))
const provider = ref(localStorage.getItem('chat.provider') || 'qwen')
const model = ref(localStorage.getItem('chat.model') || '')

// 语音识别相关
const speechSupported = ref(false)
const isRecording = ref(false)
const speechError = ref(null)
const interimTranscript = ref('')
const microphonePermission = ref('prompt') // 'granted', 'denied', 'prompt'
let speechRecognition = null

// 实时通话相关
const isVoiceCallActive = ref(false)
const voiceCallRecognition = ref(null) // 通话模式的语音识别实例
const voiceCallSpeechQueue = ref([]) // 语音识别结果队列
const isProcessingVoiceCall = ref(false) // 是否正在处理通话中的请求

// 语音合成（TTS）相关
const ttsSupported = ref(false)
const autoPlayTTS = ref(JSON.parse(localStorage.getItem('chat.autoPlayTTS') || 'false'))
const speakingMessageId = ref(null) // 当前正在播放的消息ID
const pausedMessageId = ref(null) // 当前暂停的消息ID
const availableVoices = ref([]) // 可用的语音列表
const selectedVoiceURI = ref(localStorage.getItem('chat.selectedVoiceURI') || '') // 用户选择的音色
const showVoiceSelector = ref(false) // 是否显示音色选择器
let currentUtterance = null

function persistLLM () {
  localStorage.setItem('chat.useLLM', JSON.stringify(useLLM.value))
}
function persistProvider () {
  localStorage.setItem('chat.provider', provider.value)
}
function persistModel () {
  localStorage.setItem('chat.model', model.value)
}

function persistAutoPlayTTS() {
  localStorage.setItem('chat.autoPlayTTS', JSON.stringify(autoPlayTTS.value))
}

function persistSelectedVoice() {
  localStorage.setItem('chat.selectedVoiceURI', selectedVoiceURI.value)
}

function selectVoice(voiceURI) {
  selectedVoiceURI.value = voiceURI
  persistSelectedVoice()
  showVoiceSelector.value = false
}

// 试听音色
function testVoice(voice) {
  if (!ttsSupported.value || !voice) {
    return
  }
  
  // 停止当前播放
  stopSpeaking()
  
  // 试听文本
  const testText = '你好，这是音色试听。'
  
  speakText(testText, {
    lang: voice.lang || 'zh-CN',
    rate: 1,
    pitch: 1,
    volume: 1,
    voice: voice,
    onEnd: () => {
      // 试听结束
    },
    onError: (error) => {
      console.error('试听失败:', error)
    }
  })
}

async function loadThreads () {
  try {
    const res = await api.chatThreads()
    // request 函数已经提取了 data.data，所以 res 直接就是数组
    threads.value = Array.isArray(res) ? res : (res.data || [])
    if (!currentThreadId.value && threads.value.length) {
      await selectThread(threads.value[0].id)
    }
  } catch (e) {
    console.error('loadThreads error', e)
  }
}

async function loadMessages (threadId) {
  if (!threadId) return
  try {
    const res = await api.chatMessagesList(threadId)
    // request 函数已经提取了 data.data，所以 res 直接就是数组
    messages.value = Array.isArray(res) ? res : (res.data || [])
    await nextTick()
    if (listRef.value) {
      listRef.value.scrollTop = listRef.value.scrollHeight
    }
  } catch (e) {
    console.error('loadMessages error', e)
  }
}

// 点击其他地方时隐藏音色选择器
function handleDocumentClick(event) {
  // 点击其他地方时隐藏音色选择器
  const voiceSelector = event.target.closest('.voice-selector-wrapper')
  if (!voiceSelector) {
    showVoiceSelector.value = false
  }
}

// 消息编辑功能
function startEdit(message) {
  editingMessageId.value = message.id
  editingContent.value = message.content
}

function cancelEdit() {
  editingMessageId.value = null
  editingContent.value = ''
}

async function saveEdit(messageId) {
  if (!editingContent.value.trim()) {
    alert('内容不能为空')
    return
  }

  try {
    const res = await api.chatMessageEdit(messageId, editingContent.value.trim())
    // 更新本地消息
    const idx = messages.value.findIndex(m => m.id === messageId)
    if (idx !== -1) {
      // request 函数已经提取了 data.data，所以 res 直接就是消息对象
      const updatedMsg = res.data !== undefined ? res.data : res
      messages.value[idx] = { ...messages.value[idx], ...updatedMsg }
    }
    editingMessageId.value = null
    editingContent.value = ''
  } catch (e) {
    console.error('edit error', e)
    alert('编辑失败：' + (e.message || e))
  }
}

// 消息删除功能
async function deleteMessage(messageId) {
  if (!confirm('确定要删除这条消息吗？')) {
    return
  }

  try {
    await api.chatMessageDelete(messageId)
    // 从列表中移除
    const idx = messages.value.findIndex(m => m.id === messageId)
    if (idx !== -1) {
      messages.value.splice(idx, 1)
    }
  } catch (e) {
    console.error('delete error', e)
    alert('删除失败：' + (e.message || e))
  }
}

async function selectThread (id) {
  if (!id || id === currentThreadId.value) return
  currentThreadId.value = id
  const t = threads.value.find(x => x.id === id)
  currentThreadTitle.value = t ? (t.title || '对话') : '对话'
  await loadMessages(id)
}

async function newThread () {
  try {
    const res = await api.chatNewThread('')
    // request 函数已经提取了 data.data，所以 res 直接就是线程对象
    const t = res.data !== undefined ? res.data : res
    if (!t) return
    threads.value.unshift(t)
    await selectThread(t.id)
  } catch (e) {
    console.error('newThread error', e)
  }
}

async function renameThread (t) {
  const name = window.prompt('新的对话标题', t.title || '')
  if (name === null) return
  const title = name.trim()
  try {
    await api.chatRenameThread(t.id, title)
    t.title = title
    if (t.id === currentThreadId.value) {
      currentThreadTitle.value = title
    }
  } catch (e) {
    console.error('renameThread error', e)
  }
}

async function deleteThread (id) {
  if (!window.confirm('确定删除这个对话吗？')) return
  try {
    await api.chatDeleteThread(id)
    const idx = threads.value.findIndex(t => t.id === id)
    if (idx !== -1) threads.value.splice(idx, 1)
    if (currentThreadId.value === id) {
      currentThreadId.value = null
      currentThreadTitle.value = ''
      messages.value = []
      if (threads.value.length) {
        await selectThread(threads.value[0].id)
      }
    }
  } catch (e) {
    console.error('deleteThread error', e)
  }
}

function formatTime (t) {
  if (!t) return ''
  const d = new Date(t)
  if (Number.isNaN(d.getTime())) return ''
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  const h = String(d.getHours()).padStart(2, '0')
  const min = String(d.getMinutes()).padStart(2, '0')
  return `${m}-${day} ${h}:${min}`
}

function formatMessage (text) {
  if (!text) return ''
  return text
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/\n/g, '<br/>')
}

// 快速回复处理
function handleQuickReply(reply) {
  content.value = reply
  ask()
}

async function ask () {
  const q = content.value.trim()
  if (!q) return

  // 检查是否是语音指令
  const command = parseVoiceCommand(q)
  if (command.type && command.action) {
    // 执行语音指令
    const result = await executeVoiceCommand(command)
    if (result.success) {
      messages.value.push({
        id: 'cmd-' + Date.now(),
        role: 'assistant',
        content: result.message || '指令已执行',
        created_at: new Date().toISOString()
      })
      content.value = ''
      return
    }
  }

  // 确保至少有一个线程
  if (!currentThreadId.value && !threads.value.length) {
    await newThread()
  }

  const userMsg = {
    id: 'tmp-' + Date.now(),
    role: 'user',
    content: q,
    created_at: new Date().toISOString()
  }
  messages.value.push(userMsg)
  content.value = ''
  pending.value = true

  await nextTick()
  if (listRef.value) {
    listRef.value.scrollTop = listRef.value.scrollHeight
  }

  try {
    // 检查是否离线，如果离线则使用离线AI对话
    if (!isOnline.value) {
      const offlineResult = await chatOffline(q, {
        threadId: currentThreadId.value,
        useLLM: useLLM.value,
        provider: provider.value,
        model: model.value
      })
      
      const assistantMsg = {
        id: 'msg-' + Date.now(),
        role: 'assistant',
        content: offlineResult.answer,
        created_at: new Date().toISOString(),
        offline: true,
        source: offlineResult.source
      }
      messages.value.push(assistantMsg)
      
      // 如果启用自动播放，播放AI回答
      if (autoPlayTTS.value && ttsSupported.value && assistantMsg.content) {
        setTimeout(() => {
          playMessageSpeech(assistantMsg)
        }, 500)
      }
      
      return
    }
    
    if (useLLM.value) {
      // 使用 LLM Agent 流式输出
      const assistantMsgIndex = messages.value.length
      const assistantMsg = {
        id: 'tmp-' + Date.now(),
        role: 'assistant',
        content: '',
        created_at: new Date().toISOString()
      }
      messages.value.push(assistantMsg)
      
      // 实时更新消息内容
      await api.chatAgentStream(
          q,
          provider.value,
          model.value,
          currentThreadId.value || 0,
          (event, data) => {
            // 获取当前消息对象的引用（确保响应式更新）
            const msg = messages.value[assistantMsgIndex]
            if (!msg) return
            
            if (event === 'start') {
              // 流开始
              if (data.thread_id && !currentThreadId.value) {
                currentThreadId.value = data.thread_id
              }
            } else if (event === 'content') {
              // 增量内容 - 实时更新
              // 后端发送的是完整内容（text）和增量（delta），优先使用完整内容
              if (data.text !== undefined && data.text !== null) {
                msg.content = data.text
              } else if (data.delta) {
                msg.content += data.delta
              }
              // 自动滚动到底部（节流优化）
              if (!msg._scrollTimer) {
                msg._scrollTimer = setTimeout(() => {
                  nextTick(() => {
                    if (listRef.value) {
                      listRef.value.scrollTop = listRef.value.scrollHeight
                    }
                  })
                  msg._scrollTimer = null
                }, 50) // 每 50ms 最多滚动一次
              }
            } else if (event === 'tool_call') {
              // 工具调用开始
              if (!msg.content.includes('🔧')) {
                msg.content += '\n\n🔧 正在调用工具...\n'
              }
            } else if (event === 'tool_start') {
              // 单个工具开始
              msg.content += `\n- 执行: ${data.name}\n`
            } else if (event === 'tool_end') {
              // 工具执行完成
              msg.content += `  ✓ 完成\n`
            } else if (event === 'done') {
              // 完成
              msg.content = data.answer || msg.content
              msg.id = 'msg-' + Date.now()
              // 清理滚动定时器
              if (msg._scrollTimer) {
                clearTimeout(msg._scrollTimer)
                msg._scrollTimer = null
              }
              // 最终滚动到底部
              nextTick(() => {
                if (listRef.value) {
                  listRef.value.scrollTop = listRef.value.scrollHeight
                }
              })
              // 如果启用自动播放，播放AI回答
              if (autoPlayTTS.value && ttsSupported.value && msg.content) {
                setTimeout(() => {
                  playMessageSpeech(msg)
                }, 500) // 延迟500ms，确保消息已完全显示
              }
            } else if (event === 'error') {
              // 错误 - 尝试使用离线AI对话
              console.warn('在线AI对话失败，尝试离线模式:', data.message)
              chatOffline(q, {
                threadId: currentThreadId.value,
                useLLM: false
              }).then(offlineResult => {
                msg.content = offlineResult.answer + '\n\n(注：当前为离线模式)'
                msg.id = 'msg-' + Date.now()
              }).catch(offlineError => {
                msg.content = '❌ 错误：' + (data.message || '未知错误')
                msg.id = 'msg-' + Date.now()
              })
            }
          }
      )
      // 流式模式下，消息已经实时更新，不需要重新加载
      // 只需要更新线程列表（用于更新最后一条消息预览）
      await loadThreads()
    } else {
      // 本地规则问答：/chat/ask（use_llm = false）
      try {
        const res = await api.chatAsk(
            q,
            false, // use_llm
            '',    // provider 在本地模式不用
            '',    // model 在本地模式不用
            currentThreadId.value || 0
        )
        
        // 非流式模式：需要添加助手回复到消息列表
        if (res && res.answer) {
          const assistantMsg = {
            id: 'msg-' + Date.now(),
            role: 'assistant',
            content: res.answer,
            created_at: new Date().toISOString()
          }
          messages.value.push(assistantMsg)
        }
      } catch (apiError) {
        // API失败时使用离线AI对话
        console.warn('本地规则问答失败，尝试离线模式:', apiError)
        const offlineResult = await chatOffline(q, {
          threadId: currentThreadId.value,
          useLLM: false
        })
        const assistantMsg = {
          id: 'msg-' + Date.now(),
          role: 'assistant',
          content: offlineResult.answer + '\n\n(注：当前为离线模式)',
          created_at: new Date().toISOString(),
          offline: true
        }
        messages.value.push(assistantMsg)
      }
      
      // 重新加载线程和消息（确保数据同步）
      const tid = currentThreadId.value || (threads.value[0] && threads.value[0].id)
      await loadThreads()
      if (tid) {
        await selectThread(tid)
      }
    }
  } catch (e) {
    console.error('ask error', e)
    // 尝试使用离线AI对话作为最后的回退
    try {
      const offlineResult = await chatOffline(q, {
        threadId: currentThreadId.value,
        useLLM: false
      })
      messages.value.push({
        id: 'err-' + Date.now(),
        role: 'assistant',
        content: offlineResult.answer + '\n\n(注：当前为离线模式)',
        created_at: new Date().toISOString(),
        offline: true
      })
    } catch (offlineError) {
      messages.value.push({
        id: 'err-' + Date.now(),
        role: 'assistant',
        content: '抱歉，回答失败：' + (e.message || e),
        created_at: new Date().toISOString()
      })
    }
  } finally {
    pending.value = false
    await nextTick()
    if (listRef.value) {
      listRef.value.scrollTop = listRef.value.scrollHeight
    }
  }
}

// 加载建议
async function loadSuggestions() {
  try {
    const res = await api.getSuggestions(10)
    // request 函数已经提取了 data.data，所以 res 直接就是数组
    // 安全处理可能为 null 的情况
    if (res === null || res === undefined) {
      suggestions.value = []
      return
    }
    if (Array.isArray(res)) {
      suggestions.value = res
    } else if (res && res.data) {
      suggestions.value = Array.isArray(res.data) ? res.data : []
    } else {
      suggestions.value = []
    }
  } catch (e) {
    console.error('loadSuggestions error', e)
    suggestions.value = []
  }
}

// 语音输入功能
function initSpeechRecognition() {
  if (isSpeechRecognitionSupported()) {
    speechSupported.value = true
    
    speechRecognition = createSpeechRecognition({
      onStart: () => {
        isRecording.value = true
        speechError.value = null
        interimTranscript.value = ''
      },
      onResult: (text) => {
        if (text) {
          content.value = text.trim()
          interimTranscript.value = ''
        }
      },
      onInterimResult: (text) => {
        interimTranscript.value = text
      },
      onError: (error) => {
        isRecording.value = false
        speechError.value = error
        
        // 常见错误提示
        let errorMsg = '语音识别失败'
        if (error === 'no-speech') {
          errorMsg = '未检测到语音'
        } else if (error === 'audio-capture') {
          errorMsg = '无法访问麦克风'
        } else if (error === 'not-allowed') {
          errorMsg = '麦克风权限被拒绝，请点击按钮重新授权'
          microphonePermission.value = 'denied'
          // 可能需要用户手动允许
          // 可以显示一个提示，引导用户到浏览器设置中开启权限
        } else if (error === 'network') {
          errorMsg = '网络错误'
        }
        
        setTimeout(() => {
          speechError.value = null
        }, 5000) // 延长错误提示显示时间，让用户有时间看到
        
        console.error('语音识别错误:', errorMsg)
        
        // 如果是权限错误，提示用户
        if (error === 'not-allowed') {
          // 不自动弹出alert，只在控制台输出，避免打扰用户
          // 错误消息已经显示在UI上了
        }
      },
      onEnd: (text) => {
        isRecording.value = false
        if (text && !speechError.value) {
          content.value = text.trim()
        }
        interimTranscript.value = ''
      }
    })
  }
}

async function startVoiceInput() {
  if (!speechSupported.value || !speechRecognition) {
    return
  }
  
  if (speechRecognition.isRecognizing()) {
    return
  }
  
  // 直接尝试启动语音识别会触发权限请求
  // 不需要预先检查权限，因为检查权限本身可能会失败
  try {
    // 直接尝试启动语音识别
    // 如果权限未授予，浏览器会自动弹出权限请求对话框（在用户交互时）
    speechRecognition.start()
  } catch (error) {
    console.error('启动语音识别失败:', error)
    
    // 如果是权限错误，尝试请求权限后重试
    if (error.message && (error.message.includes('not-allowed') || error.message.includes('NotAllowed'))) {
      speechError.value = 'not-allowed'
      microphonePermission.value = 'denied'
      
      // 尝试请求权限
      try {
        const granted = await requestMicrophonePermission()
        if (granted) {
          microphonePermission.value = 'granted'
          // 权限已获得，重试启动
          try {
            speechRecognition.start()
            return
          } catch (retryError) {
            console.error('重试启动语音识别失败:', retryError)
          }
        } else {
          // 检查是否是设备问题
          try {
            const devices = await navigator.mediaDevices.enumerateDevices()
            const hasAudioInput = devices.some(device => device.kind === 'audioinput')
            if (!hasAudioInput) {
              speechError.value = 'audio-capture'
              alert('未检测到麦克风设备，请检查设备连接')
              return
            }
          } catch (err) {
            // 枚举设备失败，可能是权限问题
          }
          
          // 权限被拒绝或设备不存在
          alert('需要麦克风权限才能使用语音输入，请在浏览器设置中允许此网站访问麦克风')
        }
      } catch (permError) {
        console.error('请求麦克风权限失败:', permError)
        if (permError.name === 'NotFoundError') {
          speechError.value = 'audio-capture'
          alert('未检测到麦克风设备，请检查设备连接')
        } else {
          alert('无法访问麦克风，请检查浏览器权限设置')
        }
      }
    } else if (error.message && (error.message.includes('NotFound') || error.message.includes('not-found'))) {
      // 设备未找到
      speechError.value = 'audio-capture'
      microphonePermission.value = 'denied'
      alert('未检测到麦克风设备，请检查设备连接')
    } else {
      // 其他错误
      speechError.value = error.message || '启动失败'
      setTimeout(() => {
        speechError.value = null
      }, 3000)
    }
  }
}

function stopVoiceInput() {
  if (speechRecognition && speechRecognition.isRecognizing()) {
    speechRecognition.stop()
  }
}

// 实时通话功能
async function toggleVoiceCall() {
  if (isVoiceCallActive.value) {
    // 停止通话
    stopVoiceCall()
  } else {
    // 启动通话
    await startVoiceCall()
  }
}

// 启动实时通话
async function startVoiceCall() {
  if (!speechSupported.value || !ttsSupported.value || !useLLM.value) {
    alert('实时通话需要启用语音识别、语音合成和LLM Agent')
    return
  }
  
  if (isVoiceCallActive.value) {
    return
  }
  
  // 检查麦克风权限
  try {
    const permission = await checkMicrophonePermission()
    microphonePermission.value = permission
    
    if (permission === 'denied') {
      const granted = await requestMicrophonePermission()
      if (!granted) {
        alert('需要麦克风权限才能使用实时通话，请在浏览器设置中允许访问麦克风')
        return
      }
    }
  } catch (error) {
    console.error('检查麦克风权限失败:', error)
  }
  
  // 启动连续语音识别
  isVoiceCallActive.value = true
  isProcessingVoiceCall.value = false
  voiceCallSpeechQueue.value = []
  
  // 创建专门的连续语音识别实例
  voiceCallRecognition.value = createSpeechRecognition({
    continuous: true, // 连续识别
    onStart: () => {
      console.log('实时通话已启动')
    },
    onResult: async (text) => {
      // 识别到完整句子
      if (text && text.trim()) {
        console.log('识别到:', text)
        
        // 添加到队列
        voiceCallSpeechQueue.value.push(text.trim())
        
        // 如果当前没有在处理，立即处理
        if (!isProcessingVoiceCall.value) {
          await processVoiceCallQueue()
        }
      }
    },
    onInterimResult: (text) => {
      // 实时更新临时结果
      interimTranscript.value = text || '正在聆听...'
    },
    onError: (error) => {
      console.error('实时通话识别错误:', error)
      if (error === 'not-allowed') {
        alert('麦克风权限被拒绝，实时通话已停止')
        stopVoiceCall()
      } else if (error === 'no-speech') {
        // 静默处理，继续识别
        console.log('未检测到语音，继续识别...')
      }
    },
    onEnd: () => {
      // 如果通话还在进行中，自动重启识别
      if (isVoiceCallActive.value) {
        console.log('语音识别结束，自动重启...')
        setTimeout(() => {
          if (isVoiceCallActive.value && voiceCallRecognition.value) {
            try {
              voiceCallRecognition.value.start()
            } catch (error) {
              console.error('重启语音识别失败:', error)
            }
          }
        }, 100)
      }
    }
  })
  
  try {
    voiceCallRecognition.value.start()
  } catch (error) {
    console.error('启动实时通话失败:', error)
    isVoiceCallActive.value = false
    alert('启动实时通话失败，请检查麦克风权限')
  }
}

// 停止实时通话
function stopVoiceCall() {
  isVoiceCallActive.value = false
  
  if (voiceCallRecognition.value) {
    try {
      voiceCallRecognition.value.stop()
      voiceCallRecognition.value.abort()
    } catch (error) {
      console.error('停止实时通话失败:', error)
    }
    voiceCallRecognition.value = null
  }
  
  // 停止当前语音播放
  stopSpeaking()
  
  // 清空队列
  voiceCallSpeechQueue.value = []
  isProcessingVoiceCall.value = false
  interimTranscript.value = ''
  
  console.log('实时通话已停止')
}

// 处理实时通话队列
async function processVoiceCallQueue() {
  if (isProcessingVoiceCall.value || voiceCallSpeechQueue.value.length === 0) {
    return
  }
  
  isProcessingVoiceCall.value = true
  
  while (voiceCallSpeechQueue.value.length > 0 && isVoiceCallActive.value) {
    const text = voiceCallSpeechQueue.value.shift()
    if (!text || !text.trim()) {
      continue
    }
    
    try {
      // 显示用户消息
      const userMsg = {
        id: 'tmp-' + Date.now(),
        role: 'user',
        content: text,
        created_at: new Date().toISOString()
      }
      messages.value.push(userMsg)
      
      // 等待AI回答
      const assistantMsgIndex = messages.value.length
      const assistantMsg = {
        id: 'tmp-' + Date.now(),
        role: 'assistant',
        content: '',
        created_at: new Date().toISOString()
      }
      messages.value.push(assistantMsg)
      
      // 滚动到底部
      await nextTick()
      if (listRef.value) {
        listRef.value.scrollTop = listRef.value.scrollHeight
      }
      
      // 调用流式API
      let fullAnswer = ''
      await api.chatAgentStream(
        text,
        provider.value,
        model.value,
        currentThreadId.value || 0,
        async (event, data) => {
          const msg = messages.value[assistantMsgIndex]
          if (!msg) return
          
          if (event === 'start') {
            if (data.thread_id && !currentThreadId.value) {
              currentThreadId.value = data.thread_id
            }
          } else if (event === 'content') {
            if (data.text !== undefined && data.text !== null) {
              msg.content = data.text
              fullAnswer = data.text
            } else if (data.delta) {
              msg.content += data.delta
              fullAnswer += data.delta
            }
            
            // 滚动到底部
            await nextTick()
            if (listRef.value) {
              listRef.value.scrollTop = listRef.value.scrollHeight
            }
          } else if (event === 'done') {
            msg.content = data.answer || msg.content || fullAnswer
            msg.id = 'msg-' + Date.now()
            
            // 等待回答完成后，播放语音（实时通话模式）
            if (isVoiceCallActive.value && ttsSupported.value && msg.content && msg.content.trim()) {
              // 在播放AI回答时，暂时停止语音识别（避免识别到AI的声音）
              if (voiceCallRecognition.value && voiceCallRecognition.value.isRecognizing()) {
                try {
                  voiceCallRecognition.value.stop()
                } catch (err) {
                  console.error('暂停语音识别失败:', err)
                }
              }
              
              // 清理HTML标签
              const cleanText = msg.content
                .replace(/<[^>]*>/g, '')
                .replace(/&nbsp;/g, ' ')
                .replace(/&amp;/g, '&')
                .replace(/&lt;/g, '<')
                .replace(/&gt;/g, '>')
                .trim()
              
              if (cleanText) {
                // 等待一小段时间，确保消息已显示
                await new Promise(resolve => setTimeout(resolve, 300))
                
                // 播放语音（实时通话模式，自动播放）
                await new Promise((resolve) => {
                  speakingMessageId.value = msg.id
                  pausedMessageId.value = null
                  
                  // 获取用户选择的音色
                  let selectedVoice = null
                  if (selectedVoiceURI.value) {
                    selectedVoice = findVoiceByNameOrURI(selectedVoiceURI.value)
                  }
                  
                  currentUtterance = speakText(cleanText, {
                    lang: 'zh-CN',
                    rate: 1,
                    pitch: 1,
                    volume: 1,
                    voice: selectedVoice, // 使用用户选择的音色
                    onStart: () => {
                      speakingMessageId.value = msg.id
                    },
                    onEnd: () => {
                      speakingMessageId.value = null
                      pausedMessageId.value = null
                      currentUtterance = null
                      
                      // AI回答播放完成，恢复语音识别
                      if (isVoiceCallActive.value && voiceCallRecognition.value) {
                        setTimeout(() => {
                          try {
                            if (!voiceCallRecognition.value.isRecognizing()) {
                              voiceCallRecognition.value.start()
                            }
                          } catch (err) {
                            console.error('恢复语音识别失败:', err)
                          }
                        }, 200)
                      }
                      
                      resolve()
                    },
                    onError: (error) => {
                      console.error('语音播放错误:', error)
                      speakingMessageId.value = null
                      pausedMessageId.value = null
                      currentUtterance = null
                      
                      // 即使播放失败，也恢复语音识别
                      if (isVoiceCallActive.value && voiceCallRecognition.value) {
                        setTimeout(() => {
                          try {
                            if (!voiceCallRecognition.value.isRecognizing()) {
                              voiceCallRecognition.value.start()
                            }
                          } catch (err) {
                            console.error('恢复语音识别失败:', err)
                          }
                        }, 200)
                      }
                      
                      resolve()
                    }
                  })
                })
              } else {
                // 如果没有文本要播放，直接恢复语音识别
                if (isVoiceCallActive.value && voiceCallRecognition.value) {
                  setTimeout(() => {
                    try {
                      if (!voiceCallRecognition.value.isRecognizing()) {
                        voiceCallRecognition.value.start()
                      }
                    } catch (err) {
                      console.error('恢复语音识别失败:', err)
                    }
                  }, 200)
                }
              }
            }
          } else if (event === 'error') {
            msg.content = '❌ 错误：' + (data.message || '未知错误')
            msg.id = 'msg-' + Date.now()
          }
        }
      )
      
      // 更新线程列表
      await loadThreads()
      
    } catch (error) {
      console.error('处理实时通话消息失败:', error)
      messages.value.push({
        id: 'err-' + Date.now(),
        role: 'assistant',
        content: '抱歉，处理失败：' + (error.message || error),
        created_at: new Date().toISOString()
      })
    }
  }
  
  isProcessingVoiceCall.value = false
  
  // 如果队列中还有消息，继续处理
  if (voiceCallSpeechQueue.value.length > 0 && isVoiceCallActive.value) {
    await processVoiceCallQueue()
  }
}

// 语音合成（TTS）功能
function initTTS() {
  if (isSpeechSynthesisSupported()) {
    ttsSupported.value = true
    
    // 加载可用语音列表
    function loadVoices() {
      const voices = getAvailableVoices()
      availableVoices.value = voices
      
      // 如果用户之前选择了音色，验证是否仍然可用
      if (selectedVoiceURI.value) {
        const voice = findVoiceByNameOrURI(selectedVoiceURI.value)
        if (!voice) {
          // 如果之前选择的音色不可用，清除选择
          selectedVoiceURI.value = ''
          persistSelectedVoice()
        }
      }
    }
    
    // 立即加载
    loadVoices()
    
    // 监听语音列表变化（某些浏览器需要）
    if (speechSynthesis.onvoiceschanged !== undefined) {
      speechSynthesis.onvoiceschanged = loadVoices
    }
  }
}

// 播放消息语音
function playMessageSpeech(message) {
  if (!ttsSupported.value || !message || !message.content) {
    return
  }
  
  // 停止当前播放
  stopSpeaking()
  
  // 清理HTML标签，只保留纯文本
  const text = message.content
    .replace(/<[^>]*>/g, '') // 移除HTML标签
    .replace(/&nbsp;/g, ' ')
    .replace(/&amp;/g, '&')
    .replace(/&lt;/g, '<')
    .replace(/&gt;/g, '>')
    .trim()
  
  if (!text) {
    return
  }
  
  speakingMessageId.value = message.id
  pausedMessageId.value = null
  
  // 获取用户选择的音色
  let selectedVoice = null
  if (selectedVoiceURI.value) {
    selectedVoice = findVoiceByNameOrURI(selectedVoiceURI.value)
  }
  
  currentUtterance = speakText(text, {
    lang: 'zh-CN',
    rate: 1,
    pitch: 1,
    volume: 1,
    voice: selectedVoice, // 使用用户选择的音色
    onStart: () => {
      speakingMessageId.value = message.id
    },
    onEnd: () => {
      speakingMessageId.value = null
      pausedMessageId.value = null
      currentUtterance = null
    },
    onError: (error) => {
      console.error('语音播放错误:', error)
      speakingMessageId.value = null
      pausedMessageId.value = null
      currentUtterance = null
    }
  })
}

// 切换语音播放
function toggleSpeech(message) {
  if (!ttsSupported.value || !message) {
    return
  }
  
  // 如果正在播放这条消息
  if (speakingMessageId.value === message.id) {
    if (isPaused()) {
      // 恢复播放
      resumeSpeaking()
      pausedMessageId.value = null
    } else {
      // 暂停播放
      pauseSpeaking()
      pausedMessageId.value = message.id
    }
  } else {
    // 播放这条消息
    playMessageSpeech(message)
  }
}

// 获取语音按钮图标
function getSpeechButtonIcon(messageId) {
  if (speakingMessageId.value === messageId) {
    if (pausedMessageId.value === messageId) {
      return '▶️' // 暂停中，显示播放
    }
    return '⏸️' // 播放中，显示暂停
  }
  return '🔊' // 未播放，显示播放
}

// 获取语音按钮标题
function getSpeechButtonTitle(messageId) {
  if (speakingMessageId.value === messageId) {
    if (pausedMessageId.value === messageId) {
      return '继续播放'
    }
    return '暂停播放'
  }
  return '播放语音'
}

// 处理建议操作
function handleSuggestionAction(suggestion) {
  const action = suggestion.action
  const data = suggestion.action_data || {}
  
  switch (action) {
    case 'view_person':
      if (data.person_id) {
        // 跳转到人物详情页
        window.location.href = `/people/${data.person_id}`
      }
      break
    case 'view_promise':
      if (data.promise_id) {
        // 跳转到承诺页面
        window.location.href = `/promises`
      }
      break
    case 'view_reminder':
      if (data.reminder_id) {
        // 跳转到提醒页面
        window.location.href = `/reminders`
      }
      break
    case 'view_promises':
      window.location.href = `/promises?status=pending`
      break
    case 'review_old_notes':
      window.location.href = `/notes`
      break
    case 'create_daily_summary':
      // 在聊天中输入创建总结的指令
      content.value = `帮我创建${data.date || '今天'}的总结`
      break
    case 'create_recurring_reminder':
      // 在聊天中输入创建定期提醒的指令
      content.value = '帮我创建一个定期会议提醒'
      break
    case 'create_review_cards':
      // 在聊天中输入创建复习卡片的指令
      content.value = `帮我为最近的学习笔记创建复习卡片`
      break
    case 'view_notes':
      // 跳转到笔记页面
      window.location.href = '/notes'
      break
    case 'view_pattern':
      // 跳转到模式详情（可以显示预测信息）
      if (data.pattern_type && data.pattern_name) {
        // 可以打开模式详情弹窗或跳转
        console.log('View pattern:', data.pattern_type, data.pattern_name)
      }
      break
    default:
      console.log('Unknown action:', action, data)
  }
}

onMounted(async () => {
  loadThreads()
  loadSuggestions()
  initSpeechRecognition()
  initTTS()
  
  // 添加全局点击事件监听
  document.addEventListener('click', handleDocumentClick)
  
  // 注意：不在页面加载时检查麦克风权限
  // 应该在用户点击按钮时（用户交互时）才请求权限
  // 这样浏览器才会正确提示用户授权
  
  // 等待语音列表加载（某些浏览器需要）
  if (isSpeechSynthesisSupported()) {
    // Chrome需要等待voiceschanged事件
    if (speechSynthesis.getVoices().length === 0) {
      speechSynthesis.addEventListener('voiceschanged', () => {
        // 重新加载语音列表
        if (ttsSupported.value) {
          const voices = getAvailableVoices()
          availableVoices.value = voices
        }
      })
    } else {
      // 如果语音列表已经可用，立即加载
      if (ttsSupported.value) {
        const voices = getAvailableVoices()
        availableVoices.value = voices
      }
    }
  }
})

onUnmounted(() => {
  // 移除全局点击事件监听
  document.removeEventListener('click', handleDocumentClick)
  
  // 停止实时通话
  stopVoiceCall()
  
  // 停止按住说话模式的语音识别
  if (speechRecognition) {
    speechRecognition.abort()
  }
  
  // 停止所有语音播放
  stopSpeaking()
})
</script>

<style scoped>
/* 音色选择器样式 */
.voice-selector-wrapper {
  position: relative;
  display: inline-block;
}

.voice-selector-btn {
  background: var(--card);
  border: 1px solid var(--border);
  padding: 6px 12px;
  border-radius: var(--r-md);
  cursor: pointer;
  font-size: 12px;
  color: var(--text);
  transition: all 0.2s ease;
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.voice-selector-btn:hover {
  background: var(--card-2);
  border-color: var(--primary);
}

.voice-selector-dropdown {
  position: absolute;
  top: calc(100% + 8px);
  left: 0;
  right: 0;
  min-width: 280px;
  max-width: 400px;
  max-height: 400px;
  background: var(--card);
  border: 1px solid var(--border);
  border-radius: var(--r-md);
  box-shadow: var(--shadow-lg);
  z-index: 1000;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.voice-selector-header {
  padding: 12px 16px;
  border-bottom: 1px solid var(--border);
  font-size: 13px;
  font-weight: 600;
  color: var(--text);
  background: var(--card-2);
}

.voice-list {
  overflow-y: auto;
  max-height: 350px;
  scrollbar-width: thin;
  scrollbar-color: var(--border) transparent;
}

.voice-list::-webkit-scrollbar {
  width: 6px;
}

.voice-list::-webkit-scrollbar-track {
  background: transparent;
}

.voice-list::-webkit-scrollbar-thumb {
  background: var(--border);
  border-radius: 3px;
}

.voice-item {
  padding: 12px 16px;
  transition: all 0.2s ease;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  border-bottom: 1px solid var(--border);
}

.voice-info {
  flex: 1;
  display: flex;
  align-items: center;
  gap: 12px;
  cursor: pointer;
  min-width: 0;
}

.voice-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

.voice-test-btn {
  padding: 4px 6px;
  font-size: 14px;
  background: var(--card-2);
  border: 1px solid var(--border);
  border-radius: var(--r-sm);
  cursor: pointer;
  transition: all 0.2s ease;
}

.voice-test-btn:hover {
  background: var(--card);
  border-color: var(--primary);
}

.voice-item:last-child {
  border-bottom: none;
}

.voice-item:hover {
  background: var(--card-2);
}

.voice-item.selected {
  background: color-mix(in oklab, var(--primary) 15%, transparent);
  border-left: 3px solid var(--primary);
  padding-left: 13px;
}

.voice-item.empty {
  cursor: default;
  color: var(--muted);
  justify-content: center;
}

.voice-item.empty:hover {
  background: transparent;
}

.voice-name {
  flex: 1;
  font-size: 13px;
  font-weight: 500;
  color: var(--text);
  text-align: left;
}

.voice-lang {
  font-size: 11px;
  color: var(--muted);
  padding: 2px 6px;
  background: var(--card-2);
  border-radius: var(--r-sm);
}

.voice-check {
  color: var(--primary);
  font-weight: bold;
  font-size: 14px;
}

.chat-page {
  height: calc(100vh - 60px);
  padding: 20px;
  box-sizing: border-box;
  background: transparent;
}


.chat-wrap {
  max-width: 1400px;
  margin: 0 auto;
  height: 100%;
  display: flex;
  gap: 20px;
}

/* 通用卡片 */
.card {
  background: linear-gradient(180deg, rgba(255,255,255,.02), transparent), var(--card);
  border: 1px solid var(--border);
  border-radius: var(--r-lg);
  box-shadow: var(--shadow-md);
  overflow: hidden;
  backdrop-filter: blur(10px);
}

/* 左侧 */
.sidebar {
  width: 280px;
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.sidebar-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 18px;
  border-bottom: 1px solid var(--border);
  background: var(--card-2);
}

.sidebar-header h2 {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  color: var(--text);
}

.thread-list {
  flex: 1;
  overflow-y: auto;
  padding: 8px 0;
  scrollbar-width: thin;
  scrollbar-color: var(--border) transparent;
}

.thread-list::-webkit-scrollbar {
  width: 6px;
}

.thread-list::-webkit-scrollbar-track {
  background: transparent;
}

.thread-list::-webkit-scrollbar-thumb {
  background: var(--border);
  border-radius: 3px;
}

.thread-item {
  padding: 12px 18px;
  cursor: pointer;
  border-left: 3px solid transparent;
  transition: all 0.2s ease;
  position: relative;
}

.thread-item::before {
  content: '';
  position: absolute;
  left: 0;
  top: 0;
  bottom: 0;
  width: 0;
  background: var(--primary);
  opacity: 0.1;
  transition: width 0.2s ease;
}

.thread-item:hover {
  background: var(--card-2);
}

.thread-item:hover::before {
  width: 3px;
}

.thread-item.active {
  background: color-mix(in oklab, var(--primary) 12%, transparent);
  border-left-color: var(--primary);
}

.thread-item.active::before {
  width: 3px;
  opacity: 1;
}

.thread-title {
  font-size: 14px;
  font-weight: 500;
  margin-bottom: 6px;
  white-space: nowrap;
  text-overflow: ellipsis;
  overflow: hidden;
  color: var(--text);
}

.thread-meta {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 11px;
  color: var(--muted);
  gap: 8px;
}

/* 右侧主区域 */
.main {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.main-header {
  padding: 16px 20px;
  border-bottom: 1px solid var(--border);
  background: var(--card-2);
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 16px;
  flex-wrap: wrap;
  flex-shrink: 0; /* 防止被压缩 */
}


.main-title {
  font-size: 16px;
  font-weight: 600;
  display: flex;
  align-items: center;
  gap: 10px;
  color: var(--text);
}

.badge {
  display: inline-flex;
  align-items: center;
  padding: 4px 10px;
  height: 24px;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 500;
  border: 1px solid transparent;
}

.badge-agent {
  background: color-mix(in oklab, var(--primary) 20%, transparent);
  color: var(--primary);
  border-color: color-mix(in oklab, var(--primary) 40%, transparent);
}

.badge-local {
  background: color-mix(in oklab, var(--success) 20%, transparent);
  color: var(--success);
  border-color: color-mix(in oklab, var(--success) 40%, transparent);
}

.llm-config {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}

.llm-switch {
  display: inline-flex;
  align-items: center;
  font-size: 13px;
  color: var(--text);
  cursor: pointer;
  user-select: none;
}

.llm-switch input {
  margin-right: 6px;
  cursor: pointer;
  width: 16px;
  height: 16px;
}

.llm-hint {
  font-size: 11px;
  color: var(--muted);
  padding: 4px 8px;
  background: var(--card-2);
  border-radius: var(--r-sm);
}

.llm-hint.muted {
  color: var(--muted);
  opacity: 0.7;
}

/* 控件样式 */
.select {
  min-width: 140px;
  padding: 8px 12px;
  border-radius: var(--r-md);
  border: 1px solid var(--border);
  background: var(--input);
  color: var(--text);
  font: inherit;
  font-size: 13px;
  outline: none;
  transition: all 0.2s ease;
}

.select:focus {
  border-color: var(--primary);
  box-shadow: 0 0 0 3px rgba(106, 161, 255, 0.18);
}

.select:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.input.model-input {
  min-width: 280px;
  padding: 8px 12px;
  border-radius: var(--r-md);
  border: 1px solid var(--border);
  background: var(--input);
  color: var(--text);
  font: inherit;
  font-size: 13px;
  outline: none;
  transition: all 0.2s ease;
}

.input.model-input:focus {
  border-color: var(--primary);
  box-shadow: 0 0 0 3px rgba(106, 161, 255, 0.18);
}

.input.model-input::placeholder {
  color: var(--muted);
}

/* 消息区 */
.main-body {
  flex: 1;
  padding: 24px;
  background: var(--bg-soft);
  overflow-y: auto;
  scrollbar-width: thin;
  scrollbar-color: var(--border) transparent;
  min-height: 0; /* 允许flex子元素收缩 */
}

.main-body::-webkit-scrollbar {
  width: 8px;
}

.main-body::-webkit-scrollbar-track {
  background: transparent;
}

.main-body::-webkit-scrollbar-thumb {
  background: var(--border);
  border-radius: 4px;
}

.message-list {
  display: flex;
  flex-direction: column;
  gap: 20px;
  max-width: 900px;
  margin: 0 auto;
}

.msg {
  display: flex;
  gap: 12px;
  animation: fadeIn 0.3s ease;
}

@keyframes fadeIn {
  from {
    opacity: 0;
    transform: translateY(10px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.msg-user {
  flex-direction: row-reverse;
}

.msg-avatar {
  width: 36px;
  height: 36px;
  border-radius: 50%;
  background: linear-gradient(135deg, var(--primary), var(--primary-600));
  color: #fff;
  font-size: 13px;
  font-weight: 600;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  box-shadow: 0 4px 12px rgba(106, 161, 255, 0.3);
}

.msg-user .msg-avatar {
  background: linear-gradient(135deg, var(--muted), #6b7280);
  box-shadow: 0 4px 12px rgba(154, 164, 178, 0.3);
}

.msg-content {
  max-width: 75%;
  padding: 12px 16px;
  border-radius: var(--r-md);
  background: var(--card);
  border: 1px solid var(--border);
  box-shadow: var(--shadow-sm);
  word-break: break-word;
  position: relative;
}

.msg-user .msg-content {
  background: color-mix(in oklab, var(--primary) 15%, transparent);
  border-color: color-mix(in oklab, var(--primary) 30%, transparent);
}

.msg-text {
  font-size: 14px;
  line-height: 1.7;
  color: var(--text);
}

.msg-meta {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: 8px;
  gap: 8px;
}

.msg-time {
  font-size: 11px;
  color: var(--muted);
  opacity: 0.7;
  display: flex;
  align-items: center;
  gap: 4px;
}

.edited-badge {
  font-size: 10px;
  color: var(--muted);
  opacity: 0.7;
}

.edit-count {
  font-size: 10px;
  color: var(--muted);
  opacity: 0.6;
}

.msg-actions {
  display: flex;
  gap: 4px;
  opacity: 0;
  transition: opacity 0.2s ease;
}

.msg:hover .msg-actions {
  opacity: 1;
}

.btn-icon {
  background: none;
  border: none;
  padding: 4px 6px;
  cursor: pointer;
  font-size: 14px;
  border-radius: var(--r-sm);
  transition: all 0.2s ease;
  display: flex;
  align-items: center;
  justify-content: center;
}

.btn-icon:hover {
  background: var(--bg-2);
}

.btn-icon.danger:hover {
  background: color-mix(in oklab, var(--danger) 15%, transparent);
}

/* 编辑模式 */
.msg-edit {
  width: 100%;
}

.edit-textarea {
  width: 100%;
  padding: 8px 12px;
  border: 1px solid var(--border);
  border-radius: var(--r-md);
  background: var(--bg);
  color: var(--text);
  font-size: 14px;
  font-family: inherit;
  resize: vertical;
  min-height: 60px;
  box-sizing: border-box;
}

.edit-textarea:focus {
  outline: none;
  border-color: var(--primary);
  box-shadow: 0 0 0 2px color-mix(in oklab, var(--primary) 20%, transparent);
}

.edit-actions {
  display: flex;
  gap: 8px;
  margin-top: 8px;
}

.btn.small {
  padding: 6px 12px;
  font-size: 12px;
}

/* 建议卡片 */
.suggestions-section {
  padding: 20px;
  margin-bottom: 20px;
}

.suggestions-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;
}

.suggestions-header h3 {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  color: var(--text);
}

.suggestions-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.suggestion-card {
  display: flex;
  gap: 12px;
  padding: 12px 16px;
  background: var(--card);
  border: 1px solid var(--border);
  border-radius: var(--r-md);
  cursor: pointer;
  transition: all 0.2s ease;
}

.suggestion-card:hover {
  background: var(--card-2);
  border-color: var(--primary);
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
}

.suggestion-card.priority-5 {
  border-left: 4px solid var(--danger);
}

.suggestion-card.priority-4 {
  border-left: 4px solid var(--warning);
}

.suggestion-card.priority-3 {
  border-left: 4px solid var(--primary);
}

.suggestion-card.priority-2 {
  border-left: 4px solid var(--muted);
}

.suggestion-icon {
  font-size: 24px;
  flex-shrink: 0;
}

.suggestion-content {
  flex: 1;
  min-width: 0;
}

.suggestion-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--text);
  margin-bottom: 4px;
}

.suggestion-text {
  font-size: 13px;
  color: var(--text);
  opacity: 0.8;
  line-height: 1.5;
  margin-bottom: 4px;
}

.suggestion-time {
  font-size: 11px;
  color: var(--muted);
  margin-top: 4px;
}

/* 底部输入区 */
.main-footer {
  border-top: 1px solid var(--border);
  padding: 16px 20px;
  background: var(--card-2);
  flex-shrink: 0; /* 防止被压缩 */
}

.tip {
  font-size: 12px;
  color: var(--muted);
  margin-bottom: 12px;
  padding: 8px 12px;
  background: var(--card);
  border-radius: var(--r-sm);
  border: 1px solid var(--border);
  opacity: 0.8;
}

.input-row {
  display: flex;
  align-items: flex-end;
  gap: 12px;
}

.textarea {
  flex: 1;
  resize: none;
  border-radius: var(--r-md);
  padding: 12px 16px;
  padding-right: 50px; /* 为语音按钮留出空间 */
  border: 1px solid var(--border);
  outline: none;
  font: inherit;
  font-size: 14px;
  background: var(--input);
  color: var(--text);
  line-height: 1.6;
  transition: all 0.2s ease;
  min-height: 60px;
  max-height: 200px;
}

.textarea::placeholder {
  color: var(--muted);
}

.textarea:focus {
  border-color: var(--primary);
  box-shadow: 0 0 0 3px rgba(106, 161, 255, 0.18);
}

/* 按钮 & 链接 */
.btn {
  border-radius: var(--r-md);
  border: 1px solid var(--border);
  padding: 10px 16px;
  background: var(--card);
  color: var(--text);
  cursor: pointer;
  font: inherit;
  font-size: 13px;
  font-weight: 500;
  transition: all 0.2s ease;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}

.btn.ghost {
  background: var(--card-2);
  border-color: var(--border);
}

.btn.ghost:hover {
  background: var(--card);
  border-color: var(--primary);
}

.btn.primary {
  background: var(--primary);
  border-color: var(--primary);
  color: #fff;
  box-shadow: 0 4px 12px rgba(106, 161, 255, 0.3);
}

.btn.primary:hover {
  background: var(--primary-600);
  box-shadow: 0 6px 18px rgba(106, 161, 255, 0.4);
  transform: translateY(-1px);
}

.btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
  transform: none !important;
}

.link {
  border: none;
  background: none;
  padding: 4px 8px;
  font-size: 11px;
  color: var(--primary);
  cursor: pointer;
  border-radius: var(--r-sm);
  transition: all 0.2s ease;
}

.link:hover {
  background: color-mix(in oklab, var(--primary) 15%, transparent);
}

.link.danger {
  color: var(--danger);
}

.link.danger:hover {
  background: color-mix(in oklab, var(--danger) 15%, transparent);
}

/* 空状态 */
.empty,
.empty-main {
  padding: 40px 20px;
  color: var(--muted);
  font-size: 14px;
  text-align: center;
}

.empty-main {
  padding: 60px 20px;
}

.empty-main p {
  margin: 0 0 16px 0;
  color: var(--text);
  font-size: 15px;
}

.empty-main ul {
  list-style: none;
  padding: 0;
  margin: 0;
  text-align: left;
  max-width: 500px;
  margin: 0 auto;
}

.empty-main li {
  padding: 10px 16px;
  margin: 8px 0;
  background: var(--card);
  border: 1px solid var(--border);
  border-radius: var(--r-md);
  color: var(--text);
  cursor: pointer;
  transition: all 0.2s ease;
}

.empty-main li:hover {
  background: var(--card-2);
  border-color: var(--primary);
  transform: translateX(4px);
}

.empty-main li::before {
  content: '💡 ';
  margin-right: 8px;
}

/* 响应式 */
@media (max-width: 1024px) {
  .chat-wrap {
    flex-direction: column;
    gap: 16px;
  }
  .sidebar {
    width: 100%;
    max-height: 300px;
  }
  .main-header {
    flex-direction: column;
    align-items: flex-start;
  }
  .llm-config {
    width: 100%;
    flex-direction: column;
    align-items: flex-start;
  }
  .input.model-input {
    width: 100%;
    min-width: auto;
  }
}

@media (max-width: 1024px) {
  .chat-wrap {
    flex-direction: column;
    gap: 16px;
  }
  .sidebar {
    width: 100%;
    max-height: 300px;
  }
  .main-header {
    flex-direction: column;
    align-items: flex-start;
  }
  .llm-config {
    width: 100%;
    flex-direction: column;
    align-items: flex-start;
  }
  .input.model-input {
    width: 100%;
    min-width: auto;
  }
  
  /* 优化底部输入区域 */
  .main-footer {
    flex-shrink: 0;
    z-index: 10;
    background: var(--card-2);
    border-top: 1px solid var(--border);
    padding: 10px 12px;
    border-radius: 0;
    position: relative;
  }
  
  .tip {
    font-size: 11px;
    padding: 6px 10px;
    margin-bottom: 10px;
    line-height: 1.5;
  }
  
  .input-row {
    gap: 8px;
  }
  
  .textarea {
    padding: 10px 14px;
    padding-right: 50px;
    font-size: 15px; /* 防止iOS自动缩放 */
    min-height: 44px;
    max-height: 150px;
    line-height: 1.5;
  }
  
  .btn.primary {
    padding: 10px 16px;
    min-width: 60px;
    font-size: 14px;
    flex-shrink: 0;
  }
  
}

/* 输入框包装器 */
.input-wrapper {
  flex: 1;
  position: relative;
  display: flex;
  align-items: flex-end;
}


/* 语音输入按钮 */
.voice-btn {
  position: absolute;
  right: 8px;
  bottom: 8px;
  width: 36px;
  height: 36px;
  border-radius: 50%;
  border: none;
  background: var(--card-2);
  color: var(--text);
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all 0.2s ease;
  z-index: 10;
}

.voice-btn:hover {
  background: var(--card);
  transform: scale(1.1);
}

.voice-btn:active {
  transform: scale(0.95);
}

.voice-btn.recording {
  background: var(--danger);
  color: white;
  animation: voice-pulse 1.5s ease-in-out infinite;
}

.voice-btn.error {
  background: var(--warning);
  color: white;
}

.voice-icon {
  font-size: 18px;
  line-height: 1;
}

@keyframes voice-pulse {
  0%, 100% {
    opacity: 1;
    transform: scale(1);
  }
  50% {
    opacity: 0.8;
    transform: scale(1.1);
  }
}

/* 语音识别状态提示 */
.voice-status {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
  margin-top: 8px;
  background: var(--card);
  border: 1px solid var(--border);
  border-radius: var(--r-sm);
  font-size: 13px;
  color: var(--text);
}

/* 实时通话状态提示 */
.voice-call-status {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 12px;
  margin-top: 8px;
  background: color-mix(in oklab, var(--primary) 15%, transparent);
  border: 2px solid var(--primary);
  border-radius: var(--r-md);
  font-size: 13px;
  color: var(--text);
  animation: pulse-border 2s ease-in-out infinite;
}

@keyframes pulse-border {
  0%, 100% {
    border-color: var(--primary);
    box-shadow: 0 0 0 0 color-mix(in oklab, var(--primary) 40%, transparent);
  }
  50% {
    border-color: var(--primary-600);
    box-shadow: 0 0 0 4px color-mix(in oklab, var(--primary) 20%, transparent);
  }
}

.voice-call-status > span:first-child {
  display: flex;
  align-items: center;
  gap: 8px;
  font-weight: 600;
  color: var(--primary);
}

.voice-call-transcript {
  padding: 6px 8px;
  background: var(--card);
  border-radius: var(--r-sm);
  font-size: 12px;
  color: var(--muted);
  font-style: italic;
}

.voice-call-processing {
  font-size: 12px;
  color: var(--muted);
  font-style: italic;
}

/* 实时通话按钮样式 */
.btn-voice-active {
  background: var(--danger) !important;
  box-shadow: 0 6px 18px rgba(255, 107, 107, 0.3) !important;
  animation: pulse-button 1.5s ease-in-out infinite;
}

@keyframes pulse-button {
  0%, 100% {
    transform: scale(1);
    box-shadow: 0 6px 18px rgba(255, 107, 107, 0.3);
  }
  50% {
    transform: scale(1.02);
    box-shadow: 0 8px 24px rgba(255, 107, 107, 0.4);
  }
}

/* 权限被拒绝状态 */
.voice-btn.permission-denied {
  background: var(--warning);
  color: white;
}

.voice-btn.permission-denied:hover {
  background: color-mix(in oklab, var(--warning) 90%, black);
}

.voice-pulse {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--danger);
  animation: pulse-dot 1s ease-in-out infinite;
}

@keyframes pulse-dot {
  0%, 100% {
    opacity: 1;
    transform: scale(1);
  }
  50% {
    opacity: 0.5;
    transform: scale(1.5);
  }
}
</style>
