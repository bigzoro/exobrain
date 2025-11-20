/**
 * 增强的语音交互工具
 * 支持连续语音输入、语音指令扩展、语音助手模式、语音笔记等
 */
import { 
  createSpeechRecognition, 
  isSpeechRecognitionSupported,
  requestMicrophonePermission,
  checkMicrophonePermission
} from './speech'
import { 
  speakText, 
  stopSpeaking,
  isSpeechSynthesisSupported 
} from './tts'
import { api } from '../api/api'

// 语音指令模式
export const VoiceCommandMode = {
  AUTO: 'auto',        // 自动识别指令
  MANUAL: 'manual',    // 手动触发指令
  DISABLED: 'disabled' // 禁用指令识别
} as const

// 语音输入状态
export interface VoiceInputState {
  isRecording: boolean
  isProcessing: boolean
  transcript: string
  interimTranscript: string
  error: string | null
}

// 语音助手状态
export interface VoiceAssistantState {
  isActive: boolean
  isListening: boolean
  isSpeaking: boolean
  conversationHistory: Array<{ role: 'user' | 'assistant', content: string }>
}

/**
 * 扩展的语音指令集
 */
const extendedVoiceCommands = {
  // 创建提醒
  createReminder: {
    patterns: [/提醒|记一下|记住|设置提醒|帮我记/],
    extractTime: (text: string) => {
      // 提取时间信息
      const timePatterns = [
        { pattern: /(\d{1,2})[点时](\d{1,2})?/, extract: (m: RegExpMatchArray) => ({ hour: parseInt(m[1]), minute: m[2] ? parseInt(m[2]) : 0 }) },
        { pattern: /明天/, extract: () => ({ day: 'tomorrow' }) },
        { pattern: /后天/, extract: () => ({ day: 'dayAfterTomorrow' }) },
        { pattern: /今天/, extract: () => ({ day: 'today' }) },
        { pattern: /下周/, extract: () => ({ day: 'nextWeek' }) },
        { pattern: /(\d+)小时后/, extract: (m: RegExpMatchArray) => ({ hoursLater: parseInt(m[1]) }) },
        { pattern: /(\d+)分钟后/, extract: (m: RegExpMatchArray) => ({ minutesLater: parseInt(m[1]) }) }
      ]
      
      const params: any = {}
      for (const { pattern, extract } of timePatterns) {
        const match = text.match(pattern)
        if (match) {
          Object.assign(params, extract(match))
        }
      }
      return params
    }
  },
  
  // 创建笔记
  createNote: {
    patterns: [/笔记|记录|记下|写一下/],
    extractContent: (text: string) => {
      return text.replace(/笔记|记录|记下|写一下/, '').trim()
    }
  },
  
  // 查询提醒
  queryReminders: {
    patterns: [/提醒|待办|安排|计划/],
    extractQuery: (text: string) => {
      if (/今天/.test(text)) return { date: 'today' }
      if (/明天/.test(text)) return { date: 'tomorrow' }
      if (/本周|这周/.test(text)) return { date: 'thisWeek' }
      return {}
    }
  },
  
  // 查询联系人
  queryPerson: {
    patterns: [/找|查|联系|约|见|给/],
    extractName: (text: string) => {
      // 简单的名字提取（实际应该用NLP）
      const match = text.match(/(?:找|查|联系|约|见|给)(.{1,10}?)(?:的|电话|微信|信息|生日)/)
      return match ? match[1].trim() : null
    }
  },
  
  // 搜索
  search: {
    patterns: [/搜索|查找|找一下|搜/],
    extractQuery: (text: string) => {
      return text.replace(/搜索|查找|找一下|搜/, '').trim()
    }
  }
}

/**
 * 解析语音指令（增强版）
 */
