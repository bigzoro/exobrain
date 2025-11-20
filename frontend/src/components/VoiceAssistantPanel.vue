<template>
  <div v-if="isActive" class="voice-assistant-panel">
    <div class="assistant-header">
      <div class="assistant-status">
        <span v-if="isListening" class="status-indicator listening">🎤 正在聆听</span>
        <span v-else-if="isSpeaking" class="status-indicator speaking">🔊 正在回答</span>
        <span v-else class="status-indicator idle">⏸️ 待机</span>
      </div>
      <button class="close-btn" @click="stop">✕</button>
    </div>
    
    <div class="assistant-content">
      <div v-if="conversationHistory.length === 0" class="empty-state">
        <p>语音助手已启动</p>
        <p class="hint">直接说话即可开始对话</p>
      </div>
      
      <div v-else class="conversation">
        <div
          v-for="(msg, index) in conversationHistory"
          :key="index"
          class="message"
          :class="msg.role"
        >
          <div class="message-avatar">
            {{ msg.role === 'user' ? '我' : 'AI' }}
          </div>
          <div class="message-content">
            {{ msg.content }}
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useVoiceInteraction } from '../composables/useVoiceInteraction'

const props = defineProps({
  provider: String,
  model: String,
  threadId: Number
})

const emit = defineEmits(['close'])

const {
  voiceAssistantState,
  startVoiceAssistant,
  stopVoiceAssistant
} = useVoiceInteraction()

const isActive = computed(() => voiceAssistantState.value.isActive)
const isListening = computed(() => voiceAssistantState.value.isListening)
const isSpeaking = computed(() => voiceAssistantState.value.isSpeaking)
const conversationHistory = computed(() => voiceAssistantState.value.conversationHistory)

async function start() {
  try {
    await startVoiceAssistant({
      provider: props.provider,
      model: props.model,
      threadId: props.threadId
    })
  } catch (error) {
    console.error('启动语音助手失败:', error)
    alert('启动语音助手失败: ' + (error?.message || String(error)))
  }
}

function stop() {
  stopVoiceAssistant()
  emit('close')
}

// 暴露方法供父组件调用
defineExpose({
  start,
  stop
})
</script>

<style scoped>
.voice-assistant-panel {
  position: fixed;
  bottom: 80px;
  right: 20px;
  width: 360px;
  max-height: 500px;
  background: var(--card, #fff);
  border: 1px solid var(--border, #ddd);
  border-radius: 12px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.15);
  z-index: 1000;
  display: flex;
  flex-direction: column;
}

.assistant-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 16px;
  border-bottom: 1px solid var(--border, #ddd);
}

.assistant-status {
  display: flex;
  align-items: center;
  gap: 8px;
}

.status-indicator {
  font-size: 14px;
  font-weight: 500;
}

.status-indicator.listening {
  color: var(--primary, #007bff);
  animation: pulse 1.5s ease-in-out infinite;
}

.status-indicator.speaking {
  color: var(--success, #28a745);
}

.status-indicator.idle {
  color: var(--muted, #888);
}

.close-btn {
  width: 24px;
  height: 24px;
  border: none;
  background: none;
  cursor: pointer;
  font-size: 18px;
  color: var(--muted, #888);
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 4px;
  transition: background 0.2s;
}

.close-btn:hover {
  background: var(--card-2, #f5f5f5);
}

.assistant-content {
  flex: 1;
  overflow-y: auto;
  padding: 16px;
}

.empty-state {
  text-align: center;
  padding: 40px 20px;
  color: var(--muted, #888);
}

.empty-state .hint {
  font-size: 12px;
  margin-top: 8px;
}

.conversation {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.message {
  display: flex;
  gap: 8px;
  align-items: flex-start;
}

.message.user {
  flex-direction: row;
}

.message.assistant {
  flex-direction: row-reverse;
}

.message-avatar {
  width: 32px;
  height: 32px;
  border-radius: 50%;
  background: var(--primary, #007bff);
  color: white;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 12px;
  font-weight: 600;
  flex-shrink: 0;
}

.message.assistant .message-avatar {
  background: var(--success, #28a745);
}

.message-content {
  flex: 1;
  padding: 8px 12px;
  background: var(--card-2, #f5f5f5);
  border-radius: 8px;
  font-size: 14px;
  line-height: 1.5;
}

.message.assistant .message-content {
  background: var(--primary-light, #e7f3ff);
}

@keyframes pulse {
  0%, 100% {
    opacity: 1;
  }
  50% {
    opacity: 0.6;
  }
}
</style>

