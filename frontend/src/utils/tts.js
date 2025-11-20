/**
 * 文本转语音工具（TTS）
 * 使用 Web Speech API 的 SpeechSynthesis 接口
 */

/**
 * 检查浏览器是否支持语音合成
 */
export function isSpeechSynthesisSupported() {
  return 'speechSynthesis' in window
}

/**
 * 获取可用的语音列表
 */
export function getAvailableVoices() {
  if (!isSpeechSynthesisSupported()) {
    return []
  }
  const voices = speechSynthesis.getVoices()
  // 过滤并排序：优先显示中文语音
  const chineseVoices = voices.filter(v => 
    v.lang.startsWith('zh') || 
    v.lang.includes('Chinese') ||
    v.name.includes('Chinese')
  )
  const otherVoices = voices.filter(v => !chineseVoices.includes(v))
  return [...chineseVoices, ...otherVoices]
}

/**
 * 根据语音名称或URI查找语音
 */
export function findVoiceByNameOrURI(nameOrURI) {
  const voices = getAvailableVoices()
  return voices.find(v => v.name === nameOrURI || v.voiceURI === nameOrURI) || null
}

/**
 * 查找中文语音
 */
export function findChineseVoice() {
  const voices = getAvailableVoices()
  
  // 优先查找中文语音
  const chineseVoices = voices.filter(voice => 
    voice.lang.startsWith('zh') || 
    voice.lang.includes('Chinese') ||
    voice.name.includes('Chinese')
  )
  
  if (chineseVoices.length > 0) {
    // 优先选择中文（中国大陆）
    const zhCN = chineseVoices.find(v => v.lang.startsWith('zh-CN'))
    if (zhCN) return zhCN
    
    // 其次选择中文（台湾）
    const zhTW = chineseVoices.find(v => v.lang.startsWith('zh-TW'))
    if (zhTW) return zhTW
    
    // 最后选择任意中文
    return chineseVoices[0]
  }
  
  // 如果没有中文语音，返回默认语音
  return voices.find(v => v.default) || voices[0] || null
}

/**
 * 创建语音合成实例
 * @param {Object} options - 配置选项
 */
export function createSpeechSynthesis(options = {}) {
  if (!isSpeechSynthesisSupported()) {
    throw new Error('浏览器不支持语音合成')
  }
  
  const {
    text = '',
    lang = 'zh-CN',
    pitch = 1,
    rate = 1,
    volume = 1,
    voice = null,
    onStart = () => {},
    onEnd = () => {},
    onError = () => {},
    onPause = () => {},
    onResume = () => {}
  } = options
  
  // 停止当前所有语音
  speechSynthesis.cancel()
  
  const utterance = new SpeechSynthesisUtterance(text)
  
  // 设置语音参数
  utterance.lang = lang
  utterance.pitch = pitch
  utterance.rate = rate
  utterance.volume = volume
  
  // 设置语音（如果指定）
  if (voice) {
    utterance.voice = voice
  } else {
    // 自动选择中文语音
    const chineseVoice = findChineseVoice()
    if (chineseVoice) {
      utterance.voice = chineseVoice
    }
  }
  
  // 绑定事件
  utterance.onstart = onStart
  utterance.onend = onEnd
  utterance.onerror = (event) => {
    console.error('语音合成错误:', event.error)
    onError(event.error)
  }
  utterance.onpause = onPause
  utterance.onresume = onResume
  
  return utterance
}

/**
 * 播放文本语音
 * @param {string} text - 要朗读的文本
 * @param {Object} options - 配置选项
 */
export function speakText(text, options = {}) {
  if (!text || !text.trim()) {
    return null
  }
  
  try {
    const utterance = createSpeechSynthesis({
      text: text.trim(),
      ...options
    })
    
    speechSynthesis.speak(utterance)
    return utterance
  } catch (error) {
    console.error('播放语音失败:', error)
    return null
  }
}

/**
 * 停止当前语音
 */
export function stopSpeaking() {
  if (isSpeechSynthesisSupported()) {
    speechSynthesis.cancel()
  }
}

/**
 * 暂停当前语音
 */
export function pauseSpeaking() {
  if (isSpeechSynthesisSupported() && speechSynthesis.speaking) {
    speechSynthesis.pause()
  }
}

/**
 * 恢复暂停的语音
 */
export function resumeSpeaking() {
  if (isSpeechSynthesisSupported() && speechSynthesis.paused) {
    speechSynthesis.resume()
  }
}

/**
 * 检查是否正在播放
 */
export function isSpeaking() {
  return isSpeechSynthesisSupported() && speechSynthesis.speaking
}

/**
 * 检查是否已暂停
 */
export function isPaused() {
  return isSpeechSynthesisSupported() && speechSynthesis.paused
}

