<template>
  <div class="geocode-panel">
    <div class="card">
      <h3>逆地理编码（经纬度 → 地址）</h3>
      <div class="form-group">
        <label>纬度</label>
        <input 
          v-model.number="reverseLat" 
          type="number" 
          step="any"
          placeholder="例如：39.908823"
          class="form-input"
        />
      </div>
      <div class="form-group">
        <label>经度</label>
        <input 
          v-model.number="reverseLon" 
          type="number" 
          step="any"
          placeholder="例如：116.397470"
          class="form-input"
        />
      </div>
      <button 
        @click="handleReverseGeocode" 
        :disabled="reverseLoading || !reverseLat || !reverseLon"
        class="btn-primary"
      >
        {{ reverseLoading ? '查询中...' : '查询地址' }}
      </button>
      <button 
        v-if="currentLocation"
        @click="useCurrentLocation"
        class="btn-secondary"
      >
        使用当前位置
      </button>
    </div>

    <div v-if="reverseResult" class="card result-card">
      <h4>查询结果</h4>
      <div class="result-item">
        <span class="label">完整地址：</span>
        <span class="value">{{ reverseResult.formatted || reverseResult.address }}</span>
      </div>
      <div class="result-item">
        <span class="label">省份：</span>
        <span class="value">{{ reverseResult.province || '-' }}</span>
      </div>
      <div class="result-item">
        <span class="label">城市：</span>
        <span class="value">{{ reverseResult.city || '-' }}</span>
      </div>
      <div class="result-item">
        <span class="label">区县：</span>
        <span class="value">{{ reverseResult.district || '-' }}</span>
      </div>
      <div class="result-item">
        <span class="label">街道：</span>
        <span class="value">{{ reverseResult.street || '-' }}</span>
      </div>
      <div class="result-item">
        <span class="label">门牌号：</span>
        <span class="value">{{ reverseResult.street_number || '-' }}</span>
      </div>
    </div>

    <div class="card" style="margin-top: 24px;">
      <h3>地理编码（地址 → 经纬度）</h3>
      <div class="form-group">
        <label>地址</label>
        <input 
          v-model="forwardAddress" 
          type="text"
          placeholder="例如：北京市天安门"
          class="form-input"
        />
      </div>
      <button 
        @click="handleForwardGeocode" 
        :disabled="forwardLoading || !forwardAddress"
        class="btn-primary"
      >
        {{ forwardLoading ? '查询中...' : '查询坐标' }}
      </button>
    </div>

    <div v-if="forwardResult" class="card result-card">
      <h4>查询结果</h4>
      <div class="result-item">
        <span class="label">纬度：</span>
        <span class="value">{{ forwardResult.latitude?.toFixed(6) }}</span>
      </div>
      <div class="result-item">
        <span class="label">经度：</span>
        <span class="value">{{ forwardResult.longitude?.toFixed(6) }}</span>
      </div>
      <div v-if="forwardResult.address" class="result-item">
        <span class="label">地址：</span>
        <span class="value">{{ forwardResult.address }}</span>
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

const reverseLat = ref(null)
const reverseLon = ref(null)
const reverseResult = ref(null)
const reverseLoading = ref(false)

const forwardAddress = ref('')
const forwardResult = ref(null)
const forwardLoading = ref(false)

const currentLocation = ref(null)
const error = ref('')

onMounted(async () => {
  try {
    currentLocation.value = await getCurrentPosition()
  } catch (e) {
    console.log('无法获取当前位置:', e)
  }
})

async function useCurrentLocation() {
  if (currentLocation.value) {
    reverseLat.value = currentLocation.value.latitude
    reverseLon.value = currentLocation.value.longitude
    await handleReverseGeocode()
  }
}

async function handleReverseGeocode() {
  if (!reverseLat.value || !reverseLon.value) return
  
  reverseLoading.value = true
  error.value = ''
  reverseResult.value = null
  
  try {
    const result = await api.geocode(reverseLat.value, reverseLon.value)
    reverseResult.value = result
  } catch (e) {
    error.value = e.message || '查询失败'
  } finally {
    reverseLoading.value = false
  }
}

async function handleForwardGeocode() {
  if (!forwardAddress.value.trim()) return
  
  forwardLoading.value = true
  error.value = ''
  forwardResult.value = null
  
  try {
    const result = await api.forwardGeocode(forwardAddress.value)
    forwardResult.value = result
  } catch (e) {
    error.value = e.message || '查询失败'
  } finally {
    forwardLoading.value = false
  }
}
</script>

<style scoped>
.geocode-panel {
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

.card h4 {
  margin: 0 0 12px 0;
  font-size: 16px;
  color: var(--text, #e8edf7);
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
  margin-right: 8px;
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

.result-card {
  margin-top: 16px;
}

.result-item {
  display: flex;
  padding: 8px 0;
  border-bottom: 1px solid var(--border, #1a2130);
}

.result-item:last-child {
  border-bottom: none;
}

.result-item .label {
  min-width: 100px;
  color: var(--muted, #9aa4b2);
  font-size: 14px;
}

.result-item .value {
  flex: 1;
  color: var(--text, #e8edf7);
  font-size: 14px;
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

