<template>
  <div class="nearby-search-panel">
    <div class="card">
      <h3>周边搜索</h3>
      <div class="form-row">
        <div class="form-group">
          <label>纬度</label>
          <input 
            v-model.number="lat" 
            type="number" 
            step="any"
            placeholder="例如：39.908823"
            class="form-input"
          />
        </div>
        <div class="form-group">
          <label>经度</label>
          <input 
            v-model.number="lon" 
            type="number" 
            step="any"
            placeholder="例如：116.397470"
            class="form-input"
          />
        </div>
      </div>
      <div class="form-group">
        <label>搜索关键词（可选）</label>
        <input 
          v-model="keyword" 
          type="text"
          placeholder="例如：餐厅、银行、医院（留空则搜索所有类型）"
          class="form-input"
        />
      </div>
      <div class="form-group">
        <label>搜索半径（米）</label>
        <input 
          v-model.number="radius" 
          type="number"
          placeholder="默认：1000"
          class="form-input"
        />
      </div>
      <div class="button-group">
        <button 
          @click="handleSearch" 
          :disabled="loading || !lat || !lon"
          class="btn-primary"
        >
          {{ loading ? '搜索中...' : '搜索' }}
        </button>
        <button 
          v-if="currentLocation"
          @click="useCurrentLocation"
          class="btn-secondary"
        >
          使用当前位置
        </button>
      </div>
    </div>

    <div v-if="places.length > 0" class="places-list">
      <h4>搜索结果（{{ places.length }} 个）</h4>
      <div 
        v-for="place in places" 
        :key="place.id"
        class="place-item"
      >
        <div class="place-header">
          <h5>{{ place.name }}</h5>
          <span v-if="place.distance" class="distance">
            {{ formatDistance(place.distance) }}
          </span>
        </div>
        <div class="place-info">
          <div class="info-row">
            <span class="label">地址：</span>
            <span class="value">{{ place.address || '-' }}</span>
          </div>
          <div v-if="place.type" class="info-row">
            <span class="label">类型：</span>
            <span class="value">{{ place.type }}</span>
          </div>
          <div v-if="place.phone" class="info-row">
            <span class="label">电话：</span>
            <span class="value">{{ place.phone }}</span>
          </div>
          <div class="info-row">
            <span class="label">坐标：</span>
            <span class="value">
              {{ place.location?.latitude?.toFixed(6) }}, 
              {{ place.location?.longitude?.toFixed(6) }}
            </span>
          </div>
        </div>
      </div>
    </div>

    <div v-if="error" class="error-message">
      {{ error }}
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { api } from '../../api/api'
import { getCurrentPosition } from '../../utils/location'

const lat = ref(null)
const lon = ref(null)
const keyword = ref('')
const radius = ref(1000)
const places = ref([])
const loading = ref(false)
const currentLocation = ref(null)
const error = ref('')

onMounted(async () => {
  try {
    currentLocation.value = await getCurrentPosition()
    if (currentLocation.value) {
      lat.value = currentLocation.value.latitude
      lon.value = currentLocation.value.longitude
    }
  } catch (e) {
    console.log('无法获取当前位置:', e)
  }
})

function useCurrentLocation() {
  if (currentLocation.value) {
    lat.value = currentLocation.value.latitude
    lon.value = currentLocation.value.longitude
  }
}

function formatDistance(meters) {
  if (meters < 1000) {
    return `${Math.round(meters)} 米`
  }
  return `${(meters / 1000).toFixed(1)} 公里`
}

async function handleSearch() {
  if (!lat.value || !lon.value) return
  
  loading.value = true
  error.value = ''
  places.value = []
  
  try {
    const result = await api.nearbySearch(
      lat.value,
      lon.value,
      keyword.value || undefined,
      radius.value || undefined
    )
    places.value = result || []
  } catch (e) {
    error.value = e.message || '搜索失败'
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.nearby-search-panel {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.card {
  background: var(--card, #121724);
  border: 1px solid var(--border, #1a2130);
  border-radius: 12px;
  padding: 20px;
}

.card h3 {
  margin: 0 0 16px 0;
  font-size: 18px;
  color: var(--text, #e8edf7);
}

.form-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;
}

.form-group {
  margin-bottom: 16px;
}

.form-group label {
  display: block;
  margin-bottom: 8px;
  color: var(--muted, #9aa4b2);
  font-size: 14px;
  font-weight: 500;
}

.form-input {
  width: 100%;
  padding: 10px 12px;
  background: var(--card-2, #0f1420);
  border: 1px solid var(--border, #1a2130);
  border-radius: 6px;
  color: var(--text, #e8edf7);
  font-size: 14px;
  transition: all 0.2s;
}

.form-input:focus {
  outline: none;
  border-color: var(--primary, #6aa1ff);
  box-shadow: 0 0 0 3px rgba(106, 161, 255, 0.1);
}

.button-group {
  display: flex;
  gap: 8px;
}

.btn-primary {
  padding: 10px 20px;
  background: var(--primary, #6aa1ff);
  color: white;
  border: none;
  border-radius: 6px;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.2s;
}

.btn-primary:hover:not(:disabled) {
  background: #5a91e5;
  transform: translateY(-1px);
}

.btn-primary:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.btn-secondary {
  padding: 10px 20px;
  background: var(--card-2, #0f1420);
  color: var(--text, #e8edf7);
  border: 1px solid var(--border, #1a2130);
  border-radius: 6px;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.2s;
}

.btn-secondary:hover {
  background: var(--card, #121724);
  border-color: var(--primary, #6aa1ff);
}

.places-list {
  margin-top: 16px;
}

.places-list h4 {
  margin: 0 0 16px 0;
  font-size: 16px;
  color: var(--text, #e8edf7);
}

.place-item {
  background: var(--card, #121724);
  border: 1px solid var(--border, #1a2130);
  border-radius: 8px;
  padding: 16px;
  margin-bottom: 12px;
  transition: all 0.2s;
}

.place-item:hover {
  border-color: var(--primary, #6aa1ff);
  transform: translateX(4px);
}

.place-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
}

.place-header h5 {
  margin: 0;
  font-size: 16px;
  color: var(--text, #e8edf7);
}

.distance {
  color: var(--primary, #6aa1ff);
  font-size: 14px;
  font-weight: 500;
}

.place-info {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.info-row {
  display: flex;
  font-size: 14px;
}

.info-row .label {
  min-width: 60px;
  color: var(--muted, #9aa4b2);
}

.info-row .value {
  flex: 1;
  color: var(--text, #e8edf7);
  word-break: break-all;
}

.error-message {
  padding: 12px 16px;
  background: rgba(255, 107, 107, 0.1);
  border: 1px solid #ff6b6b;
  border-radius: 6px;
  color: #ff6b6b;
  font-size: 14px;
}
</style>

