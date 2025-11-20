<template>
  <div class="route-planning-panel">
    <div class="card">
      <h3>路线规划</h3>
      <div class="form-row">
        <div class="form-group">
          <label>起点纬度</label>
          <input 
            v-model.number="originLat" 
            type="number" 
            step="any"
            placeholder="例如：39.908823"
            class="form-input"
          />
        </div>
        <div class="form-group">
          <label>起点经度</label>
          <input 
            v-model.number="originLon" 
            type="number" 
            step="any"
            placeholder="例如：116.397470"
            class="form-input"
          />
        </div>
      </div>
      <div class="form-row">
        <div class="form-group">
          <label>终点纬度</label>
          <input 
            v-model.number="destLat" 
            type="number" 
            step="any"
            placeholder="例如：39.904211"
            class="form-input"
          />
        </div>
        <div class="form-group">
          <label>终点经度</label>
          <input 
            v-model.number="destLon" 
            type="number" 
            step="any"
            placeholder="例如：116.407526"
            class="form-input"
          />
        </div>
      </div>
      <div class="form-group">
        <label>出行方式</label>
        <select v-model="mode" class="form-input">
          <option value="driving">驾车</option>
          <option value="walking">步行</option>
          <option value="transit">公交</option>
          <option value="riding">骑行</option>
        </select>
      </div>
      <div class="button-group">
        <button 
          @click="handleRoutePlanning" 
          :disabled="loading || !isFormValid"
          class="btn-primary"
        >
          {{ loading ? '规划中...' : '规划路线' }}
        </button>
        <button 
          v-if="currentLocation"
          @click="useCurrentAsOrigin"
          class="btn-secondary"
        >
          使用当前位置作为起点
        </button>
      </div>
    </div>

    <div v-if="route" class="card result-card">
      <h4>路线信息</h4>
      <div class="route-summary">
        <div class="summary-item">
          <span class="label">距离：</span>
          <span class="value">{{ formatDistance(route.distance) }}</span>
        </div>
        <div class="summary-item">
          <span class="label">预计时间：</span>
          <span class="value">{{ formatDuration(route.duration) }}</span>
        </div>
        <div class="summary-item">
          <span class="label">出行方式：</span>
          <span class="value">{{ formatMode(route.mode) }}</span>
        </div>
      </div>
      <div v-if="route.steps && route.steps.length > 0" class="route-steps">
        <h5>路线步骤</h5>
        <div 
          v-for="(step, index) in route.steps" 
          :key="index"
          class="step-item"
        >
          <div class="step-number">{{ index + 1 }}</div>
          <div class="step-content">
            <div class="step-instruction">{{ step.instruction }}</div>
            <div class="step-info">
              <span>{{ formatDistance(step.distance) }}</span>
              <span v-if="step.duration"> · {{ formatDuration(step.duration) }}</span>
            </div>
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
import { ref, computed, onMounted } from 'vue'
import { api } from '../../api/api'
import { getCurrentPosition } from '../../utils/location'

const originLat = ref(null)
const originLon = ref(null)
const destLat = ref(null)
const destLon = ref(null)
const mode = ref('driving')
const route = ref(null)
const loading = ref(false)
const currentLocation = ref(null)
const error = ref('')

const isFormValid = computed(() => {
  return originLat.value && originLon.value && destLat.value && destLon.value
})

onMounted(async () => {
  try {
    currentLocation.value = await getCurrentPosition()
  } catch (e) {
    console.log('无法获取当前位置:', e)
  }
})

function useCurrentAsOrigin() {
  if (currentLocation.value) {
    originLat.value = currentLocation.value.latitude
    originLon.value = currentLocation.value.longitude
  }
}

function formatDistance(meters) {
  if (meters < 1000) {
    return `${Math.round(meters)} 米`
  }
  return `${(meters / 1000).toFixed(1)} 公里`
}

function formatDuration(seconds) {
  if (seconds < 60) {
    return `${seconds} 秒`
  }
  const minutes = Math.floor(seconds / 60)
  if (minutes < 60) {
    return `${minutes} 分钟`
  }
  const hours = Math.floor(minutes / 60)
  const mins = minutes % 60
  return mins > 0 ? `${hours} 小时 ${mins} 分钟` : `${hours} 小时`
}

function formatMode(mode) {
  const modes = {
    driving: '驾车',
    walking: '步行',
    transit: '公交',
    riding: '骑行'
  }
  return modes[mode] || mode
}

async function handleRoutePlanning() {
  if (!isFormValid.value) return
  
  loading.value = true
  error.value = ''
  route.value = null
  
  try {
    const result = await api.routePlanning(
      originLat.value,
      originLon.value,
      destLat.value,
      destLon.value,
      mode.value
    )
    route.value = result
  } catch (e) {
    error.value = e.message || '路线规划失败'
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.route-planning-panel {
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
  margin: 0 0 16px 0;
  font-size: 16px;
  color: var(--text, #e8edf7);
}

.card h5 {
  margin: 0 0 12px 0;
  font-size: 14px;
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

.result-card {
  margin-top: 16px;
}

.route-summary {
  display: flex;
  gap: 24px;
  padding: 16px;
  background: var(--card-2, #0f1420);
  border-radius: 8px;
  margin-bottom: 16px;
}

.summary-item {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.summary-item .label {
  color: var(--muted, #9aa4b2);
  font-size: 12px;
}

.summary-item .value {
  color: var(--text, #e8edf7);
  font-size: 16px;
  font-weight: 600;
}

.route-steps {
  margin-top: 16px;
}

.step-item {
  display: flex;
  gap: 12px;
  padding: 12px;
  margin-bottom: 8px;
  background: var(--card-2, #0f1420);
  border-radius: 6px;
}

.step-number {
  flex-shrink: 0;
  width: 24px;
  height: 24px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--primary, #6aa1ff);
  color: white;
  border-radius: 50%;
  font-size: 12px;
  font-weight: 600;
}

.step-content {
  flex: 1;
}

.step-instruction {
  color: var(--text, #e8edf7);
  font-size: 14px;
  margin-bottom: 4px;
}

.step-info {
  color: var(--muted, #9aa4b2);
  font-size: 12px;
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

