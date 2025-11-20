<template>
  <div class="review-view">
    <div v-if="!reviewing" class="review-dashboard">
      <div class="stats-section">
        <h2>复习统计</h2>
        <div class="stats-grid" v-if="stats">
          <div class="stat-card">
            <div class="stat-value">{{ stats.total_cards || 0 }}</div>
            <div class="stat-label">总卡片数</div>
          </div>
          <div class="stat-card">
            <div class="stat-value">{{ stats.due_cards || 0 }}</div>
            <div class="stat-label">待复习</div>
          </div>
          <div class="stat-card">
            <div class="stat-value">{{ stats.today_reviews || 0 }}</div>
            <div class="stat-label">今日复习</div>
          </div>
          <div class="stat-card">
            <div class="stat-value">{{ stats.avg_mastery?.toFixed(1) || '0.0' }}</div>
            <div class="stat-label">平均掌握度</div>
          </div>
        </div>
      </div>

      <div class="actions-section">
        <button @click="startReview" class="btn-primary" :disabled="!hasDueCards">
          开始复习 ({{ stats?.due_cards || 0 }})
        </button>
        <button @click="showCardList = !showCardList" class="btn-secondary">
          {{ showCardList ? '隐藏' : '显示' }}卡片列表
        </button>
        <button @click="showCreateForm = !showCreateForm" class="btn-secondary">
          {{ showCreateForm ? '取消' : '创建' }}新卡片
        </button>
      </div>

      <div v-if="showCreateForm" class="create-card-form">
        <h3>创建复习卡片</h3>
        <div class="form-group">
          <label>标题</label>
          <input v-model="newCard.title" type="text" placeholder="卡片标题" />
        </div>
        <div class="form-group">
          <label>正面（问题）</label>
          <textarea v-model="newCard.front" rows="3" placeholder="问题或提示"></textarea>
        </div>
        <div class="form-group">
          <label>背面（答案）</label>
          <textarea v-model="newCard.back" rows="5" placeholder="答案或详细内容"></textarea>
        </div>
        <div class="form-actions">
          <button @click="createCard" class="btn-primary">创建</button>
          <button @click="showCreateForm = false" class="btn-secondary">取消</button>
        </div>
      </div>

      <!-- 编辑卡片对话框 -->
      <div v-if="editingCard" class="edit-card-dialog-overlay" @click.self="cancelEdit">
        <div class="edit-card-dialog">
          <h3>编辑复习卡片</h3>
          <div class="form-group">
            <label>标题</label>
            <input v-model="editForm.title" type="text" placeholder="卡片标题" />
          </div>
          <div class="form-group">
            <label>正面（问题）</label>
            <textarea v-model="editForm.front" rows="3" placeholder="问题或提示"></textarea>
          </div>
          <div class="form-group">
            <label>背面（答案）</label>
            <textarea v-model="editForm.back" rows="5" placeholder="答案或详细内容"></textarea>
          </div>
          <div class="form-actions">
            <button @click="saveEdit" class="btn-primary" :disabled="!editForm.title || !editForm.front || !editForm.back">保存</button>
            <button @click="cancelEdit" class="btn-secondary">取消</button>
          </div>
        </div>
      </div>

      <div v-if="showCardList" class="card-list-section">
        <h3>所有卡片</h3>
        <div class="card-list">
          <div v-for="card in cards" :key="card.id" class="card-item">
            <div class="card-header">
              <span class="card-title">{{ card.title }}</span>
              <span class="card-mastery">掌握度: {{ card.mastery_level }}/5</span>
            </div>
            <div class="card-preview">
              <div class="card-front">{{ card.front }}</div>
            </div>
            <div class="card-meta">
              <span>下次复习: {{ formatDate(card.next_review_at) }}</span>
              <span>复习次数: {{ card.repetitions }}</span>
            </div>
            <div class="card-actions">
              <button @click="editCard(card)" class="btn-small">编辑</button>
              <button @click="deleteCard(card.id)" class="btn-small btn-danger">删除</button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <div v-else class="review-session">
      <div class="review-progress">
        <div class="progress-bar">
          <div class="progress-fill" :style="{ width: progressPercent + '%' }"></div>
        </div>
        <div class="progress-text">
          第 {{ currentIndex + 1 }} / {{ currentCards.length }} 张卡片
        </div>
      </div>

      <div v-if="currentCard" class="review-card-container">
        <div class="review-card" :class="{ flipped: showAnswer }">
          <div class="card-face front">
            <div class="card-content">
              <h3>{{ currentCard.title }}</h3>
              <div class="card-text">{{ currentCard.front }}</div>
            </div>
            <button @click="showAnswer = true" class="btn-primary">显示答案</button>
          </div>
          <div class="card-face back">
            <div class="card-content">
              <h3>{{ currentCard.title }}</h3>
              <div class="card-text">{{ currentCard.back }}</div>
            </div>
            <div class="quality-buttons">
              <button
                v-for="(label, q) in qualityLabels"
                :key="q"
                @click="submitQuality(q)"
                class="quality-btn"
                :class="`quality-${q}`"
              >
                {{ label }}
              </button>
            </div>
          </div>
        </div>
      </div>

      <div v-else class="review-complete">
        <h2>复习完成！</h2>
        <p>本次复习了 {{ sessionStats.reviewedCards }} 张卡片</p>
        <button @click="endReview" class="btn-primary">结束复习</button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import api from '../api/api.js'
