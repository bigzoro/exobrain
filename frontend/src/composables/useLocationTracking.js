/**
 * 位置追踪组合式函数
 */
import { ref, onMounted, onUnmounted } from 'vue'
import {
  initLocationTracking,
  startLocationTracking,
  stopLocationTracking,
  getCurrentLocation,
  isLocationTracking,
  getLastLocation,
  requestLocationPermission
} from '../utils/location-tracking'

export function useLocationTracking() {
  const tracking = ref(false)
  const supported = ref(false)
  const error = ref(null)
  const lastLocation = ref(null)

  // 初始化
  onMounted(() => {
    const result = initLocationTracking()
    supported.value = result.success
    if (!result.success) {
      error.value = result.error
    }
  })

  // 开始追踪
  async function start(options) {
    if (!supported.value) {
      return { success: false, error: '浏览器不支持地理位置API' }
    }

    try {
      const result = await startLocationTracking(options)
      if (result.success) {
        tracking.value = true
      }
      return result
    } catch (err) {
      error.value = err.message
      return { success: false, error: err.message }
    }
  }

  // 停止追踪
  function stop() {
    const result = stopLocationTracking()
    if (result.success) {
      tracking.value = false
    }
    return result
  }

  // 获取当前位置
  async function getLocation() {
    if (!supported.value) {
      return { success: false, error: '浏览器不支持地理位置API' }
    }

    try {
      const location = await getCurrentLocation()
      lastLocation.value = location
      return { success: true, location }
    } catch (err) {
      error.value = err.message
      return { success: false, error: err.message }
    }
  }

  // 请求权限
  async function requestPermission() {
    const result = await requestLocationPermission()
    if (result.success) {
      lastLocation.value = result.location
    } else {
      error.value = result.error
    }
    return result
  }

  // 监听位置更新事件
  const handleLocationUpdate = (event) => {
    lastLocation.value = event.detail.location
  }

  // 监听位置提醒触发事件
  const handleReminderTriggered = (event) => {
    // 可以在这里处理提醒触发逻辑
    console.log('位置提醒触发:', event.detail)
  }

  onMounted(() => {
    window.addEventListener('location-updated', handleLocationUpdate)
    window.addEventListener('location-reminder-triggered', handleReminderTriggered)
    
    // 定期更新lastLocation
    const interval = setInterval(() => {
      lastLocation.value = getLastLocation()
    }, 1000)
    
    onUnmounted(() => {
      clearInterval(interval)
    })
  })

  onUnmounted(() => {
    stop()
    window.removeEventListener('location-updated', handleLocationUpdate)
    window.removeEventListener('location-reminder-triggered', handleReminderTriggered)
  })

  return {
    tracking,
    supported,
    error,
    lastLocation,
    start,
    stop,
    getLocation,
    requestPermission
  }
}

