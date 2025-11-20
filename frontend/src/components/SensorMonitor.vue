<template>
  <div class="sensor-monitor">
    <div class="monitor-header">
      <h3>传感器监控</h3>
      <button class="btn-small" @click="toggleMonitoring" :disabled="loading">
        {{ isMonitoring ? '停止' : '开始' }}监控
      </button>
    </div>

    <div v-if="sensorSupport" class="sensor-status">
      <div class="status-item">
        <span class="status-label">计步器：</span>
        <span :class="sensorSupport.deviceMotion ? 'status-ok' : 'status-no'">
          {{ sensorSupport.deviceMotion ? '支持' : '不支持' }}
        </span>
      </div>
      <div class="status-item">
        <span class="status-label">电池信息：</span>
        <span :class="sensorSupport.battery ? 'status-ok' : 'status-no'">
          {{ sensorSupport.battery ? '支持' : '不支持' }}
        </span>
      </div>
      <div class="status-item">
        <span class="status-label">网络信息：</span>
        <span :class="sensorSupport.connection ? 'status-ok' : 'status-no'">
          {{ sensorSupport.connection ? '支持' : '不支持' }}
        </span>
      </div>
    </div>

    <div v-if="stepCounter" class="step-counter">
      <h4>计步器</h4>
      <div class="step-display">
        <div class="step-value">{{ stepCounter.getSteps() }}</div>
        <div class="step-label">步数</div>
      </div>
      <button class="btn-small" @click="resetSteps">重置</button>
    </div>

    <div v-if="healthData" class="health-data">
      <h4>健康数据</h4>
      <div v-if="healthData.battery" class="data-item">
        <span class="data-label">电池：</span>
        <span class="data-value">{{ (healthData.battery.level * 100).toFixed(0) }}%</span>
        <span v-if="healthData.battery.charging" class="data-badge">充电中</span>
      </div>
      <div v-if="healthData.network" class="data-item">
        <span class="data-label">网络：</span>
        <span class="data-value">{{ healthData.network.effectiveType }}</span>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import { StepCounter, HealthDataCollector, checkSensorSupport } from '../utils/sensors'
import { api } from '../api/api'

const isMonitoring = ref(false)
const loading = ref(false)
const sensorSupport = ref({})
const stepCounter = ref(null)
const healthCollector = ref(null)
const healthData = ref(null)

async function toggleMonitoring() {
  if (isMonitoring.value) {
    stopMonitoring()
  } else {
    await startMonitoring()
  }
}

async function startMonitoring() {
  loading.value = true
  try {
    // 检查传感器支持
    sensorSupport.value = checkSensorSupport()

    // 启动计步器
    if (sensorSupport.value.deviceMotion) {
      stepCounter.value = new StepCounter()
      stepCounter.value.onStep((steps) => {
        // 每100步保存一次
        if (steps % 100 === 0) {
          saveStepData(steps)
        }
      })
      stepCounter.value.start()
    }

    // 启动健康数据收集
    healthCollector.value = new HealthDataCollector()
    await collectHealthData()

    // 定期收集健康数据（每5分钟）
    const healthInterval = setInterval(collectHealthData, 5 * 60 * 1000)

    isMonitoring.value = true
    loading.value = false

    // 清理函数
    onUnmounted(() => {
      clearInterval(healthInterval)
      stopMonitoring()
    })
  } catch (error) {
    console.error('启动监控失败:', error)
    loading.value = false
  }
}

function stopMonitoring() {
  if (stepCounter.value) {
    stepCounter.value.stop()
    stepCounter.value = null
  }
  if (healthCollector.value) {
    healthCollector.value.clear()
    healthCollector.value = null
  }
  isMonitoring.value = false
}

async function collectHealthData() {
  if (!healthCollector.value) return

  try {
    const data = await healthCollector.value.collectHealthData()
    healthData.value = data

    // 保存到服务器
    if (data.battery) {
      await api.saveSensorData({
        type: 'health',
        value: data.battery.level,
        unit: 'ratio',
        metadata: data.battery
      })
    }
  } catch (error) {
    console.error('收集健康数据失败:', error)
  }
}

function resetSteps() {
  if (stepCounter.value) {
    stepCounter.value.reset()
  }
}

async function saveStepData(steps) {
  try {
    await api.saveSensorData({
      type: 'step',
      value: steps,
      unit: 'count',
      metadata: {
        timestamp: new Date().toISOString()
      }
    })
  } catch (error) {
    console.error('保存步数失败:', error)
  }
}

onMounted(() => {
  sensorSupport.value = checkSensorSupport()
})
</script>

<style scoped>
.sensor-monitor {
  padding: 16px;
}

.monitor-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}

.monitor-header h3 {
  margin: 0;
}

.sensor-status {
  padding: 12px;
  background: var(--card-2, #0f1420);
  border-radius: 8px;
  margin-bottom: 16px;
}

.status-item {
  display: flex;
  justify-content: space-between;
  margin-bottom: 8px;
}

.status-item:last-child {
  margin-bottom: 0;
}

.status-label {
  color: var(--muted, #9aa4b2);
  font-size: 14px;
}

.status-ok {
  color: var(--success, #47d18c);
  font-weight: 600;
}

.status-no {
  color: var(--muted, #9aa4b2);
}

.step-counter {
  padding: 16px;
  background: var(--card-2, #0f1420);
  border-radius: 8px;
  margin-bottom: 16px;
  text-align: center;
}

.step-counter h4 {
  margin-bottom: 12px;
}

.step-display {
  margin-bottom: 12px;
}

.step-value {
  font-size: 48px;
  font-weight: 600;
  color: var(--primary, #6aa1ff);
}

.step-label {
  font-size: 14px;
  color: var(--muted, #9aa4b2);
  margin-top: 4px;
}

.health-data {
  padding: 16px;
  background: var(--card-2, #0f1420);
  border-radius: 8px;
}

.health-data h4 {
  margin-bottom: 12px;
}

.data-item {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
}

.data-label {
  color: var(--muted, #9aa4b2);
  font-size: 14px;
}

.data-value {
  color: var(--text, #e8edf7);
  font-size: 14px;
  font-weight: 600;
}

.data-badge {
  padding: 2px 8px;
  background: var(--success, #47d18c);
  color: white;
  border-radius: 4px;
  font-size: 12px;
}
</style>

