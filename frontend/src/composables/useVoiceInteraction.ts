/**
 * 语音交互组合式函数
 * 统一管理语音输入、语音助手、语音笔记等功能
 */
import { ref, onMounted, onUnmounted } from 'vue'
import {
  createContinuousVoiceInput,
  createVoiceAssistant,
  createVoiceNote,
  parseVoiceCommandEnhanced,
  executeVoiceCommandEnhanced,
  VoiceCommandMode
} from '../utils/voice-enhanced'
import { isSpeechRecognitionSupported, requestMicrophonePermission } from '../utils/speech'
import { isSpeechSynthesisSupported } from '../utils/tts'
import { useRouter } from 'vue-router'
import { api } from '../api/api'

export function useVoiceInteraction() {
  const router = useRouter()

  // 语音输入状态
  const voiceInputState = ref({
    isRecording: false,
    isProcessing: false,
    transcript: '',
    interimTranscript: '',
    error: null as string | null
  })

  // 语音助手状态
  const voiceAssistantState = ref({
    isActive: false,
    isListening: false,
    isSpeaking: false,
    conversationHistory: [] as Array<{ role: 'user' | 'assistant', content: string }>
  })

  // 语音笔记状态
  const voiceNoteState = ref({
    isRecording: false,
    content: '',
    segments: [] as string[]
  })

  // 支持状态
  const speechSupported = ref(false)
  const ttsSupported = ref(false)
  const microphonePermission = ref<'granted' | 'denied' | 'prompt'>('prompt')

  // 实例
  let voiceInputController: any = null
  let voiceAssistantController: any = null
  let voiceNoteController: any = null

  /**
   * 初始化
   */
  async function init() {
    speechSupported.value = isSpeechRecognitionSupported()
    ttsSupported.value = isSpeechSynthesisSupported()

    if (speechSupported.value) {
      // 检查麦克风权限
      try {
        const permission = await navigator.permissions.query({ name: 'microphone' as PermissionName })
        microphonePermission.value = permission.state as any
        permission.onchange = () => {
          microphonePermission.value = permission.state as any
        }
      } catch (error) {
        // 某些浏览器不支持权限查询
        console.log('无法查询麦克风权限状态')
      }
    }
  }

  /**
   * 请求麦克风权限
   */
  async function requestPermission(): Promise<boolean> {
    const granted = await requestMicrophonePermission()
    if (granted) {
      microphonePermission.value = 'granted'
    } else {
      microphonePermission.value = 'denied'
    }
    return granted
  }

  /**
   * 启动连续语音输入
   */
  async function startContinuousVoiceInput(options: {
    onResult?: (text: string) => void
    onCommand?: (command: any) => void
    autoExecute?: boolean
    commandMode?: string
  } = {}) {
    if (!speechSupported.value) {
      throw new Error('浏览器不支持语音识别')
    }

    if (microphonePermission.value !== 'granted') {
      const granted = await requestPermission()
      if (!granted) {
        throw new Error('需要麦克风权限')
      }
    }

    voiceInputState.value.isRecording = true
    voiceInputState.value.error = null

    voiceInputController = createContinuousVoiceInput({
      onResult: (text: string) => {
        voiceInputState.value.transcript = text
        if (options.onResult) {
          options.onResult(text)
        }
      },
      onInterimResult: (text: string) => {
        voiceInputState.value.interimTranscript = text
      },
      onCommand: (command: any, text: string) => {
        if (options.onCommand) {
          options.onCommand(command)
        }
      },
      onError: (error: string) => {
        voiceInputState.value.error = error
        voiceInputState.value.isRecording = false
      },
      onStart: () => {
        voiceInputState.value.isRecording = true
      },
      onEnd: () => {
        voiceInputState.value.isRecording = false
      },
      autoExecute: options.autoExecute || false,
      commandMode: options.commandMode || VoiceCommandMode.AUTO
    })

    await voiceInputController.start()
  }

  /**
   * 停止连续语音输入
   */
  function stopContinuousVoiceInput() {
    if (voiceInputController) {
      voiceInputController.stop()
      voiceInputState.value.isRecording = false
    }
  }

  /**
   * 启动语音助手模式
   */
  async function startVoiceAssistant(options: {
    provider?: string
    model?: string
    threadId?: number
  } = {}) {
    if (!speechSupported.value || !ttsSupported.value) {
      throw new Error('需要语音识别和语音合成支持')
    }

    if (microphonePermission.value !== 'granted') {
      const granted = await requestPermission()
      if (!granted) {
        throw new Error('需要麦克风权限')
      }
    }

    voiceAssistantState.value.isActive = true
    voiceAssistantState.value.isListening = true

    voiceAssistantController = createVoiceAssistant({
      onUserInput: (text: string) => {
        voiceAssistantState.value.isListening = false
      },
      onAssistantResponse: (text: string) => {
        voiceAssistantState.value.isSpeaking = true
        voiceAssistantState.value.isListening = false
        // 语音播放完成后恢复监听
        setTimeout(() => {
          voiceAssistantState.value.isSpeaking = false
          voiceAssistantState.value.isListening = true
        }, text.length * 100) // 估算播放时间
      },
      onError: (error: string) => {
        voiceAssistantState.value.isActive = false
        voiceAssistantState.value.isListening = false
        console.error('语音助手错误:', error)
      },
      provider: options.provider,
      model: options.model,
      threadId: options.threadId
    })

    await voiceAssistantController.start()
  }

  /**
   * 停止语音助手
   */
  function stopVoiceAssistant() {
    if (voiceAssistantController) {
      voiceAssistantController.stop()
      voiceAssistantState.value.isActive = false
      voiceAssistantState.value.isListening = false
      voiceAssistantState.value.isSpeaking = false
    }
  }

  /**
   * 启动语音笔记
   */
  async function startVoiceNote(options: {
    autoSave?: boolean
    onNoteCreated?: (note: any) => void
  } = {}) {
    if (!speechSupported.value) {
      throw new Error('浏览器不支持语音识别')
    }

    if (microphonePermission.value !== 'granted') {
      const granted = await requestPermission()
      if (!granted) {
        throw new Error('需要麦克风权限')
      }
    }

    voiceNoteState.value.isRecording = true
    voiceNoteState.value.content = ''

    voiceNoteController = createVoiceNote({
      onNoteCreated: (note: any) => {
        if (options.onNoteCreated) {
          options.onNoteCreated(note)
        }
        // 跳转到笔记页面
        router.push('/notes')
      },
      onError: (error: string) => {
        voiceNoteState.value.isRecording = false
        console.error('语音笔记错误:', error)
      },
      autoSave: options.autoSave !== false
    })

    await voiceNoteController.start()
  }

  /**
   * 停止语音笔记
   */
  async function stopVoiceNote(save: boolean = true) {
    if (voiceNoteController) {
      voiceNoteController.stop()
      voiceNoteState.value.isRecording = false

      if (save) {
        const note = await voiceNoteController.save()
        if (note) {
          router.push('/notes')
        }
      }
    }
  }

  /**
   * 解析并执行语音指令
   */
  async function parseAndExecuteCommand(text: string) {
    const command = parseVoiceCommandEnhanced(text)
    if (command.type && command.confidence > 0.7) {
      const result = await executeVoiceCommandEnhanced(command)
      return result
    }
    return { success: false, message: '未识别到有效指令' }
  }

  onMounted(() => {
    init()
  })

  onUnmounted(() => {
    stopContinuousVoiceInput()
    stopVoiceAssistant()
    if (voiceNoteController) {
      voiceNoteController.stop()
    }
  })

  return {
    // 状态
    voiceInputState,
    voiceAssistantState,
    voiceNoteState,
    speechSupported,
    ttsSupported,
    microphonePermission,

    // 方法
    requestPermission,
    startContinuousVoiceInput,
    stopContinuousVoiceInput,
    startVoiceAssistant,
    stopVoiceAssistant,
    startVoiceNote,
    stopVoiceNote,
    parseAndExecuteCommand
  }
}

