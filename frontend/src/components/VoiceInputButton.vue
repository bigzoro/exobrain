<template>
  <button
    class="voice-input-btn"
    :class="{
      'recording': isRecording,
      'error': hasError,
      'permission-denied': microphonePermission === 'denied'
    }"
    @click="handleClick"
    :title="buttonTitle"
    :disabled="!speechSupported || microphonePermission === 'denied'"
  >
    <span v-if="isRecording" class="voice-icon recording">🎤</span>
    <span v-else-if="hasError || microphonePermission === 'denied'" class="voice-icon error">⚠️</span>
    <span v-else class="voice-icon">🎙️</span>
    <span v-if="showLabel" class="voice-label">{{ label }}</span>
  </button>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useVoiceInteraction } from '../composables/useVoiceInteraction'

const props = defineProps({
  mode: {
    type: String,
    default: 'input', // 'input' | 'assistant' | 'note'
    validator: (v) => ['input', 'assistant', 'note'].includes(v)
  },
  showLabel: {
    type: Boolean,
    default: false
  },
  autoExecute: {
    type: Boolean,
    default: false
  },
  onResult: {
    type: Function,
    default: null
  }
})

const emit = defineEmits(['result', 'command', 'error', 'start', 'stop'])

const {
  speechSupported,
  microphonePermission,
  voiceInputState,
  voiceAssistantState,
  voiceNoteState,
  startContinuousVoiceInput,
  stopContinuousVoiceInput,
  startVoiceAssistant,
  stopVoiceAssistant,
  startVoiceNote,
  stopVoiceNote,
  requestPermission
} = useVoiceInteraction()

const isRecording = computed(() => {
  if (props.mode === 'input') return voiceInputState.value.isRecording
  if (props.mode === 'assistant') return voiceAssistantState.value.isActive
  if (props.mode === 'note') return voiceNoteState.value.isRecording
  return false
})

const hasError = computed(() => {
  return voiceInputState.value.error !== null
})

const label = computed(() => {
  if (props.mode === 'input') return '语音输入'
  if (props.mode === 'assistant') return '语音助手'
  if (props.mode === 'note') return '语音笔记'
  return '语音'
})

const buttonTitle = computed(() => {
  if (microphonePermission.value === 'denied') {
    return '点击授权麦克风权限'
  }
  if (isRecording.value) {
    return '点击停止'
  }
  return `点击开始${label.value}`
})

async function handleClick() {
  if (microphonePermission.value === 'denied') {
    await requestPermission()
    return
  }

  if (isRecording.value) {
    // 停止
    if (props.mode === 'input') {
      stopContinuousVoiceInput()
    } else if (props.mode === 'assistant') {
      stopVoiceAssistant()
    } else if (props.mode === 'note') {
      await stopVoiceNote(true)
    }
    emit('stop')
  } else {
    // 开始
    try {
      emit('start')
      
      if (props.mode === 'input') {
        await startContinuousVoiceInput({
          onResult: (text) => {
            if (props.onResult) {
              props.onResult(text)
            }
            emit('result', text)
          },
          onCommand: (command) => {
            emit('command', command)
          },
          autoExecute: props.autoExecute
        })
      } else if (props.mode === 'assistant') {
        await startVoiceAssistant()
      } else if (props.mode === 'note') {
        await startVoiceNote({
          onNoteCreated: (note) => {
            emit('result', note)
          }
        })
      }
    } catch (error) {
      emit('error', error.message || '启动失败')
    }
  }
}

onMounted(() => {
  // 监听语音输入结果
  if (props.mode === 'input') {
    // 可以添加其他初始化逻辑
  }
})
</script>

<style scoped>
.voice-input-btn {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 8px 12px;
  background: var(--card, #fff);
  border: 1px solid var(--border, #ddd);
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.2s;
  font-size: 14px;
}

.voice-input-btn:hover:not(:disabled) {
  background: var(--card-2, #f5f5f5);
  border-color: var(--primary, #007bff);
}

.voice-input-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.voice-input-btn.recording {
  background: var(--danger, #ff4444);
  border-color: var(--danger, #ff4444);
  color: white;
  animation: pulse 1.5s ease-in-out infinite;
}

.voice-input-btn.error {
  border-color: var(--danger, #ff4444);
}

.voice-input-btn.permission-denied {
  border-color: var(--warning, #ffaa00);
}

.voice-icon {
  font-size: 18px;
  line-height: 1;
}

.voice-icon.recording {
  animation: pulse 1s ease-in-out infinite;
}

.voice-label {
  font-size: 14px;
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

