<template>
  <div class="page-knowledge">
    <!-- 顶部工具条 -->
    <header class="topbar">
      <h2>知识中心 <span class="sub">Knowledge Center</span></h2>
      <div class="spacer"></div>

      <input
          class="date-input"
          type="date"
          v-model="dateStr"
          :max="todayStr"
          title="选择日期"
      />

      <button class="btn ghost" @click="loadDaily" :disabled="loading.daily">
        {{ loading.daily ? '加载中…' : '查看当日小结' }}
      </button>
      <button class="btn" @click="genDaily" :disabled="loading.gen">
        {{ loading.gen ? '生成中…' : '生成当日小结' }}
      </button>
    </header>

    <!-- 双列：左侧“每日小结”，右侧“历史摘要” -->
    <section class="grid">
      <!-- 每日小结 -->
      <div class="panel">
        <div class="panel-head">
          <h3 class="panel-title">每日小结</h3>
          <div class="spacer"></div>
          <small v-if="daily && daily.start" class="muted">
            {{ fmtDate(daily.start) }} ~ {{ fmtDate(daily.end || daily.start) }}
          </small>
        </div>

        <div v-if="loading.daily" class="empty">加载中…</div>
        <div v-else-if="!daily" class="empty">尚未生成该日小结</div>

        <template v-else>
          <div class="title">{{ daily.title || '当日摘要' }}</div>
          <pre class="summary" v-if="daily.summary">{{ daily.summary }}</pre>
          <ul class="list" v-if="daily.bullets && daily.bullets.length">
            <li v-for="(b, idx) in daily.bullets" :key="idx" class="snippet">• {{ b }}</li>
          </ul>
        </template>
      </div>

      <!-- 历史摘要 -->
      <div class="panel">
        <div class="panel-head">
          <h3 class="panel-title">历史摘要</h3>
          <div class="spacer"></div>
          <button class="btn ghost" @click="loadSummaries" :disabled="loading.list">
            {{ loading.list ? '刷新中…' : '刷新' }}
          </button>
        </div>

        <div v-if="loading.list" class="empty">加载中…</div>
        <div v-else-if="!summaries.length" class="empty">暂无摘要</div>

        <ul v-else class="list">
          <li v-for="s in summaries" :key="s.id" class="card" @click="jumpTo(s)">
            <div class="meta">
              <span class="pill">{{ dayStr(s.start) }}</span>
              <span class="title">{{ s.title || '摘要' }}</span>
            </div>
            <div class="snippet">{{ (s.summary || '').slice(0, 160) }}</div>
          </li>
        </ul>
      </div>
    </section>

    <!-- 检索 -->
    <section class="panel mt-3">
      <div class="panel-head">
        <h3 class="panel-title">知识检索</h3>
        <div class="spacer"></div>
        <input
            v-model="q"
            class="input"
            placeholder="输入关键字，回车搜索"
            @keyup.enter="search"
        />
        <button class="btn" @click="search" :disabled="loading.search">
          {{ loading.search ? '搜索中…' : '搜索' }}
        </button>
      </div>

      <div v-if="loading.search" class="empty">搜索中…</div>
      <div v-else-if="q && !results.length" class="empty">暂无结果</div>

      <ul v-else class="list">
        <li v-for="(ctx, i) in results" :key="i" class="card">
          <div class="meta">
            <span class="pill">context</span>
            <span class="title">{{ ctx.slice(0, 40) }}</span>
          </div>
          <pre class="snippet" v-text="ctx"></pre>
        </li>
      </ul>
    </section>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import api from "../api/api.js";

// 直接在组件内封装 API，避免改动全局 api.js
const API_BASE = import.meta.env?.VITE_API_BASE || '/api'
async function request(path, opts = {}) {
  const isForm = opts.body instanceof FormData
  const res = await fetch(API_BASE + path, {
    method: opts.method || 'GET',
    headers: { ...(isForm ? {} : { 'Content-Type': 'application/json' }), ...(opts.headers || {}) },
    body: opts.body,
    credentials: 'omit',
  })
  const data = await res.json().catch(() => ({}))
  if (!res.ok || data.ok === false) throw new Error(data.err || res.statusText)
  return data.data ?? data
}

// === state ===
const today = new Date()
const pad2 = (n) => (n < 10 ? '0' + n : '' + n)
const todayStr = computed(() => `${today.getFullYear()}-${pad2(today.getMonth()+1)}-${pad2(today.getDate())}`)