import { toast } from '../ui/toast.js'

const stats = ref(null)
const cards = ref([])
const showCardList = ref(false)
const showCreateForm = ref(false)
const reviewing = ref(false)
const currentCards = ref([])
const currentIndex = ref(0)
const currentCard = computed(() => currentCards.value[currentIndex.value])
const showAnswer = ref(false)
const sessionId = ref(null)
const sessionStats = ref({
  totalCards: 0,
  reviewedCards: 0,
  newCards: 0,
  reviewCards: 0
})

const newCard = ref({
  title: '',
  front: '',
  back: '',
  source_type: 'custom'
})

const editingCard = ref(null)
const editForm = ref({
  title: '',
  front: '',
  back: ''
})

const qualityLabels = [
  '完全忘记',
  '困难',
  '困难但能回忆',
  '容易',
  '很容易',
  '完全掌握'
]

const progressPercent = computed(() => {
  if (currentCards.value.length === 0) return 0
  return ((currentIndex.value + 1) / currentCards.value.length) * 100
})

const hasDueCards = computed(() => {
  return stats.value && stats.value.due_cards > 0
})

onMounted(() => {
  loadStats()
  loadCards()
})

async function loadStats() {
  try {
    stats.value = await api.reviewStats()
  } catch (err) {
    toast('加载统计失败: ' + err.message)
  }
}

async function loadCards() {
  try {
    cards.value = await api.reviewListCards('?status=active&limit=50')
  } catch (err) {
    toast('加载卡片失败: ' + err.message)
  }
}

async function createCard() {
  if (!newCard.value.title || !newCard.value.front || !newCard.value.back) {
    toast('请填写完整信息')
    return
  }

  try {
    await api.reviewCreateCard(newCard.value)
    toast('卡片创建成功')
    newCard.value = { title: '', front: '', back: '', source_type: 'custom' }
    showCreateForm.value = false
    loadCards()
    loadStats()
  } catch (err) {
    toast('创建失败: ' + err.message)
  }
}

async function startReview() {
  try {
    // 获取待复习卡片
    const dueCards = await api.reviewGetDue(20)
    if (dueCards.length === 0) {
      toast('没有待复习的卡片')
      return
    }

    // 开始会话
    const session = await api.reviewStartSession()
    sessionId.value = session.id

    currentCards.value = dueCards
    currentIndex.value = 0
    showAnswer.value = false
    reviewing.value = true
    sessionStats.value.totalCards = dueCards.length
    sessionStats.value.reviewedCards = 0
  } catch (err) {
    toast('开始复习失败: ' + err.message)
  }
}

