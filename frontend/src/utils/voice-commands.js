/**
 * 语音指令工具
 * 支持全局语音唤醒和快捷指令
 */

let recognition = null
let isListening = false
let wakeWordDetected = false
let wakeWordTimeout = null

// 唤醒词
const WAKE_WORD = 'exobrain'
const WAKE_WORD_CN = '小脑'

/**
 * 初始化语音识别
 */
export function initVoiceRecognition() {
  if (!('webkitSpeechRecognition' in window) && !('SpeechRecognition' in window)) {
    console.warn('浏览器不支持语音识别')
    return { success: false, error: '浏览器不支持语音识别' }
  }

  const SpeechRecognition = window.SpeechRecognition || window.webkitSpeechRecognition
  recognition = new SpeechRecognition()
  
  recognition.lang = 'zh-CN'
  recognition.continuous = true // 持续监听
  recognition.interimResults = false // 不返回中间结果
  
  recognition.onstart = () => {
    console.log('语音识别已启动')
    isListening = true
  }
  
  recognition.onend = () => {
    console.log('语音识别已结束')
    isListening = false
    // 如果启用了唤醒词检测，自动重启
    if (wakeWordDetected) {
      setTimeout(() => {
        if (wakeWordDetected) {
          recognition.start()
        }
      }, 100)
    }
  }
  
  recognition.onerror = (event) => {
    console.error('语音识别错误:', event.error)
    isListening = false
  }
  
  recognition.onresult = (event) => {
    let transcript = ''
    for (let i = event.resultIndex; i < event.results.length; i++) {
      transcript += event.results[i][0].transcript
    }
    
    console.log('识别结果:', transcript)
    
    // 如果启用了唤醒词检测
    if (wakeWordDetected) {
      // 检测唤醒词
      if (containsWakeWord(transcript)) {
        // 提取指令（移除唤醒词）
        const command = extractCommand(transcript)
        if (command) {
          executeVoiceCommand(command)
        }
      }
    } else {
      // 直接执行指令
      executeVoiceCommand(transcript)
    }
  }

  return { success: true }
}

/**
 * 检测是否包含唤醒词
 */
function containsWakeWord(text) {
  const lowerText = text.toLowerCase()
  return lowerText.includes(WAKE_WORD) || lowerText.includes(WAKE_WORD_CN)
}

/**
 * 提取指令（移除唤醒词）
 */
function extractCommand(text) {
  const lowerText = text.toLowerCase()
  let command = text
  
  // 移除唤醒词
  if (lowerText.includes(WAKE_WORD)) {
    command = text.replace(new RegExp(WAKE_WORD, 'gi'), '').trim()
  }
  if (lowerText.includes(WAKE_WORD_CN)) {
    command = text.replace(new RegExp(WAKE_WORD_CN, 'gi'), '').trim()
  }
  
  return command || null
}

/**
 * 执行语音指令
 */
async function executeVoiceCommand(text) {
  if (!text || text.trim() === '') {
    return
  }

  try {
    const { api } = await import('../api/api')
    const result = await api.voiceCommand(text.trim())

    if (result.success) {
      // 显示成功消息
      showCommandResult(result.message || '指令执行成功', 'success')
      
      // 触发自定义事件
      window.dispatchEvent(new CustomEvent('voice-command-executed', {
        detail: { text, result }
      }))
    } else {
      showCommandResult(result.message || '指令执行失败', 'error')
    }
  } catch (error) {
    console.error('执行语音指令失败:', error)
    showCommandResult('指令执行失败: ' + error.message, 'error')
  }
}

/**
 * 显示指令执行结果
 */
function showCommandResult(message, type = 'info') {
  // 使用现有的通知系统
  if (window.showNotification) {
    window.showNotification('语音指令', {
      body: message,
      icon: '/favicon.ico',
      tag: 'voice-command',
      duration: 3000
    })
  } else {
    // 降级到 alert
    alert(message)
  }
}

/**
 * 启动语音识别（持续监听）
 */
export function startVoiceRecognition() {
  if (!recognition) {
    const initResult = initVoiceRecognition()
    if (!initResult.success) {
      return initResult
    }
  }

  if (isListening) {
    return { success: true, message: '已在监听中' }
  }

  try {
    recognition.start()
    return { success: true }
  } catch (error) {
    console.error('启动语音识别失败:', error)
    return { success: false, error: error.message }
  }
}

/**
 * 停止语音识别
 */
export function stopVoiceRecognition() {
  if (recognition && isListening) {
    recognition.stop()
    wakeWordDetected = false
    if (wakeWordTimeout) {
      clearTimeout(wakeWordTimeout)
      wakeWordTimeout = null
    }
    return { success: true }
  }
  return { success: false, message: '未在监听' }
}

/**
 * 启用唤醒词检测
 */
export function enableWakeWordDetection() {
  wakeWordDetected = true
  if (!isListening) {
    startVoiceRecognition()
  }
  
  // 设置超时（30秒无唤醒词则停止）
  if (wakeWordTimeout) {
    clearTimeout(wakeWordTimeout)
  }
  wakeWordTimeout = setTimeout(() => {
    if (wakeWordDetected) {
      wakeWordDetected = false
      stopVoiceRecognition()
    }
  }, 30000)
}

/**
 * 禁用唤醒词检测
 */
export function disableWakeWordDetection() {
  wakeWordDetected = false
  if (wakeWordTimeout) {
    clearTimeout(wakeWordTimeout)
    wakeWordTimeout = null
  }
  stopVoiceRecognition()
}

/**
 * 执行单次语音识别（不持续监听）
 */
export async function recognizeOnce() {
  return new Promise((resolve, reject) => {
    if (!recognition) {
      const initResult = initVoiceRecognition()
      if (!initResult.success) {
        reject(new Error(initResult.error))
        return
      }
    }

    // 临时修改为单次识别
    const wasContinuous = recognition.continuous
    recognition.continuous = false

    const onResult = (event) => {
      let transcript = ''
      for (let i = event.resultIndex; i < event.results.length; i++) {
        transcript += event.results[i][0].transcript
      }
      recognition.continuous = wasContinuous
      recognition.removeEventListener('result', onResult)
      recognition.removeEventListener('error', onError)
      recognition.removeEventListener('end', onEnd)
      resolve(transcript)
    }

    const onError = (event) => {
      recognition.continuous = wasContinuous
      recognition.removeEventListener('result', onResult)
      recognition.removeEventListener('error', onError)
      recognition.removeEventListener('end', onEnd)
      reject(new Error(event.error))
    }

    const onEnd = () => {
      recognition.continuous = wasContinuous
      recognition.removeEventListener('result', onResult)
      recognition.removeEventListener('error', onError)
      recognition.removeEventListener('end', onEnd)
    }

    recognition.addEventListener('result', onResult)
    recognition.addEventListener('error', onError)
    recognition.addEventListener('end', onEnd)

    try {
      recognition.start()
    } catch (error) {
      recognition.continuous = wasContinuous
      reject(error)
    }
  })
}

/**
 * 检查是否正在监听
 */
export function isVoiceListening() {
  return isListening
}

/**
 * 检查是否支持语音识别
 */
export function isVoiceSupported() {
  return 'webkitSpeechRecognition' in window || 'SpeechRecognition' in window
}

