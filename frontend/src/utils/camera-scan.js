/**
 * 相机快速扫描功能
 * 支持拍照、OCR识别、名片识别等
 */

/**
 * 检查是否支持相机
 */
export function isCameraSupported() {
  return 'mediaDevices' in navigator && 'getUserMedia' in navigator.mediaDevices
}

/**
 * 请求相机权限
 */
export async function requestCameraPermission() {
  if (!isCameraSupported()) {
    return false
  }

  try {
    const stream = await navigator.mediaDevices.getUserMedia({ video: true })
    stream.getTracks().forEach(track => track.stop())
    return true
  } catch (error) {
    console.error('请求相机权限失败:', error)
    return false
  }
}

/**
 * 拍照
 */
export async function takePhoto(options = {}) {
  const {
    quality = 0.9,
    allowEditing = false
  } = options

  if (!isCameraSupported()) {
    throw new Error('浏览器不支持相机')
  }

  // 检查是否有 Capacitor（原生应用）
  try {
    const { Camera } = await import('@capacitor/camera')
    const image = await Camera.getPhoto({
      quality,
      allowEditing,
      resultType: 'DataUrl',
      source: 'CAMERA'
    })
    return {
      dataUrl: image.dataUrl,
      path: image.path,
      format: image.format
    }
  } catch (e) {
    // 回退到 Web API
    return takePhotoWeb(options)
  }
}

/**
 * Web API 拍照
 */
function takePhotoWeb(options = {}) {
  return new Promise((resolve, reject) => {
    const video = document.createElement('video')
    const canvas = document.createElement('canvas')
    const ctx = canvas.getContext('2d')

    navigator.mediaDevices.getUserMedia({ video: true })
      .then(stream => {
        video.srcObject = stream
        video.play()

        // 创建拍照界面
        const container = document.createElement('div')
        container.style.cssText = `
          position: fixed;
          top: 0;
          left: 0;
          right: 0;
          bottom: 0;
          background: rgba(0, 0, 0, 0.9);
          z-index: 10000;
          display: flex;
          flex-direction: column;
          align-items: center;
          justify-content: center;
        `

        video.style.cssText = `
          max-width: 100%;
          max-height: 80vh;
        `

        const captureBtn = document.createElement('button')
        captureBtn.textContent = '拍照'
        captureBtn.style.cssText = `
          margin-top: 20px;
          padding: 12px 24px;
          background: var(--primary, #6aa1ff);
          color: white;
          border: none;
          border-radius: 8px;
          font-size: 16px;
          cursor: pointer;
        `

        const cancelBtn = document.createElement('button')
        cancelBtn.textContent = '取消'
        cancelBtn.style.cssText = `
          margin-top: 10px;
          padding: 12px 24px;
          background: transparent;
          color: white;
          border: 1px solid white;
          border-radius: 8px;
          font-size: 16px;
          cursor: pointer;
        `

        captureBtn.onclick = () => {
          canvas.width = video.videoWidth
          canvas.height = video.videoHeight
          ctx.drawImage(video, 0, 0)
          const dataUrl = canvas.toDataURL('image/jpeg', options.quality || 0.9)
          
          stream.getTracks().forEach(track => track.stop())
          container.remove()
          resolve({ dataUrl })
        }

        cancelBtn.onclick = () => {
          stream.getTracks().forEach(track => track.stop())
          container.remove()
          reject(new Error('用户取消'))
        }

        container.appendChild(video)
        container.appendChild(captureBtn)
        container.appendChild(cancelBtn)
        document.body.appendChild(container)
      })
      .catch(reject)
  })
}

/**
 * 从相册选择图片
 */
export async function pickImageFromGallery() {
  try {
    const { Camera } = await import('@capacitor/camera')
    const image = await Camera.getPhoto({
      quality: 0.9,
      allowEditing: false,
      resultType: 'DataUrl',
      source: 'PHOTOLIBRARY'
    })
    return {
      dataUrl: image.dataUrl,
      path: image.path,
      format: image.format
    }
  } catch (e) {
    // 回退到 Web API
    return pickImageWeb()
  }
}

/**
 * Web API 选择图片
 */
