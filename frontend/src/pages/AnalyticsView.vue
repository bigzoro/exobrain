<template>
  <div class="analytics-view">
    <h2>数据分析和洞察</h2>

    <!-- 时间使用分析 -->
    <div class="card mt-3">
      <div class="section-header">
        <h3>时间使用分析</h3>
        <div class="controls">
          <select v-model="timeUsagePeriod" @change="loadTimeUsage" class="select">
            <option value="day">日</option>
            <option value="week">周</option>
            <option value="month">月</option>
          </select>
          <input 
            v-model.number="timeUsageDays" 
            type="number" 
            min="1" 
            max="365" 
            class="input-small"
            @change="loadTimeUsage"
            placeholder="天数"
          />
        </div>
      </div>

      <div v-if="timeUsageLoading" class="loading">加载中...</div>
      <div v-else-if="timeUsage" class="time-usage-content">
        <!-- 效率统计 -->
        <div class="efficiency-stats">
          <div class="stat-item">
            <div class="stat-label">提醒完成率</div>
            <div class="stat-value">{{ timeUsage.efficiency.reminder_completion_rate.toFixed(1) }}%</div>
          </div>
          <div class="stat-item">
            <div class="stat-label">提醒延迟率</div>
            <div class="stat-value">{{ timeUsage.efficiency.reminder_delay_rate.toFixed(1) }}%</div>
          </div>
          <div class="stat-item">
            <div class="stat-label">承诺完成率</div>
            <div class="stat-value">{{ timeUsage.efficiency.promise_completion_rate.toFixed(1) }}%</div>
          </div>
          <div class="stat-item">
            <div class="stat-label">平均响应时间</div>
            <div class="stat-value">{{ timeUsage.efficiency.avg_response_time.toFixed(1) }}小时</div>
          </div>
        </div>

        <!-- 活动类型占比 -->
        <div class="activity-types">
          <h4>活动类型占比</h4>
          <div class="type-list">
            <div 
              v-for="type in timeUsage.activity_types" 
              :key="type.type"
              class="type-item"
            >
              <div class="type-name">{{ getActivityTypeName(type.type) }}</div>
              <div class="type-bar">
                <div 
                  class="type-bar-fill" 
                  :style="{ width: type.percentage + '%' }"
                ></div>
              </div>
              <div class="type-stats">
                <span>{{ type.count }}次</span>
                <span>{{ type.percentage.toFixed(1) }}%</span>
                <span>日均{{ type.avg_per_day.toFixed(1) }}</span>
              </div>
            </div>
          </div>
        </div>

        <!-- 每小时分布图表 -->
        <div class="hourly-chart">
          <h4>每小时活动分布</h4>
          <div class="chart-container">
            <div 
              v-for="hour in timeUsage.hourly_dist" 
              :key="hour.hour"
              class="hour-bar"
              :title="`${hour.hour}:00 - ${hour.total_count}次活动`"
            >
              <div 
                class="hour-bar-fill" 
                :style="{ height: (hour.total_count / maxHourlyCount * 100) + '%' }"
              ></div>
              <div class="hour-label">{{ hour.hour }}</div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- 数据趋势分析 -->
    <div class="card mt-3">
      <div class="section-header">
        <h3>数据趋势分析</h3>
        <div class="controls">
          <select v-model="trendType" @change="loadTrends" class="select">
            <option value="note">笔记</option>
            <option value="reminder">提醒</option>
            <option value="contact">联系人</option>
            <option value="knowledge">知识</option>
          </select>
          <select v-model="trendPeriod" @change="loadTrends" class="select">
            <option value="day">日</option>
            <option value="week">周</option>
            <option value="month">月</option>
          </select>
        </div>
      </div>

      <div v-if="trendLoading" class="loading">加载中...</div>
      <div v-else-if="trend" class="trend-content">
        <div class="trend-summary">
          <div class="trend-item">
            <span class="trend-label">趋势：</span>
            <span :class="`trend-${trend.trend}`">{{ getTrendLabel(trend.trend) }}</span>
          </div>
          <div class="trend-item">
            <span class="trend-label">增长率：</span>
            <span :class="trend.growth_rate >= 0 ? 'trend-increasing' : 'trend-decreasing'">
              {{ trend.growth_rate >= 0 ? '+' : '' }}{{ trend.growth_rate.toFixed(1) }}%
            </span>
          </div>
        </div>

        <!-- 趋势图表 -->
        <div class="trend-chart">
          <div 
            v-for="point in trend.data_points" 
            :key="point.date"
            class="trend-bar"
            :title="`${point.label}: ${point.value}`"
          >
            <div 
              class="trend-bar-fill" 
              :style="{ height: (point.value / maxTrendValue * 100) + '%' }"
            ></div>
            <div class="trend-label">{{ point.value }}</div>
            <div class="trend-date">{{ point.date }}</div>
          </div>
        </div>
      </div>
    </div>

    <!-- 异常检测 -->
    <div class="card mt-3">
      <div class="section-header">
        <h3>异常检测</h3>
        <button class="btn-small" @click="loadAnomalies">刷新</button>
      </div>

      <div v-if="anomaliesLoading" class="loading">检测中...</div>
      <div v-else-if="anomalies.length === 0" class="empty">未检测到异常</div>
      <div v-else class="anomalies-list">
        <div
          v-for="(anomaly, index) in anomalies"
          :key="index"
          class="anomaly-item"
          :class="`severity-${anomaly.severity}`"
        >
          <div class="anomaly-header">
            <span class="anomaly-type">{{ getAnomalyTypeName(anomaly.type) }}</span>
            <span class="anomaly-severity">{{ getSeverityLabel(anomaly.severity) }}</span>
          </div>
          <div class="anomaly-title">{{ anomaly.title }}</div>
          <div class="anomaly-description">{{ anomaly.description }}</div>
          <div class="anomaly-time">检测时间：{{ formatTime(anomaly.detected_at) }}</div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, computed } from 'vue'
