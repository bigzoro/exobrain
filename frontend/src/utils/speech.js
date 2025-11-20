/**
 * 语音识别工具
 * 使用 Web Speech API 实现语音转文字
 */

/**
 * 检查浏览器是否支持语音识别
 */
export function isSpeechRecognitionSupported() {
  return 'webkitSpeechRecognition' in window || 'SpeechRecognition' in window
}

/**
 * 请求麦克风权限
 * 在移动端，需要先请求麦克风权限才能使用语音识别
 * @returns {Promise<boolean>} 是否获得权限
 */
export async function requestMicrophonePermission() {
  if (!navigator.mediaDevices || !navigator.mediaDevices.getUserMedia) {
    // 浏览器不支持getUserMedia，可能不支持语音识别
    console.warn('浏览器不支持麦克风权限请求')
    return false
  }

  try {
    // 先检查是否有可用的音频输入设备
    try {
      const devices = await navigator.mediaDevices.enumerateDevices()
      const hasAudioInput = devices.some(device => device.kind === 'audioinput')
      if (!hasAudioInput) {
        console.warn('未检测到音频输入设备')
        return false
      }
    } catch (err) {
      // 如果无法枚举设备（需要权限），继续尝试请求权限
      console.log('无法枚举设备，继续请求权限:', err)
    }

    // 请求麦克风权限
    const stream = await navigator.mediaDevices.getUserMedia({ audio: true })
    // 立即停止流，我们只需要权限
    stream.getTracks().forEach(track => track.stop())
    return true
  } catch (error) {
    console.error('请求麦克风权限失败:', error.name, error.message)
    
    // 处理不同类型的错误
    if (error.name === 'NotAllowedError' || error.name === 'PermissionDeniedError') {
      // 权限被拒绝
      return false
    } else if (error.name === 'NotFoundError') {
      // 设备未找到（设备不存在或不可用）
      console.warn('未找到麦克风设备，可能设备不存在或已被占用')
      return false
    } else if (error.name === 'NotReadableError') {
      // 设备无法读取（可能被其他应用占用）
      console.warn('麦克风设备无法读取，可能被其他应用占用')
      return false
    } else if (error.name === 'OverconstrainedError') {
      // 约束条件无法满足
      console.warn('无法满足音频约束条件')
      return false
    }
    
    // 其他错误
    return false
  }
}

/**
 * 检查麦克风权限状态
 * @returns {Promise<'granted'|'denied'|'prompt'>}
 */
export async function checkMicrophonePermission() {
  // 首先检查是否有 mediaDevices 支持
  if (!navigator.mediaDevices || !navigator.mediaDevices.getUserMedia) {
    return 'denied' // 浏览器不支持
  }

  // 检查是否有可用的音频输入设备
  try {
    const devices = await navigator.mediaDevices.enumerateDevices()
    const hasAudioInput = devices.some(device => device.kind === 'audioinput')
    if (!hasAudioInput) {
      console.warn('未检测到音频输入设备')
      return 'denied' // 设备不存在
    }
  } catch (err) {
    // 枚举设备可能需要权限，如果失败则继续尝试查询权限
    console.log('无法枚举设备，继续检查权限:', err)
  }

  // 尝试使用 Permissions API 查询权限状态
  if (navigator.permissions && navigator.permissions.query) {
    try {
      // Chrome/Edge 可能支持 'microphone' 权限查询
      const result = await navigator.permissions.query({ name: 'microphone' })
      return result.state
    } catch (error) {
      // 某些浏览器可能不支持 'microphone' 权限查询
      // 或者需要其他方式，继续尝试通过 getUserMedia 检测
    }
  }

  // 如果不支持权限查询API，尝试通过 getUserMedia 检测权限状态
  // 注意：这可能会触发权限提示
  try {
    const stream = await navigator.mediaDevices.getUserMedia({ audio: true })
    stream.getTracks().forEach(track => track.stop())
    return 'granted'
  } catch (error) {
    if (error.name === 'NotAllowedError' || error.name === 'PermissionDeniedError') {
      return 'denied'
    } else if (error.name === 'NotFoundError') {
      // 设备未找到
      return 'denied'
    } else if (error.name === 'NotReadableError') {
      // 设备无法读取
      return 'denied'
    }
    // 其他错误，可能是权限提示状态
    return 'prompt'
  }
}

/**
 * 获取语音识别对象
 */
function getSpeechRecognition() {
  if ('SpeechRecognition' in window) {
    return new SpeechRecognition()
  } else if ('webkitSpeechRecognition' in window) {
    return new webkitSpeechRecognition()
  }
  return null
}

/**
 * 初始化语音识别
 * @param {Object} options - 配置选项
 * @param {Function} onResult - 识别结果回调
 * @param {Function} onError - 错误回调
 * @param {Function} onStart - 开始识别回调
 * @param {Function} onEnd - 结束识别回调
 */
export function initSpeechRecognition(options = {}) {
  const {
    lang = 'zh-CN',
    continuous = true,
    interimResults = true,
    maxAlternatives = 1
  } = options

  if (!isSpeechRecognitionSupported()) {
    throw new Error('浏览器不支持语音识别')
  }

  const recognition = getSpeechRecognition()
  if (!recognition) {
    throw new Error('无法创建语音识别对象')
  }

  recognition.lang = lang
  recognition.continuous = continuous
  recognition.interimResults = interimResults
  recognition.maxAlternatives = maxAlternatives

  return recognition
}

/**
 * 创建语音识别实例
 * @param {Object} callbacks - 回调函数
 * @returns {Object} 语音识别控制对象
 */
export function createSpeechRecognition(callbacks = {}) {
  const {
    onResult = () => {},
    onError = () => {},
    onStart = () => {},
    onEnd = () => {},
    onInterimResult = () => {}
  } = callbacks

  let recognition = null
  let isRecognizing = false
  let finalTranscript = ''
  let interimTranscript = ''

  function start() {
    if (isRecognizing) {
      return
    }

    try {
      recognition = initSpeechRecognition({
        lang: 'zh-CN',
        continuous: callbacks.continuous !== false, // 默认连续识别，可以通过回调控制
        interimResults: true
      })

      finalTranscript = ''
      interimTranscript = ''

      recognition.onstart = () => {
        isRecognizing = true
        onStart()
      }

      recognition.onresult = (event) => {
        let interim = ''

        for (let i = event.resultIndex; i < event.results.length; i++) {
          const transcript = event.results[i][0].transcript
          if (event.results[i].isFinal) {
            finalTranscript += transcript
          } else {
            interim += transcript
          }
        }

        interimTranscript = interim

        // 实时更新临时结果
        if (interim) {
          onInterimResult(finalTranscript + interim)
        }

        // 最终结果
        if (finalTranscript) {
          onResult(finalTranscript)
        }
      }

      recognition.onerror = (event) => {
        console.error('语音识别错误:', event.error)
        isRecognizing = false
        onError(event.error)
      }

      recognition.onend = () => {
        isRecognizing = false
        onEnd(finalTranscript || interimTranscript)
      }

      recognition.start()
    } catch (error) {
      console.error('启动语音识别失败:', error)
      onError(error.message || '启动语音识别失败')
    }
  }

  function stop() {
    if (recognition && isRecognizing) {
      recognition.stop()
      isRecognizing = false
    }
  }

  function abort() {
    if (recognition && isRecognizing) {
      recognition.abort()
      isRecognizing = false
    }
  }

  return {
    start,
    stop,
    abort,
    isRecognizing: () => isRecognizing
  }
}