function pickImageWeb() {
  return new Promise((resolve, reject) => {
    const input = document.createElement('input')
    input.type = 'file'
    input.accept = 'image/*'
    input.onchange = (e) => {
      const file = e.target.files[0]
      if (!file) {
        reject(new Error('未选择文件'))
        return
      }

      const reader = new FileReader()
      reader.onload = (e) => {
        resolve({ dataUrl: e.target.result })
      }
      reader.onerror = reject
      reader.readAsDataURL(file)
    }
    input.click()
  })
}

/**
 * OCR 识别图片文字
 */
export async function recognizeImageText(imageDataUrl) {
  try {
    // 调用后端 OCR API
    const formData = new FormData()
    
    // 将 dataUrl 转换为 Blob
    const response = await fetch(imageDataUrl)
    const blob = await response.blob()
    formData.append('image', blob, 'image.jpg')

    const { api } = await import('../api/api')
    const result = await api.imageRecognize(formData)
    
    return {
      text: result.text || '',
      confidence: result.confidence || 0,
      raw: result
    }
  } catch (error) {
    console.error('OCR 识别失败:', error)
    throw error
  }
}

/**
 * 识别名片
 */
export async function recognizeBusinessCard(imageDataUrl) {
  try {
    const ocrResult = await recognizeImageText(imageDataUrl)
    const text = ocrResult.text

    // 简单的名片信息提取
    const card = {
      name: extractName(text),
      phone: extractPhone(text),
      email: extractEmail(text),
      company: extractCompany(text),
      rawText: text
    }

    return card
  } catch (error) {
    console.error('名片识别失败:', error)
    throw error
  }
}

/**
 * 提取姓名
 */
function extractName(text) {
  // 简单的姓名提取（第一行或包含"姓名"的行）
  const lines = text.split('\n').filter(l => l.trim())
  for (const line of lines) {
    if (line.includes('姓名') || line.includes('名字')) {
      return line.replace(/姓名|名字|：|:/g, '').trim()
    }
  }
  return lines[0] || ''
}

/**
 * 提取电话
 */
function extractPhone(text) {
  const phoneRegex = /1[3-9]\d{9}|(\d{3,4}[- ]?)?\d{7,8}/
  const match = text.match(phoneRegex)
  return match ? match[0] : ''
}

/**
 * 提取邮箱
 */
function extractEmail(text) {
  const emailRegex = /[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}/
  const match = text.match(emailRegex)
  return match ? match[0] : ''
}

/**
 * 提取公司
 */
function extractCompany(text) {
  const companyKeywords = ['公司', '有限公司', '股份', '集团', '科技', '技术']
  const lines = text.split('\n')
  for (const line of lines) {
    if (companyKeywords.some(kw => line.includes(kw))) {
      return line.trim()
    }
  }
  return ''
}

/**
 * 快速扫描并创建笔记
 */
export async function quickScanAndCreateNote() {
  try {
    // 1. 拍照
    const photo = await takePhoto()
    
    // 2. OCR 识别
    const ocrResult = await recognizeImageText(photo.dataUrl)
    
    // 3. 创建笔记
    const { api } = await import('../api/api')
    const note = await api.createNote({
      title: '扫描笔记',
      raw: ocrResult.text,
      source: 'camera_scan'
    })

    return { success: true, note, ocrResult }
  } catch (error) {
    console.error('快速扫描失败:', error)
    return { success: false, error: error.message }
  }
}

/**
 * 快速扫描并创建联系人
 */
export async function quickScanAndCreateContact() {
  try {
    // 1. 拍照
    const photo = await takePhoto()
    
    // 2. 识别名片
    const card = await recognizeBusinessCard(photo.dataUrl)
    
    // 3. 创建联系人
    const { api } = await import('../api/api')
    
    // 先搜索是否已存在
    const people = await api.peopleSearch(`?q=${encodeURIComponent(card.name)}`)
    let personId
    
    if (people.length > 0) {
      personId = people[0].id
    } else {
      // 创建新联系人（需要后端支持）
      // 这里假设有创建联系人的 API
      // const person = await api.createPerson({ name: card.name })
      // personId = person.id
    }

    // 添加联系方式
    if (personId && card.phone) {
      await api.addContact(personId, {
        kind: 'phone',
        value: card.phone
      })
    }

    if (personId && card.email) {
      await api.addContact(personId, {
        kind: 'email',
        value: card.email
      })
    }

    return { success: true, card, personId }
  } catch (error) {
    console.error('名片识别失败:', error)
    return { success: false, error: error.message }
  }
}

