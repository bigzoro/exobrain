/**
 * 增强的语音识别功能
 * 支持语音指令识别、连续输入、自动分段等
 */

import { createSpeechRecognition, isSpeechRecognitionSupported, requestMicrophonePermission } from './speech'
import { api } from '../api/api'

/**
 * 语音指令识别
 */
const voiceCommands = {
  // 提醒相关
  '提醒': /提醒|记一下|记住|设置提醒/,
  '明天': /明天/,
  '后天': /后天/,
  '今天': /今天/,
  '下周': /下周/,
  
  // 笔记相关
  '笔记': /笔记|记录|记下/,
  
  // 搜索相关
  '搜索': /搜索|查找|找一下/,
  
  // 时间相关
  '时间': /\d{1,2}[点时]|上午|下午|晚上|凌晨/,
  
  // 人物相关
  '人物': /给|和|与|找|约|见/
}

/**
 * 解析语音指令
 */
export function parseVoiceCommand(text) {
  const command = {
    type: null, // 'reminder' | 'note' | 'search'
    action: null,
    params: {}
  }

  // 检测提醒指令
  if (voiceCommands['提醒'].test(text)) {
    command.type = 'reminder'
    command.action = 'create'
    
    // 提取时间
    const timeMatch = text.match(/(\d{1,2})[点时](\d{1,2})?/)
    if (timeMatch) {
      command.params.hour = parseInt(timeMatch[1])
      command.params.minute = timeMatch[2] ? parseInt(timeMatch[2]) : 0
    }
    
    // 提取日期
    if (voiceCommands['明天'].test(text)) {
      command.params.day = 'tomorrow'
    } else if (voiceCommands['后天'].test(text)) {
      command.params.day = 'dayAfterTomorrow'
    } else if (voiceCommands['今天'].test(text)) {
      command.params.day = 'today'
    }
    
    // 提取内容（移除时间词）
    command.params.text = text
      .replace(voiceCommands['提醒'], '')
      .replace(voiceCommands['明天'], '')
      .replace(voiceCommands['后天'], '')
      .replace(voiceCommands['今天'], '')
      .replace(/\d{1,2}[点时]\d{1,2}?/, '')
      .trim()
  }
  // 检测笔记指令
  else if (voiceCommands['笔记'].test(text)) {
    command.type = 'note'
    command.action = 'create'
    command.params.text = text.replace(voiceCommands['笔记'], '').trim()
  }
  // 检测搜索指令
  else if (voiceCommands['搜索'].test(text)) {
    command.type = 'search'
    command.action = 'search'
    command.params.query = text.replace(voiceCommands['搜索'], '').trim()
  }

  return command
}

/**
 * 执行语音指令
 */
export async function executeVoiceCommand(command) {
  try {
    switch (command.type) {
      case 'reminder':
        if (command.action === 'create') {
          // 解析时间
          const when = parseReminderTime(command.params)
          if (when) {
            await api.createReminder({
              text: command.params.text || '语音提醒',
              when: when.toISOString()
            })
            return { success: true, message: '提醒已创建' }
          }
        }
        break
      
      case 'note':
        if (command.action === 'create') {
          await api.createNote({
            title: '语音笔记',
            raw: command.params.text
          })
          return { success: true, message: '笔记已创建' }
        }
        break
      
      case 'search':
        if (command.action === 'search') {
          // 触发搜索事件
          window.dispatchEvent(new CustomEvent('voice-search', {
            detail: { query: command.params.query }
          }))
          return { success: true, message: '正在搜索...' }
        }
        break
    }
    
    return { success: false, message: '未知指令' }
  } catch (error) {
    console.error('执行语音指令失败:', error)
    return { success: false, message: error.message }
  }
}

/**
 * 解析提醒时间
 */
function parseReminderTime(params) {
  const now = new Date()
  const when = new Date(now)

  // 处理日期
  if (params.day === 'tomorrow') {
    when.setDate(when.getDate() + 1)
  } else if (params.day === 'dayAfterTomorrow') {
    when.setDate(when.getDate() + 2)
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
 * 创建增强的语音识别实例
 */
export function createEnhancedSpeechRecognition(callbacks = {}) {
  const {
    onResult = () => {},
    onCommand = null, // 指令识别回调
    onInterimResult = () => {},
    onError = () => {},
    onStart = () => {},
    onEnd = () => {},
    autoExecute = false // 是否自动执行指令
  } = callbacks

  let recognition = null
  let finalText = ''

  const speechRecognition = createSpeechRecognition({
    onResult: (text) => {
      finalText = text
      onResult(text)

      // 尝试识别指令
      if (onCommand || autoExecute) {
        const command = parseVoiceCommand(text)
        if (command.type) {
          if (onCommand) {
            onCommand(command, text)
          }
          if (autoExecute) {
            executeVoiceCommand(command).then(result => {
              if (result.success) {
                // 显示成功提示
                console.log(result.message)
              }
            })
          }
        }
      }
    },
    onInterimResult: (text) => {
      onInterimResult(text)
    },
    onError,
    onStart,
    onEnd: (text) => {
      onEnd(text || finalText)
    },
    continuous: true // 连续识别
  })

  return speechRecognition
}

/**
 * 自动分段语音文本
 */
export function segmentVoiceText(text) {
  // 使用标点符号分段
  const segments = text.split(/[。！？\n]/).filter(s => s.trim())
  
  // 如果没有标点，按长度分段（每50字一段）
  if (segments.length === 0 || segments.length === 1) {
    const chunkSize = 50
    const chunks = []
    for (let i = 0; i < text.length; i += chunkSize) {
      chunks.push(text.slice(i, i + chunkSize))
    }
    return chunks
  }

  return segments
}

/**
 * 添加标点符号
 */
export function addPunctuation(text) {
  // 简单的标点添加规则
  let result = text

  // 在疑问词后添加问号
  result = result.replace(/(什么时候|哪里|谁|什么|怎么|为什么|多少)([^？。！])/g, '$1？$2')

  // 在句末添加句号（如果没有标点）
  result = result.replace(/([^。！？\n])(\n|$)/g, '$1。$2')

  return result
}

/**
 * 语音输入增强组件
 */
export async function startEnhancedVoiceInput(options = {}) {
  const {
    onResult = () => {},
    onCommand = null,
    autoExecute = false,
    showInterim = true
  } = options

  // 检查支持
  if (!isSpeechRecognitionSupported()) {
    throw new Error('浏览器不支持语音识别')
  }

  // 请求权限
  const hasPermission = await requestMicrophonePermission()
  if (!hasPermission) {
    throw new Error('需要麦克风权限')
  }

  // 创建语音识别实例
  const recognition = createEnhancedSpeechRecognition({
    onResult: (text) => {
      // 自动分段和添加标点
      const segmented = segmentVoiceText(text)
      const punctuated = segmented.map(addPunctuation).join('\n')
      onResult(punctuated)
    },
    onCommand,
    autoExecute,
    onInterimResult: showInterim ? (text) => {
      // 显示实时转写
      window.dispatchEvent(new CustomEvent('voice-interim', {
        detail: { text }
      }))
    } : undefined
  })

  recognition.start()

  return recognition
}