export function parseVoiceCommandEnhanced(text: string) {
  const command: any = {
    type: null,
    action: null,
    params: {},
    confidence: 0
  }

  // 检测创建提醒
  if (extendedVoiceCommands.createReminder.patterns.some(p => p.test(text))) {
    command.type = 'reminder'
    command.action = 'create'
    command.confidence = 0.9
    const timeParams = extendedVoiceCommands.createReminder.extractTime(text)
    command.params = {
      ...timeParams,
      text: text.replace(/提醒|记一下|记住|设置提醒|帮我记/, '').trim()
    }
    return command
  }

  // 检测创建笔记
  if (extendedVoiceCommands.createNote.patterns.some(p => p.test(text))) {
    command.type = 'note'
    command.action = 'create'
    command.confidence = 0.9
    command.params = {
      content: extendedVoiceCommands.createNote.extractContent(text)
    }
    return command
  }

  // 检测查询提醒
  if (extendedVoiceCommands.queryReminders.patterns.some(p => p.test(text))) {
    command.type = 'reminder'
    command.action = 'query'
    command.confidence = 0.8
    command.params = extendedVoiceCommands.queryReminders.extractQuery(text)
    return command
  }

  // 检测查询联系人
  if (extendedVoiceCommands.queryPerson.patterns.some(p => p.test(text))) {
    command.type = 'person'
    command.action = 'query'
    command.confidence = 0.7
    const name = extendedVoiceCommands.queryPerson.extractName(text)
    if (name) {
      command.params = { name }
    }
    return command
  }

  // 检测搜索
  if (extendedVoiceCommands.search.patterns.some(p => p.test(text))) {
    command.type = 'search'
    command.action = 'search'
    command.confidence = 0.8
    command.params = {
      query: extendedVoiceCommands.search.extractQuery(text)
    }
    return command
  }

  return command
}

/**
 * 执行语音指令（增强版）
 */
export async function executeVoiceCommandEnhanced(command: any) {
  try {
    switch (command.type) {
      case 'reminder':
        if (command.action === 'create') {
          const when = parseReminderTimeEnhanced(command.params)
          if (when) {
            await api.createReminder({
              text: command.params.text || '语音提醒',
              when_at: when.toISOString()
            })
            return { success: true, message: `提醒已创建：${command.params.text}` }
          }
        } else if (command.action === 'query') {
          const reminders = await api.listReminders()
          // 根据params过滤
          let filtered = reminders || []
          if (command.params.date === 'today') {
            const today = new Date()
            today.setHours(0, 0, 0, 0)
            const tomorrow = new Date(today)
            tomorrow.setDate(tomorrow.getDate() + 1)
            filtered = filtered.filter((r: any) => {
              const when = new Date(r.when_at)
              return when >= today && when < tomorrow
            })
          }
          return { 
            success: true, 
            message: `找到 ${filtered.length} 个提醒`,
            data: filtered 
          }
        }
        break

      case 'note':
        if (command.action === 'create') {
          await api.createNote({
            title: '语音笔记',
            raw: command.params.content,
            clean: command.params.content
          })
          return { success: true, message: '笔记已创建' }
        }
        break

      case 'person':
        if (command.action === 'query') {
          const people = await api.peopleSearch(`?q=${encodeURIComponent(command.params.name)}`)
          if (people && people.length > 0) {
            const person = people[0]
            return { 
              success: true, 
              message: `找到联系人：${person.name}`,
              data: person 
            }
          }
          return { success: false, message: '未找到联系人' }
        }
        break

      case 'search':
        if (command.action === 'search') {
          window.dispatchEvent(new CustomEvent('voice-search', {
            detail: { query: command.params.query }
          }))
          return { success: true, message: `正在搜索：${command.params.query}` }
        }
        break
    }

    return { success: false, message: '未知指令' }
  } catch (error: any) {
    console.error('执行语音指令失败:', error)
    return { success: false, message: error.message || '执行失败' }
  }
}

/**
 * 解析提醒时间（增强版）
 */
