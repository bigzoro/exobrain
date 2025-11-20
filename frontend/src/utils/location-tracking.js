/**
 * 位置追踪工具
 * 支持位置更新、地理围栏检测、位置触发提醒
 */

let watchId = null
let isTracking = false
let lastLocation = null
let checkInterval = null
let geofenceCheckInterval = null

// 配置
const CONFIG = {
  updateInterval: 30000, // 位置更新间隔（毫秒），默认30秒
  geofenceCheckInterval: 10000, // 地理围栏检查间隔（毫秒），默认10秒
  accuracy: { // 位置精度要求
    enableHighAccuracy: true,
    maximumAge: 60000, // 缓存位置最大年龄（毫秒）
    timeout: 10000, // 获取位置超时时间（毫秒）
  },
  minDistance: 50, // 最小移动距离（米），小于此距离不更新
}

/**
 * 初始化位置追踪
 */
export function initLocationTracking() {
  if (!navigator.geolocation) {
    console.warn('浏览器不支持地理位置API')
    return { success: false, error: '浏览器不支持地理位置API' }
  }

  return { success: true }
}

/**
 * 开始位置追踪
 */
export async function startLocationTracking(options = {}) {
  if (isTracking) {
    return { success: true, message: '已在追踪中' }
  }

  const config = { ...CONFIG, ...options }
  isTracking = true

  // 立即获取一次位置
  await updateLocation()

  // 定期更新位置
  checkInterval = setInterval(async () => {
    await updateLocation()
  }, config.updateInterval)

  // 定期检查地理围栏
  geofenceCheckInterval = setInterval(async () => {
    await checkGeofences()
  }, config.geofenceCheckInterval)

  return { success: true }
}

/**
 * 停止位置追踪
 */
export function stopLocationTracking() {
  if (!isTracking) {
    return { success: false, message: '未在追踪' }
  }

  isTracking = false

  if (watchId !== null) {
    navigator.geolocation.clearWatch(watchId)
    watchId = null
  }

  if (checkInterval) {
    clearInterval(checkInterval)
    checkInterval = null
  }

  if (geofenceCheckInterval) {
    clearInterval(geofenceCheckInterval)
    geofenceCheckInterval = null
  }

  return { success: true }
}

/**
 * 更新位置
 */
async function updateLocation() {
  return new Promise((resolve, reject) => {
    navigator.geolocation.getCurrentPosition(
      async (position) => {
        const location = {
          latitude: position.coords.latitude,
          longitude: position.coords.longitude,
          accuracy: position.coords.accuracy,
          timestamp: position.timestamp,
        }

        // 检查是否移动了足够距离
        if (lastLocation) {
          const distance = calculateDistance(
            lastLocation.latitude,
            lastLocation.longitude,
            location.latitude,
            location.longitude
          )

          if (distance < CONFIG.minDistance) {
            // 距离太近，不更新
            resolve({ success: true, skipped: true })
            return
          }
        }

        lastLocation = location

        // 发送位置到后端
        try {
          const { api } = await import('../api/api')
          await api.updateLocation(location)
          
          // 触发位置更新事件
          window.dispatchEvent(new CustomEvent('location-updated', {
            detail: { location }
          }))

          resolve({ success: true, location })
        } catch (error) {
          console.error('更新位置失败:', error)
          reject(error)
        }
      },
      (error) => {
        console.error('获取位置失败:', error)
        reject(error)
      },
      CONFIG.accuracy
    )
  })
}

/**
 * 检查地理围栏
 */
async function checkGeofences() {
  if (!lastLocation) {
    return
  }

  try {
    const { api } = await import('../api/api')
    const result = await api.checkLocation({
      latitude: lastLocation.latitude,
      longitude: lastLocation.longitude,
    })

    if (result.success && result.data && result.data.length > 0) {
      // 有触发的提醒
      for (const triggered of result.data) {
        // 触发提醒事件
        window.dispatchEvent(new CustomEvent('location-reminder-triggered', {
          detail: { reminder: triggered }
        }))

        // 显示通知
        showLocationReminderNotification(triggered)
      }
    }
  } catch (error) {
    console.error('检查地理围栏失败:', error)
  }
}

/**
 * 显示位置提醒通知
 */
function showLocationReminderNotification(triggered) {
  const reminder = triggered.reminder
  const location = triggered.location

  if (!reminder) {
    return
  }

  const title = '位置提醒'
  const body = reminder.text || '您已到达目标位置'
  const distance = location?.distance ? `距离 ${Math.round(location.distance)} 米` : ''

  // 使用浏览器通知
  if (window.showNotification) {
    window.showNotification(title, {
      body: `${body}${distance ? ` (${distance})` : ''}`,
      icon: '/favicon.ico',
      tag: `location-reminder-${triggered.reminder_id}`,
      requireInteraction: true,
      data: {
        reminder_id: triggered.reminder_id,
        location_id: triggered.location_id,
      },
    })
  } else if ('Notification' in window && Notification.permission === 'granted') {
    new Notification(title, {
      body: `${body}${distance ? ` (${distance})` : ''}`,
      icon: '/favicon.ico',
      tag: `location-reminder-${triggered.reminder_id}`,
      requireInteraction: true,
      data: {
        reminder_id: triggered.reminder_id,
        location_id: triggered.location_id,
      },
    })
  }
}

/**
 * 计算两点之间的距离（米）
 * 使用 Haversine 公式
 */
function calculateDistance(lat1, lon1, lat2, lon2) {
  const R = 6371000 // 地球半径（米）
  const dLat = (lat2 - lat1) * Math.PI / 180
  const dLon = (lon2 - lon1) * Math.PI / 180
  const a =
    Math.sin(dLat / 2) * Math.sin(dLat / 2) +
    Math.cos(lat1 * Math.PI / 180) *
      Math.cos(lat2 * Math.PI / 180) *
      Math.sin(dLon / 2) *
      Math.sin(dLon / 2)
  const c = 2 * Math.atan2(Math.sqrt(a), Math.sqrt(1 - a))
  return R * c
}

/**
 * 获取当前位置（单次）
 */
export function getCurrentLocation() {
  return new Promise((resolve, reject) => {
    navigator.geolocation.getCurrentPosition(
      (position) => {
        resolve({
          latitude: position.coords.latitude,
          longitude: position.coords.longitude,
          accuracy: position.coords.accuracy,
          timestamp: position.timestamp,
        })
      },
      (error) => {
        reject(error)
      },
      CONFIG.accuracy
    )
  })
}

/**
 * 检查是否正在追踪
 */
export function isLocationTracking() {
  return isTracking
}

/**
 * 获取最后位置
 */
export function getLastLocation() {
  return lastLocation
}

/**
 * 请求位置权限
 */
export async function requestLocationPermission() {
  if (!navigator.geolocation) {
    return { success: false, error: '浏览器不支持地理位置API' }
  }

  // 地理位置API不需要显式权限请求
  // 首次调用时会自动弹出权限请求
  try {
    const location = await getCurrentLocation()
    return { success: true, location }
  } catch (error) {
    return { success: false, error: error.message }
  }
}