async function submitQuality(quality) {
  if (!currentCard.value) return

  try {
    await api.reviewSubmit({
      card_id: currentCard.value.id,
      quality: quality,
      session_id: sessionId.value
    })

    sessionStats.value.reviewedCards++

    // 移动到下一张卡片
    currentIndex.value++
    showAnswer.value = false

    if (currentIndex.value >= currentCards.value.length) {
      // 复习完成
      await endReview()
    }
  } catch (err) {
    toast('提交失败: ' + err.message)
  }
}

async function endReview() {
  if (sessionId.value) {
    try {
      await api.reviewEndSession(sessionId.value, sessionStats.value)
    } catch (err) {
      console.error('结束会话失败:', err)
    }
  }

  reviewing.value = false
  currentCards.value = []
  currentIndex.value = 0
  showAnswer.value = false
  sessionId.value = null

  // 刷新数据
  loadStats()
  loadCards()
}

async function deleteCard(id) {
  if (!confirm('确定要删除这张卡片吗？')) return

  try {
    await api.reviewDeleteCard(id)
    toast('删除成功')
    loadCards()
    loadStats()
  } catch (err) {
    toast('删除失败: ' + err.message)
  }
}

function editCard(card) {
  editingCard.value = card
  editForm.value = {
    title: card.title || '',
    front: card.front || '',
    back: card.back || ''
  }
}

function cancelEdit() {
  editingCard.value = null
  editForm.value = {
    title: '',
    front: '',
    back: ''
  }
}

async function saveEdit() {
  if (!editingCard.value) return
  
  if (!editForm.value.title || !editForm.value.front || !editForm.value.back) {
    toast('请填写完整信息')
    return
  }

  try {
    await api.reviewUpdateCard(editingCard.value.id, {
      title: editForm.value.title,
      front: editForm.value.front,
      back: editForm.value.back
    })
    toast('卡片更新成功')
    cancelEdit()
    loadCards()
    loadStats()
  } catch (err) {
    toast('更新失败: ' + err.message)
  }
}

function formatDate(dateStr) {
  if (!dateStr) return ''
  const date = new Date(dateStr)
  return date.toLocaleDateString('zh-CN')
}
</script>

<style scoped>
.review-view {
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px;
}

.stats-section {
  margin-bottom: 30px;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 20px;
  margin-top: 20px;
}

.stat-card {
  background: white;
  border-radius: 8px;
  padding: 20px;
  box-shadow: 0 2px 4px rgba(0,0,0,0.1);
  text-align: center;
}

.stat-value {
  font-size: 32px;
  font-weight: bold;
  color: #2563eb;
  margin-bottom: 8px;
}

.stat-label {
  color: #666;
  font-size: 14px;
}

.actions-section {
  display: flex;
  gap: 10px;
  margin-bottom: 30px;
}

.btn-primary, .btn-secondary {
  padding: 10px 20px;
  border: none;
  border-radius: 6px;
  cursor: pointer;
  font-size: 14px;
  transition: all 0.2s;
}

.btn-primary {
  background: #2563eb;
  color: white;
}

.btn-primary:hover:not(:disabled) {
  background: #1d4ed8;
}

.btn-primary:disabled {
  background: #ccc;
  cursor: not-allowed;
}

.btn-secondary {
  background: #e5e7eb;
  color: #374151;
}

.btn-secondary:hover {
  background: #d1d5db;
}

.create-card-form {
  background: white;
  border-radius: 8px;
  padding: 20px;
  margin-bottom: 30px;
  box-shadow: 0 2px 4px rgba(0,0,0,0.1);
}

.form-group {
  margin-bottom: 15px;
}

.form-group label {
  display: block;
  margin-bottom: 5px;
  font-weight: 500;
  color: #374151;
}