function parseReminderTimeEnhanced(params: any): Date | null {
  const now = new Date()
  const when = new Date(now)

  // 处理相对时间
  if (params.hoursLater) {
    when.setHours(when.getHours() + params.hoursLater)
    if (params.hour !== undefined) {
      when.setHours(params.hour, params.minute || 0, 0, 0)
    }
    return when
  }

  if (params.minutesLater) {
    when.setMinutes(when.getMinutes() + params.minutesLater)
    return when
  }

  // 处理日期
  if (params.day === 'tomorrow') {
    when.setDate(when.getDate() + 1)
  } else if (params.day === 'dayAfterTomorrow') {
    when.setDate(when.getDate() + 2)
  } else if (params.day === 'nextWeek') {
    when.setDate(when.getDate() + 7)
  }

  // 处理时间
  if (params.hour !== undefined) {
    when.setHours(params.hour, params.minute || 0, 0, 0)
  } else {
    // 默认时间：1小时后
    when.setHours(when.getHours() + 1)
  }

  return when
}

/**
 * 创建连续语音输入实例
 */
export function createContinuousVoiceInput(callbacks: {
  onResult?: (text: string) => void
  onInterimResult?: (text: string) => void
  onCommand?: (command: any, text: string) => void
  onError?: (error: string) => void
  onStart?: () => void
  onEnd?: () => void
  autoExecute?: boolean
  commandMode?: string
}) {
  const {
    onResult = () => {},
    onInterimResult = () => {},
    onCommand = null,
    onError = () => {},
    onStart = () => {},
    onEnd = () => {},
    autoExecute = false,
    commandMode = VoiceCommandMode.AUTO
  } = callbacks

  let recognition: any = null
  let finalText = ''
  let segments: string[] = []

  const controller = {
    start: async () => {
      if (recognition && recognition.isRecognizing()) {
        return
      }

      // 检查权限
      const permission = await checkMicrophonePermission()
      if (permission !== 'granted') {
        const granted = await requestMicrophonePermission()
        if (!granted) {
          onError('麦克风权限未授予')
          return
        }
      }

      recognition = createSpeechRecognition({
        onResult: (text: string) => {
          finalText = text
          
          // 自动分段
          const newSegments = autoSegmentText(text)
          if (newSegments.length > segments.length) {
            // 有新段落
            const newSegment = newSegments[newSegments.length - 1]
            segments = newSegments
            
            // 触发结果回调
            onResult(newSegment)
            
            // 尝试识别指令
            if (commandMode === VoiceCommandMode.AUTO && (onCommand || autoExecute)) {
              const command = parseVoiceCommandEnhanced(newSegment)
              if (command.type && command.confidence > 0.7) {
                if (onCommand) {
                  onCommand(command, newSegment)
                }
                if (autoExecute) {
                  executeVoiceCommandEnhanced(command).then(result => {
                    if (result.success) {
                      // 语音播报结果
                      if (isSpeechSynthesisSupported()) {
                        speakText(result.message)
                      }
                    }
                  })
                }
              }
            }
          }
        },
        onInterimResult: (text: string) => {
          onInterimResult(text)
        },
        onError: (error: any) => {
          onError(typeof error === 'string' ? error : error.message || '未知错误')
        },
        onStart: () => {
          segments = []
          finalText = ''
          onStart()
        },
        onEnd: () => {
          onEnd()
        },
        continuous: true
      })

      recognition.start()
    },

    stop: () => {
      if (recognition && recognition.isRecognizing()) {
        recognition.stop()
      }
    },

    abort: () => {
      if (recognition && recognition.isRecognizing()) {
        recognition.abort()
      }
    },

    isRecognizing: () => {
      return recognition ? recognition.isRecognizing() : false
    },

    getTranscript: () => finalText,
    getSegments: () => segments
  }

  return controller
}

/**
 * 自动分段文本
 */
function autoSegmentText(text: string): string[] {
  // 使用标点符号分段
  const segments = text.split(/[。！？\n]/).filter(s => s.trim())
  
  // 如果没有标点，按停顿时间或长度分段
  if (segments.length <= 1 && text.length > 30) {
    // 每30字一段
    const chunks: string[] = []
    for (let i = 0; i < text.length; i += 30) {
      chunks.push(text.slice(i, i + 30))
    }
    return chunks
  }

  return segments
}