const dateStr = ref(todayStr.value)
const loading = ref({ gen:false, daily:false, list:false, search:false })
const daily = ref(null)
const summaries = ref([])
const q = ref('')
const results = ref([])

// === helpers ===
function fmtDate(d){
  try { return new Date(d).toLocaleString() } catch { return d }
}
function dayStr(d){
  try {
    const dt = new Date(d)
    return `${dt.getFullYear()}-${pad2(dt.getMonth()+1)}-${pad2(dt.getDate())}`
  } catch { return d }
}


const getDaily = (date) => api.knowledgeDaily(date)
const getSummaries = () => api.knowledgeSummaries()
const searchKnowledge = (kw) => api.knowledgeSearch(kw)

// === actions ===
async function loadDaily(){
  try {
    loading.value.daily = true
    const d = await getDaily(dateStr.value)
    // bullets 可能是字符串，做兼容
    if (d && typeof d.bullets === 'string') {
      try { d.bullets = JSON.parse(d.bullets) } catch {}
    }
    daily.value = d
  } catch (e){
    alert('获取失败：' + (e.message || e))
  } finally {
    loading.value.daily = false
  }
}

async function genDaily(){
  // 后端 GET /knowledge/daily 会“若不存在则生成并持久化”
  try {
    loading.value.gen = true
    await loadDaily()
    // 生成后刷新列表
    await loadSummaries()
  } finally {
    loading.value.gen = false
  }
}

async function loadSummaries(){
  try {
    loading.value.list = true
    summaries.value = await getSummaries()
  } catch (e){
    alert('加载历史失败：' + (e.message || e))
  } finally {
    loading.value.list = false
  }
}

async function search(){
  if (!q.value.trim()) { results.value = []; return }
  try {
    loading.value.search = true
    const res = await searchKnowledge(q.value.trim())
    results.value = res?.contexts || []
  } catch (e){
    alert('搜索失败：' + (e.message || e))
  } finally {
    loading.value.search = false
  }
}

function jumpTo(s){
  dateStr.value = dayStr(s.start)
  loadDaily()
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

onMounted(() => { loadDaily(); loadSummaries() })
</script>

<style scoped>
:root{
  --line:#eee; --muted:#888; --brand:#2b7cff; --bg:#fff;
}

.page-knowledge{ padding:16px; display:flex; flex-direction:column; gap:16px; }
.topbar{ display:flex; align-items:center; gap:12px; }
.topbar h2{ font-size:22px; margin:0; }
.sub{ font-size:12px; color:var(--muted); margin-left:6px; }
.spacer{ flex:1; }
.date-input{ height:36px; padding:0 10px; border:1px solid var(--line); border-radius:8px; }

.grid{
  display:grid;
  grid-template-columns: 1fr 1fr;
  gap:16px;
  align-items:start;
}
@media (max-width: 900px){
  .grid{ grid-template-columns: 1fr; }
}

.panel{ background:var(--bg); border:1px solid var(--line); border-radius:12px; padding:16px; }
.panel-head{ display:flex; align-items:center; gap:8px; margin-bottom:12px; }
.panel-title{ font-size:16px; font-weight:600; }
.input{ height:36px; padding:0 12px; border:1px solid var(--line); border-radius:8px; min-width:240px; }
.row{ display:flex; align-items:center; }
.gap{ gap:8px; }
.flex1{ flex:1; }
.empty{ padding:24px; color:var(--muted); text-align:center; }
.list{ display:flex; flex-direction:column; gap:12px; margin:0; padding:0; list-style:none; }
.card{ border:1px solid var(--line); border-radius:12px; padding:12px; background:var(--bg); }
.card:hover{ box-shadow:0 6px 18px rgba(0,0,0,0.06); }
.meta{ display:flex; align-items:center; gap:8px; margin-bottom:6px; flex-wrap: wrap; }
.pill{ font-size:12px; background:#f2f4f7; color:#555; padding:2px 8px; border-radius:999px; }
.title{ font-weight:600; }
.summary{ white-space:pre-wrap; line-height:1.5; color:#333; background:#fafafa; border:1px dashed #eee; padding:8px 10px; border-radius:8px; }
.snippet{ white-space:pre-wrap; line-height:1.6; color:#333; }

.mt-3{ margin-top:16px; }
.btn{ padding:6px 12px; border:0; background:var(--brand); color:#fff; border-radius:8px; cursor:pointer; }
.btn.ghost{ background:transparent; color:var(--brand); border:1px solid var(--brand); }
.muted{ color:var(--muted); }
</style>