.form-group input,
.form-group textarea {
  width: 100%;
  padding: 8px 12px;
  border: 1px solid #d1d5db;
  border-radius: 6px;
  font-size: 14px;
  font-family: inherit;
}

.form-group textarea {
  resize: vertical;
}

.form-actions {
  display: flex;
  gap: 10px;
  margin-top: 20px;
}

.card-list-section {
  margin-top: 30px;
}

.card-list {
  display: grid;
  gap: 15px;
}

.card-item {
  background: white;
  border-radius: 8px;
  padding: 15px;
  box-shadow: 0 2px 4px rgba(0,0,0,0.1);
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;
}

.card-title {
  font-weight: 600;
  font-size: 16px;
}

.card-mastery {
  font-size: 12px;
  color: #666;
}

.card-preview {
  margin-bottom: 10px;
  color: #666;
  font-size: 14px;
}

.card-meta {
  display: flex;
  gap: 20px;
  font-size: 12px;
  color: #999;
  margin-bottom: 10px;
}

.card-actions {
  display: flex;
  gap: 10px;
}

.btn-small {
  padding: 5px 10px;
  font-size: 12px;
  border: none;
  border-radius: 4px;
  cursor: pointer;
}

.btn-danger {
  background: #ef4444;
  color: white;
}

.review-session {
  max-width: 800px;
  margin: 0 auto;
}

.review-progress {
  margin-bottom: 30px;
}

.progress-bar {
  width: 100%;
  height: 8px;
  background: #e5e7eb;
  border-radius: 4px;
  overflow: hidden;
  margin-bottom: 10px;
}

.progress-fill {
  height: 100%;
  background: #2563eb;
  transition: width 0.3s;
}

.progress-text {
  text-align: center;
  color: #666;
  font-size: 14px;
}

.review-card-container {
  perspective: 1000px;
  margin-bottom: 30px;
}

.review-card {
  position: relative;
  width: 100%;
  height: 400px;
  transform-style: preserve-3d;
  transition: transform 0.6s;
}

.review-card.flipped {
  transform: rotateY(180deg);
}

.card-face {
  position: absolute;
  width: 100%;
  height: 100%;
  backface-visibility: hidden;
  border-radius: 12px;
  box-shadow: 0 4px 12px rgba(0,0,0,0.15);
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  padding: 30px;
  background: white;
}

.card-face.back {
  transform: rotateY(180deg);
}

.card-content {
  flex: 1;
}

.card-content h3 {
  margin-bottom: 20px;
  color: #1f2937;
}

.card-text {
  font-size: 18px;
  line-height: 1.6;
  color: #374151;
  white-space: pre-wrap;
}

.quality-buttons {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 10px;
  margin-top: 20px;
}

.quality-btn {
  padding: 12px;
  border: 2px solid #e5e7eb;
  border-radius: 8px;
  background: white;
  cursor: pointer;
  font-size: 14px;
  transition: all 0.2s;
}

.quality-btn:hover {
  border-color: #2563eb;
  background: #eff6ff;
}

.quality-0 { border-color: #dc2626; }
.quality-1 { border-color: #ea580c; }
.quality-2 { border-color: #f59e0b; }
.quality-3 { border-color: #10b981; }
.quality-4 { border-color: #059669; }
.quality-5 { border-color: #047857; }

.review-complete {
  text-align: center;
  padding: 60px 20px;
}

.review-complete h2 {
  font-size: 32px;
  margin-bottom: 20px;
  color: #1f2937;
}

.review-complete p {
  font-size: 18px;
  color: #666;
  margin-bottom: 30px;
}

.edit-card-dialog-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}

.edit-card-dialog {
  background: white;
  border-radius: 12px;
  padding: 30px;
  max-width: 600px;
  width: 90%;
  max-height: 90vh;
  overflow-y: auto;
  box-shadow: 0 10px 40px rgba(0, 0, 0, 0.2);
}
</style>