/**
 * 创建语音助手模式
 */
export function createVoiceAssistant(callbacks: {
  onUserInput?: (text: string) => void
  onAssistantResponse?: (text: string) => void
  onError?: (error: string) => void
  provider?: string
  model?: string
  threadId?: number
}) {
  const {
    onUserInput = () => {},
    onAssistantResponse = () => {},
    onError = () => {},
    provider = '',
    model = '',
    threadId = 0
  } = callbacks

  let isActive = false
  let recognition: any = null
  let conversationHistory: Array<{ role: 'user' | 'assistant', content: string }> = []

  const assistant = {
    start: async () => {
      if (isActive) return

      const permission = await checkMicrophonePermission()
      if (permission !== 'granted') {
        const granted = await requestMicrophonePermission()
        if (!granted) {
          onError('麦克风权限未授予')
          return
        }
      }

      isActive = true
      conversationHistory = []

      recognition = createSpeechRecognition({
        onResult: async (text: string) => {
          if (!text.trim()) return

          onUserInput(text)
          conversationHistory.push({ role: 'user', content: text })

          // 调用AI助手
          try {
            const response = await api.chatAgent(text, provider || '', model || '', threadId || 0)
            const assistantText = response.content || response.text || '抱歉，我无法理解'
            
            onAssistantResponse(assistantText)
            conversationHistory.push({ role: 'assistant', content: assistantText })

            // 语音播报回复
            if (isSpeechSynthesisSupported()) {
              speakText(assistantText)
            }
          } catch (error: any) {
            onError(error.message || 'AI助手响应失败')
          }
        },
        onError: (error: any) => {
          onError(typeof error === 'string' ? error : error.message || '未知错误')
        },
        continuous: true
      })

      recognition.start()
    },

    stop: () => {
      isActive = false
      if (recognition && recognition.isRecognizing()) {
        recognition.stop()
      }
      stopSpeaking()
    },

    isActive: () => isActive,
    getHistory: () => conversationHistory
  }

  return assistant
}

/**
 * 创建语音笔记功能
 */
export function createVoiceNote(callbacks: {
  onNoteCreated?: (note: any) => void
  onError?: (error: string) => void
  autoSave?: boolean
}) {
  const {
    onNoteCreated = () => {},
    onError = () => {},
    autoSave = true
  } = callbacks

  let recognition: any = null
  let noteContent = ''
  let segments: string[] = []

  const voiceNote = {
    start: async () => {
      const permission = await checkMicrophonePermission()
      if (permission !== 'granted') {
        const granted = await requestMicrophonePermission()
        if (!granted) {
          onError('麦克风权限未授予')
          return
        }
      }

      noteContent = ''
      segments = []

      recognition = createSpeechRecognition({
        onResult: (text: string) => {
          const newSegments = autoSegmentText(text)
          if (newSegments.length > segments.length) {
            const newSegment = newSegments[newSegments.length - 1]
            segments = newSegments
            noteContent += newSegment + '\n'

            // 自动保存（每3段保存一次）
            if (autoSave && segments.length % 3 === 0) {
              voiceNote.save()
            }
          }
        },
        onError: (error: any) => {
          onError(typeof error === 'string' ? error : error.message || '未知错误')
        },
        continuous: true
      })

      recognition.start()
    },

    stop: () => {
      if (recognition && recognition.isRecognizing()) {
        recognition.stop()
      }
    },

    save: async () => {
      if (!noteContent.trim()) {
        return null
      }

      try {
        const note = await api.createNote({
          title: `语音笔记 ${new Date().toLocaleString()}`,
          raw: noteContent.trim(),
          clean: noteContent.trim()
        })
        onNoteCreated(note)
        noteContent = ''
        segments = []
        return note
      } catch (error: any) {
        onError(error.message || '保存笔记失败')
        return null
      }
    },

    getContent: () => noteContent,
    getSegments: () => segments
  }

  return voiceNote
}

