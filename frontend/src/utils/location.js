// 位置服务工具

let watchId = null
let currentPosition = null
let callbacks = []

// 获取当前位置
export async function getCurrentPosition() {
  return new Promise((resolve, reject) => {
    if (!navigator.geolocation) {
      reject(new Error('浏览器不支持地理位置'))
      return
    }

    navigator.geolocation.getCurrentPosition(
      (position) => {
        currentPosition = {
          latitude: position.coords.latitude,
          longitude: position.coords.longitude,
          accuracy: position.coords.accuracy,
          timestamp: position.timestamp
        }
        resolve(currentPosition)
      },
      (error) => {
        reject(error)
      },
      {
        enableHighAccuracy: true,
        timeout: 10000,
        maximumAge: 60000
      }
    )
  })
}

// 开始监听位置变化
export function watchPosition(callback, options = {}) {
  if (!navigator.geolocation) {
    console.error('浏览器不支持地理位置')
    return null
  }

  const defaultOptions = {
    enableHighAccuracy: true,
    timeout: 10000,
    maximumAge: 60000,
    ...options
  }

  watchId = navigator.geolocation.watchPosition(
    (position) => {
      currentPosition = {
        latitude: position.coords.latitude,
        longitude: position.coords.longitude,
        accuracy: position.coords.accuracy,
        timestamp: position.timestamp
      }
      callback(currentPosition)
      callbacks.forEach(cb => cb(currentPosition))
    },
    (error) => {
      console.error('位置监听错误:', error)
    },
    defaultOptions
  )

  return watchId
}

// 停止监听位置变化
export function clearWatch() {
  if (watchId !== null) {
    navigator.geolocation.clearWatch(watchId)
    watchId = null
  }
  callbacks = []
}

// 添加位置变化回调
export function onPositionChange(callback) {
  callbacks.push(callback)
  return () => {
    callbacks = callbacks.filter(cb => cb !== callback)
  }
}

// 获取当前位置（如果已缓存）
export function getCachedPosition() {
  return currentPosition
}

// 计算两点之间的距离（米）
export function calculateDistance(lat1, lon1, lat2, lon2) {
  const R = 6371000 // 地球半径（米）
  const dLat = (lat2 - lat1) * Math.PI / 180
  const dLon = (lon2 - lon1) * Math.PI / 180
  const a = Math.sin(dLat / 2) * Math.sin(dLat / 2) +
    Math.cos(lat1 * Math.PI / 180) * Math.cos(lat2 * Math.PI / 180) *
    Math.sin(dLon / 2) * Math.sin(dLon / 2)
  const c = 2 * Math.atan2(Math.sqrt(a), Math.sqrt(1 - a))
  return R * c
}

// 请求位置权限
export async function requestLocationPermission() {
  if (!navigator.permissions) {
    // 浏览器不支持权限API，直接尝试获取位置
    try {
      await getCurrentPosition()
      return true
    } catch {
      return false
    }
  }

  try {
    const result = await navigator.permissions.query({ name: 'geolocation' })
    if (result.state === 'granted') {
      return true
    }
    if (result.state === 'prompt') {
      // 尝试获取位置以触发权限请求
      try {
        await getCurrentPosition()
        return true
      } catch {
        return false
      }
    }
    return false
  } catch {
    // 权限API不支持，直接尝试获取位置
    try {
      await getCurrentPosition()
      return true
    } catch {
      return false
    }
  }
}