import { api } from '../api/api'

const timeUsage = ref(null)
const timeUsageLoading = ref(false)
const timeUsagePeriod = ref('week')
const timeUsageDays = ref(7)

const trend = ref(null)
const trendLoading = ref(false)
const trendType = ref('note')
const trendPeriod = ref('day')

const anomalies = ref([])
const anomaliesLoading = ref(false)

const maxHourlyCount = computed(() => {
  if (!timeUsage.value || !timeUsage.value.hourly_dist) return 1
  return Math.max(...timeUsage.value.hourly_dist.map(h => h.total_count), 1)
})

const maxTrendValue = computed(() => {
  if (!trend.value || !trend.value.data_points) return 1
  return Math.max(...trend.value.data_points.map(p => p.value), 1)
})

function loadTimeUsage() {
  timeUsageLoading.value = true
  api.getTimeUsageAnalysis(timeUsagePeriod.value, timeUsageDays.value)
    .then(data => {
      timeUsage.value = data
    })
    .catch(err => {
      console.error('加载时间使用分析失败:', err)
    })
    .finally(() => {
      timeUsageLoading.value = false
    })
}

function loadTrends() {
  trendLoading.value = true
  api.getTrendAnalysis(trendType.value, trendPeriod.value, 30)
    .then(data => {
      trend.value = data
    })
    .catch(err => {
      console.error('加载趋势分析失败:', err)
    })
    .finally(() => {
      trendLoading.value = false
    })
}

function loadAnomalies() {
  anomaliesLoading.value = true
  api.getAnomalies()
    .then(data => {
      anomalies.value = data || []
    })
    .catch(err => {
      console.error('加载异常检测失败:', err)
    })
    .finally(() => {
      anomaliesLoading.value = false
    })
}

function getActivityTypeName(type) {
  const names = {
    note: '笔记',
    reminder: '提醒',
    interaction: '互动'
  }
  return names[type] || type
}

function getTrendLabel(trend) {
  const labels = {
    increasing: '上升',
    decreasing: '下降',
    stable: '稳定'
  }
  return labels[trend] || trend
}

function getAnomalyTypeName(type) {
  const names = {
    reminder: '提醒',
    interaction: '互动',
    note: '笔记'
  }
  return names[type] || type
}

function getSeverityLabel(severity) {
  const labels = {
    low: '低',
    medium: '中',
    high: '高'
  }
  return labels[severity] || severity
}

function formatTime(timeStr) {
  if (!timeStr) return ''
  try {
    const date = new Date(timeStr)
    return date.toLocaleString('zh-CN')
  } catch {
    return timeStr
  }
}

onMounted(() => {
  loadTimeUsage()
  loadTrends()
  loadAnomalies()
})
</script>

<style scoped>
.analytics-view {
  padding: 16px;
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}

.section-header h3 {
  margin: 0;
}

.controls {
  display: flex;
  gap: 8px;
}

