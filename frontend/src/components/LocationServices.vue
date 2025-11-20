<template>
  <div class="location-services">
    <div class="service-header">
      <h3>位置服务</h3>
      <button class="btn-small" @click="toggleLocation" :disabled="locationLoading">
        {{ isWatching ? '停止' : '开始' }}位置监听
      </button>
    </div>

    <div v-if="locationError" class="error">{{ locationError }}</div>
    <div v-else-if="currentLocation" class="location-info">
      <!-- 地址信息（优先显示） -->
      <div v-if="currentAddress" class="info-item address-item">
        <span class="label">地址：</span>
        <span class="value address-value">{{ currentAddress.formatted || currentAddress.address }}</span>
      </div>
      <div v-else-if="addressLoading" class="info-item">
        <span class="label">地址：</span>
        <span class="value muted">加载中...</span>
      </div>
      
      <!-- 详细位置信息（可折叠） -->
      <details class="location-details">
        <summary class="details-summary">查看详细坐标</summary>
        <div class="info-item">
          <span class="label">纬度：</span>
          <span class="value">{{ currentLocation.latitude.toFixed(6) }}</span>
        </div>
        <div class="info-item">
          <span class="label">经度：</span>
          <span class="value">{{ currentLocation.longitude.toFixed(6) }}</span>
        </div>
        <div class="info-item">
          <span class="label">精度：</span>
          <span class="value">{{ currentLocation.accuracy.toFixed(0) }} 米</span>
        </div>
        <div v-if="currentAddress && currentAddress.province" class="info-item">
          <span class="label">省市区：</span>
          <span class="value">{{ currentAddress.province }}{{ currentAddress.city }}{{ currentAddress.district }}</span>
        </div>
      </details>
    </div>

    <div v-if="locationSuggestions.length > 0" class="suggestions">
      <h4>附近建议</h4>
      <div class="suggestion-list">
        <div
          v-for="(suggestion, index) in locationSuggestions"
          :key="index"
          class="suggestion-item"
          @click="handleSuggestion(suggestion)"
        >
          <div class="suggestion-title">{{ suggestion.title }}</div>
          <div class="suggestion-content">{{ suggestion.content }}</div>
          <div class="suggestion-distance">距离：{{ suggestion.distance.toFixed(0) }} 米</div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { watchPosition, clearWatch, getCurrentPosition, requestLocationPermission } from '../utils/location'
import { api } from '../api/api'

const router = useRouter()
const currentLocation = ref(null)
const currentAddress = ref(null)
const locationError = ref(null)
const isWatching = ref(false)
const locationLoading = ref(false)
const locationSuggestions = ref([])
const addressLoading = ref(false)

async function toggleLocation() {
  if (isWatching.value) {
    clearWatch()
    isWatching.value = false
  } else {
    locationLoading.value = true
    try {
      const hasPermission = await requestLocationPermission()
      if (!hasPermission) {
        locationError.value = '需要位置权限才能使用此功能'
        return
      }

      watchPosition((position) => {
        currentLocation.value = position
        locationError.value = null
        checkLocationReminders(position)
        loadLocationSuggestions(position)
        loadAddress(position) // 加载地址信息
      })

      isWatching.value = true
    } catch (error) {
      locationError.value = error.message || '位置获取失败'
    } finally {
      locationLoading.value = false
    }
  }
}

async function checkLocationReminders(position) {
  try {
    const triggered = await api.checkLocation(position.latitude, position.longitude)
    if (triggered && triggered.length > 0) {
      triggered.forEach(reminder => {
        if (reminder.reminder) {
          // 显示通知
          if ('Notification' in window && Notification.permission === 'granted') {
            new Notification('位置提醒', {
              body: reminder.reminder.text,
              icon: '/favicon.ico',
              tag: `location-reminder-${reminder.id}`
            })
          }
        }
      })
    }
  } catch (error) {
    console.error('检查位置提醒失败:', error)
  }
}

