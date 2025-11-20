<template>
  <div class="page">
    <h2>承诺总览</h2>
    <div class="muted tip">按时间分组：今日到期 / 未来7天 / 已逾期 / 更远的未来 / 未设截止</div>

    <div v-if="loading" class="loading">加载中…</div>

    <div v-else>
      <section v-for="sec in sections" :key="sec.key" class="sec">
        <div class="sec-head">
          <h3>{{ sec.title }}</h3>
          <span class="count">{{ (groups[sec.key] || []).length }}</span>
        </div>

        <div v-if="(groups[sec.key] || []).length" class="list">
          <div class="card" v-for="p in groups[sec.key]" :key="p.id">
            <div class="row">
              <div class="text">{{ p.text }}</div>
              <div class="ops">
                <button class="btn ghost" @click="done(p)">完成</button>
              </div>
            </div>

            <div class="meta">
              <!-- ✅ 人物名可跳转到人物详情页 -->
              <RouterLink
                  class="person"
                  :to="`/people/${p.person_id}`"
                  title="查看人物详情"
              >
                {{ nameMap[p.person_id] || ('Person #' + p.person_id) }}
                <span class="arrow">↗</span>
              </RouterLink>

              <span v-if="p.due_at">截止：{{ formatDate(p.due_at) }}</span>
              <span v-else class="muted">未设截止</span>
            </div>
          </div>
        </div>

        <div v-else class="muted empty">（无）</div>
      </section>
    </div>
  </div>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue'
import api from '../api/api'

const loading = ref(false)
const groups = reactive({ today: [], week: [], overdue: [], future: [], nodue: [] })
const nameMap = reactive({})

const sections = [
  { key: 'today', title: '今日到期' },
  { key: 'week', title: '未来7天' },
  { key: 'overdue', title: '已逾期' },
  { key: 'future', title: '未来' },
  { key: 'nodue', title: '未设截止' },
]

function formatDate(s) {
  if (!s) return ''
  const d = new Date(s)
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

async function load() {
  loading.value = true
  try {
    const res = await api.promisesOverview()
    const data = res?.data ?? res
    groups.today = data?.today ?? []
    groups.week = data?.week ?? []
    groups.overdue = data?.overdue ?? []
    groups.future = data?.future ?? []
    groups.nodue = data?.nodue ?? []

    // 批量拉取人物姓名，避免 N+1
    const ids = new Set()
    ;['today', 'week', 'overdue', 'future', 'nodue'].forEach(k => {
      (groups[k] || []).forEach(p => { if (p.person_id) ids.add(p.person_id) })
    })
    if (ids.size) {
      const r = await api.peopleBatch(Array.from(ids))
      const m = r?.map ?? r?.data?.map ?? {}
      Object.keys(m).forEach(k => { nameMap[+k] = m[k] })
    }
  } finally {
    loading.value = false
  }
}

async function done(p) {
  await api.promiseUpdate(p.id, { status: 'done' })
  await load()
}

onMounted(load)
</script>

<style scoped>
.page { padding: 16px; }
.tip { margin: 6px 0 14px; }
.loading { color: #666; }
.sec { margin-bottom: 18px; }

.sec-head {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 6px 0 10px;
}
.sec-head h3 { margin: 0; font-size: 16px; }
.count {
  background: #f2f4f7;
  color: #333;
  border-radius: 999px;
  padding: 2px 8px;
  font-size: 12px;
}

.list {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 12px;
}
.card {
  border: 1px solid #eee;
  border-radius: 12px;
  padding: 10px;
}
.row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 8px;
}
.text { font-weight: 600; line-height: 1.4; }
.ops { display: flex; gap: 8px; }

.meta {
  color: #666;
  font-size: 12px;
  display: flex;
  gap: 12px;
  margin-top: 6px;
  align-items: center;
}

.person {
  color: #2b7cff;
  text-decoration: none;
  display: inline-flex;
  align-items: center;
  gap: 4px;
}
.person:hover { text-decoration: underline; }
.arrow { font-size: 12px; line-height: 1; opacity: .8; }

.btn {
  padding: 6px 10px;
  border-radius: 8px;
  border: 0;
  background: #2b7cff;
  color: #fff;
  cursor: pointer;
}
.btn.ghost {
  background: #fff;
  color: #2b7cff;
  border: 1px solid #2b7cff;
}

.muted { color: #999; }
.empty { padding: 6px 2px; }
</style>
