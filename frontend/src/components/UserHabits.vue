<template>
  <div class="user-habits">
    <div class="habits-header">
      <h3>使用习惯分析</h3>
      <select v-model="days" @change="loadHabits" class="select">
        <option :value="7">最近7天</option>
        <option :value="30">最近30天</option>
        <option :value="90">最近90天</option>
      </select>
    </div>

    <div v-if="loading" class="loading">分析中...</div>
    <div v-else-if="habits.length === 0" class="empty">暂无习惯数据</div>
    <div v-else class="habits-list">
      <div
        v-for="(habit, index) in habits"
        :key="index"
        class="habit-item"
      >
        <div class="habit-header">
          <span class="habit-type">{{ getTypeLabel(habit.type) }}</span>
          <span class="habit-confidence">置信度: {{ (habit.confidence * 100).toFixed(0) }}%</span>
        </div>
        <div class="habit-pattern">{{ habit.pattern }}</div>
        <div v-if="habit.active_hours && habit.active_hours.length > 0" class="habit-hours">
          活跃时间段：{{ formatHours(habit.active_hours) }}
        </div>
        <div v-if="habit.active_days && habit.active_days.length > 0" class="habit-days">
          活跃日期：{{ formatDays(habit.active_days) }}
        </div>
        <div v-if="habit.metadata" class="habit-metadata">
          <div v-for="(value, key) in habit.metadata" :key="key" class="metadata-item">
            {{ key }}: {{ value }}
          </div>
        </div>
      </div>
    </div>

    <!-- 个性化推荐 -->
    <div v-if="recommendations.length > 0" class="recommendations-section">
      <h4>个性化推荐</h4>
      <div class="recommendations-list">
        <div
          v-for="(rec, index) in recommendations"
          :key="index"
          class="recommendation-item"
          @click="handleRecommendation(rec)"
        >
          <div class="recommendation-header">
            <span class="recommendation-type">{{ getRecTypeLabel(rec.type) }}</span>
            <span class="recommendation-confidence">{{ (rec.confidence * 100).toFixed(0) }}%</span>
          </div>
          <div class="recommendation-title">{{ rec.title }}</div>
          <div class="recommendation-content">{{ rec.content }}</div>
          <div class="recommendation-reason">{{ rec.reason }}</div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '../api/api'

const router = useRouter()
const habits = ref([])
const recommendations = ref([])
const loading = ref(false)
const days = ref(30)

function loadHabits() {
  loading.value = true
  Promise.all([
    api.getUserHabits(days.value),
    api.getPersonalizedRecommendations(days.value)
  ])
    .then(([habitsData, recsData]) => {
      habits.value = habitsData || []
      recommendations.value = recsData || []
    })
    .catch(err => {
      console.error('加载习惯数据失败:', err)
    })
    .finally(() => {
      loading.value = false
    })
}

function handleRecommendation(rec) {
  switch (rec.type) {
    case 'note':
      router.push(`/notes/${rec.item_id}`)
      break
    case 'person':
      router.push(`/people/${rec.item_id}`)
      break
    case 'reminder':
      router.push('/reminders')
      break
    default:
      console.log('未处理的推荐类型:', rec.type)
  }
}

function getTypeLabel(type) {
  const labels = {
    work: '工作',
    study: '学习',
    social: '社交',
    rest: '休息',
    usage: '使用'
  }
  return labels[type] || type
}

function getRecTypeLabel(type) {
  const labels = {
    note: '笔记',
    person: '联系人',
    reminder: '提醒'
  }
  return labels[type] || type
}

function formatHours(hours) {
  return hours.map(h => `${h}:00`).join('、')
}

function formatDays(days) {
  const dayNames = ['周日', '周一', '周二', '周三', '周四', '周五', '周六']
  return days.map(d => dayNames[d] || `第${d}天`).join('、')
}

onMounted(() => {
  loadHabits()
})
</script>

<style scoped>
.user-habits {
  padding: 16px;
}

.habits-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}

.habits-header h3 {
  margin: 0;
  font-size: 18px;
}

.select {
  padding: 6px 12px;
  background: var(--card, #121724);
  border: 1px solid var(--border, #1a2130);
  border-radius: 6px;
  color: var(--text, #e8edf7);
  font-size: 14px;
}

.habits-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin-bottom: 24px;
}

.habit-item {
  padding: 16px;
  background: var(--card, #121724);
  border: 1px solid var(--border, #1a2130);
  border-radius: 8px;
}

.habit-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}

.habit-type {
  font-size: 14px;
  font-weight: 600;
  color: var(--primary, #6aa1ff);
}

.habit-confidence {
  font-size: 12px;
  color: var(--muted, #9aa4b2);
}

.habit-pattern {
  font-size: 16px;
  font-weight: 500;
  margin-bottom: 8px;
  color: var(--text, #e8edf7);
}

.habit-hours,
.habit-days {
  font-size: 14px;
  color: var(--muted, #9aa4b2);
  margin-bottom: 4px;
}

.habit-metadata {
  margin-top: 8px;
  padding-top: 8px;
  border-top: 1px solid var(--border, #1a2130);
}

.metadata-item {
  font-size: 12px;
  color: var(--muted, #9aa4b2);
  margin-bottom: 4px;
}

.recommendations-section {
  margin-top: 24px;
  padding-top: 24px;
  border-top: 2px solid var(--border, #1a2130);
}

.recommendations-section h4 {
  margin-bottom: 16px;
  font-size: 16px;
}

.recommendations-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.recommendation-item {
  padding: 12px;
  background: var(--card-2, #0f1420);
  border: 1px solid var(--border, #1a2130);
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.2s;
}

.recommendation-item:hover {
  background: var(--card, #121724);
  transform: translateX(4px);
}

.recommendation-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 6px;
}

.recommendation-type {
  font-size: 12px;
  color: var(--primary, #6aa1ff);
}

.recommendation-confidence {
  font-size: 12px;
  color: var(--muted, #9aa4b2);
}

.recommendation-title {
  font-size: 14px;
  font-weight: 600;
  margin-bottom: 4px;
  color: var(--text, #e8edf7);
}

.recommendation-content {
  font-size: 13px;
  color: var(--muted, #9aa4b2);
  margin-bottom: 4px;
}

.recommendation-reason {
  font-size: 12px;
  color: var(--muted, #9aa4b2);
  font-style: italic;
}

.loading, .empty {
  text-align: center;
  padding: 40px;
  color: var(--muted, #9aa4b2);
}
</style>