.select {
  padding: 6px 12px;
  background: var(--card, #121724);
  border: 1px solid var(--border, #1a2130);
  border-radius: 6px;
  color: var(--text, #e8edf7);
  font-size: 14px;
}

.input-small {
  width: 80px;
  padding: 6px 12px;
  background: var(--card, #121724);
  border: 1px solid var(--border, #1a2130);
  border-radius: 6px;
  color: var(--text, #e8edf7);
  font-size: 14px;
}

.efficiency-stats {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
  gap: 16px;
  margin-bottom: 24px;
}

.stat-item {
  padding: 16px;
  background: var(--card-2, #0f1420);
  border-radius: 8px;
  text-align: center;
}

.stat-label {
  font-size: 12px;
  color: var(--muted, #9aa4b2);
  margin-bottom: 8px;
}

.stat-value {
  font-size: 24px;
  font-weight: 600;
  color: var(--text, #e8edf7);
}

.activity-types {
  margin-bottom: 24px;
}

.type-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.type-item {
  display: flex;
  align-items: center;
  gap: 12px;
}

.type-name {
  width: 80px;
  font-size: 14px;
  color: var(--text, #e8edf7);
}

.type-bar {
  flex: 1;
  height: 24px;
  background: var(--card-2, #0f1420);
  border-radius: 4px;
  overflow: hidden;
}

.type-bar-fill {
  height: 100%;
  background: var(--primary, #6aa1ff);
  transition: width 0.3s;
}

.type-stats {
  display: flex;
  gap: 12px;
  font-size: 12px;
  color: var(--muted, #9aa4b2);
}

.hourly-chart {
  margin-top: 24px;
}

.chart-container {
  display: flex;
  align-items: flex-end;
  gap: 4px;
  height: 200px;
  padding: 16px;
  background: var(--card-2, #0f1420);
  border-radius: 8px;
}

.hour-bar {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  height: 100%;
  position: relative;
}

.hour-bar-fill {
  width: 100%;
  background: var(--primary, #6aa1ff);
  border-radius: 4px 4px 0 0;
  transition: height 0.3s;
}

.hour-label {
  margin-top: 4px;
  font-size: 10px;
  color: var(--muted, #9aa4b2);
}

.trend-summary {
  display: flex;
  gap: 24px;
  margin-bottom: 16px;
  padding: 12px;
  background: var(--card-2, #0f1420);
  border-radius: 8px;
}

.trend-item {
  display: flex;
  align-items: center;
  gap: 8px;
}

.trend-label {
  font-size: 14px;
  color: var(--muted, #9aa4b2);
}

.trend-increasing {
  color: var(--success, #47d18c);
}

.trend-decreasing {
  color: var(--danger, #ff6b6b);
}

.trend-stable {
  color: var(--muted, #9aa4b2);
}

.trend-chart {
  display: flex;
  align-items: flex-end;
  gap: 8px;
  height: 300px;
  padding: 16px;
  background: var(--card-2, #0f1420);
  border-radius: 8px;
  overflow-x: auto;
}

.trend-bar {
  flex: 1;
  min-width: 60px;
  display: flex;
  flex-direction: column;
  align-items: center;
  height: 100%;
}

.trend-bar-fill {
  width: 100%;
  background: var(--primary, #6aa1ff);
  border-radius: 4px 4px 0 0;
  transition: height 0.3s;
}

.trend-label {
  margin-top: 4px;
  font-size: 12px;
  font-weight: 600;
  color: var(--text, #e8edf7);
}

.trend-date {
  margin-top: 4px;
  font-size: 10px;
  color: var(--muted, #9aa4b2);
  transform: rotate(-45deg);
  white-space: nowrap;
}

.anomalies-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.anomaly-item {
  padding: 16px;
  border-left: 4px solid;
  border-radius: 8px;
  background: var(--card-2, #0f1420);
}

.anomaly-item.severity-low {
  border-color: var(--warning, #ffc857);
}

.anomaly-item.severity-medium {
  border-color: var(--warning, #ffc857);
}

.anomaly-item.severity-high {
  border-color: var(--danger, #ff6b6b);
}

.anomaly-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}

.anomaly-type {
  font-size: 12px;
  color: var(--muted, #9aa4b2);
  padding: 2px 8px;
  background: var(--card, #121724);
  border-radius: 4px;
}

.anomaly-severity {
  font-size: 12px;
  font-weight: 600;
}

.anomaly-title {
  font-size: 16px;
  font-weight: 600;
  margin-bottom: 8px;
  color: var(--text, #e8edf7);
}

.anomaly-description {
  font-size: 14px;
  color: var(--muted, #9aa4b2);
  margin-bottom: 8px;
}

.anomaly-time {
  font-size: 12px;
  color: var(--muted, #9aa4b2);
}

.loading, .empty {
  text-align: center;
  padding: 40px;
  color: var(--muted, #9aa4b2);
}
</style>