async function loadLocationSuggestions(position) {
  try {
    const suggestions = await api.getLocationSuggestions(
      position.latitude,
      position.longitude,
      1000 // 1公里范围内
    )
    locationSuggestions.value = suggestions || []
  } catch (error) {
    console.error('加载位置建议失败:', error)
  }
}

// 加载地址信息（地理编码）
async function loadAddress(position) {
  if (!position || !position.latitude || !position.longitude) {
    return
  }

  addressLoading.value = true
  try {
    const result = await api.geocode(position.latitude, position.longitude)
    // request 函数已经提取了 data.data，所以 result 直接就是地址对象
    if (result && (result.address || result.formatted)) {
      currentAddress.value = result
    }
  } catch (error) {
    console.error('获取地址失败:', error)
    // 如果地理编码失败，不显示错误，只显示经纬度
    currentAddress.value = null
  } finally {
    addressLoading.value = false
  }
}

function handleSuggestion(suggestion) {
  switch (suggestion.item_type) {
    case 'note':
      router.push(`/notes/${suggestion.item_id}`)
      break
    case 'reminder':
      router.push('/reminders')
      break
    case 'person':
      router.push(`/people/${suggestion.item_id}`)
      break
  }
}

onMounted(async () => {
  try {
    const position = await getCurrentPosition()
    currentLocation.value = position
    loadLocationSuggestions(position)
    loadAddress(position) // 加载地址信息
  } catch (error) {
    locationError.value = '无法获取当前位置'
  }
})

onUnmounted(() => {
  clearWatch()
})
</script>

<style scoped>
.location-services {
  padding: 16px;
}

.service-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}

.service-header h3 {
  margin: 0;
}

.location-info {
  padding: 12px;
  background: var(--card-2, #0f1420);
  border-radius: 8px;
  margin-bottom: 16px;
}

.info-item {
  display: flex;
  justify-content: space-between;
  margin-bottom: 8px;
}

.info-item:last-child {
  margin-bottom: 0;
}

.label {
  color: var(--muted, #9aa4b2);
  font-size: 14px;
}

.value {
  color: var(--text, #e8edf7);
  font-size: 14px;
  font-weight: 600;
}

.address-item {
  margin-bottom: 12px;
  padding-bottom: 12px;
  border-bottom: 1px solid var(--border, #1a2130);
}

.address-value {
  font-size: 15px;
  line-height: 1.5;
  word-break: break-all;
}

.location-details {
  margin-top: 12px;
  padding-top: 12px;
  border-top: 1px solid var(--border, #1a2130);
}

.details-summary {
  cursor: pointer;
  color: var(--muted, #9aa4b2);
  font-size: 13px;
  user-select: none;
  padding: 4px 0;
}

.details-summary:hover {
  color: var(--text, #e8edf7);
}

.details-summary::-webkit-details-marker {
  display: none;
}

.details-summary::before {
  content: '▶ ';
  display: inline-block;
  transition: transform 0.2s;
  margin-right: 4px;
}

.location-details[open] .details-summary::before {
  transform: rotate(90deg);
}

.muted {
  color: var(--muted, #9aa4b2);
  font-size: 13px;
}

.suggestions {
  margin-top: 16px;
}

.suggestions h4 {
  margin-bottom: 12px;
  font-size: 16px;
}

.suggestion-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.suggestion-item {
  padding: 12px;
  background: var(--card-2, #0f1420);
  border: 1px solid var(--border, #1a2130);
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.2s;
}

.suggestion-item:hover {
  background: var(--card, #121724);
  transform: translateX(4px);
}

.suggestion-title {
  font-size: 14px;
  font-weight: 600;
  margin-bottom: 4px;
  color: var(--text, #e8edf7);
}

.suggestion-content {
  font-size: 13px;
  color: var(--muted, #9aa4b2);
  margin-bottom: 4px;
}

.suggestion-distance {
  font-size: 12px;
  color: var(--muted, #9aa4b2);
}

.error {
  padding: 12px;
  background: var(--danger, #ff6b6b);
  color: white;
  border-radius: 6px;
  margin-bottom: 16px;
}
</style>

