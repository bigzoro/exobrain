/**
 * 语音指令组合式函数
 */
import { ref, onMounted, onUnmounted } from 'vue'
import {
  initVoiceRecognition,
  startVoiceRecognition,
  stopVoiceRecognition,
  enableWakeWordDetection,
  disableWakeWordDetection,
  recognizeOnce,
  isVoiceListening,
  isVoiceSupported
} from '../utils/voice-commands'

export function useVoiceCommands() {
  const listening = ref(false)
  const wakeWordEnabled = ref(false)
  const supported = ref(false)
  const error = ref(null)

  // 初始化
  onMounted(() => {
    supported.value = isVoiceSupported()
    if (supported.value) {
      const result = initVoiceRecognition()
      if (!result.success) {
        error.value = result.error
      }
    } else {
      error.value = '浏览器不支持语音识别'
    }
  })

  // 启动监听
  async function start() {
    if (!supported.value) {
      return { success: false, error: '浏览器不支持语音识别' }
    }

    try {
      const result = startVoiceRecognition()
      if (result.success) {
        listening.value = true
      }
      return result
    } catch (err) {
      error.value = err.message
      return { success: false, error: err.message }
    }
  }

  // 停止监听
  function stop() {
    const result = stopVoiceRecognition()
    if (result.success) {
      listening.value = false
      wakeWordEnabled.value = false
    }
    return result
  }

  // 启用唤醒词
  function enableWakeWord() {
    enableWakeWordDetection()
    wakeWordEnabled.value = true
    listening.value = true
  }

  // 禁用唤醒词
  function disableWakeWord() {
    disableWakeWordDetection()
    wakeWordEnabled.value = false
  }

  // 单次识别
  async function recognize() {
    if (!supported.value) {
      return { success: false, error: '浏览器不支持语音识别' }
    }

    try {
      const text = await recognizeOnce()
      return { success: true, text }
    } catch (err) {
      error.value = err.message
      return { success: false, error: err.message }
    }
  }

  // 监听状态变化
  const checkListening = () => {
    listening.value = isVoiceListening()
  }

  const interval = setInterval(checkListening, 1000)

  onUnmounted(() => {
    stop()
    if (interval) {
      clearInterval(interval)
    }
  })

  return {
    listening,
    wakeWordEnabled,
    supported,
    error,
    start,
    stop,
    enableWakeWord,
    disableWakeWord,
    recognize
  }
}

