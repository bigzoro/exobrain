<template>
  <div class="page">
    <h2>联系人</h2>
    <div class="row" style="gap:10px;align-items:center;margin:12px 0;">
      <input v-model="q" @keyup.enter="search" placeholder="搜索人名（回车）" class="ipt"/>
      <button class="btn" @click="search">搜索</button>
    </div>
    <div v-if="loading">搜索中…</div>
    <div v-else class="list">
      <div v-for="p in items" :key="p.id" class="card" @click="$router.push('/people/'+p.id)">
        <div class="title">{{ p.name }}</div>
        <div class="sub">ID: {{ p.id }}</div>
      </div>
      <div v-if="!items.length" class="muted">没有结果</div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import api from '../api/api'

const q = ref('')
const items = ref([])
const loading = ref(false)

async function search(){
  loading.value = true
  try{
    items.value = await api.peopleSearch(`?q=${encodeURIComponent(q.value)}&limit=30`)
  }finally{
    loading.value = false
  }
}

// 页面加载时自动加载所有联系人
onMounted(() => {
  search()
})
</script>

<style scoped>
.page{ padding:16px; }
.row{ display:flex; }
.ipt{ padding:6px 10px; border:1px solid #ddd; border-radius:8px; min-width:240px; }
.btn{ padding:6px 12px; border:0; background:#2b7cff; color:#fff; border-radius:8px; cursor:pointer; }
.list{ display:grid; grid-template-columns: repeat(auto-fill, minmax(220px, 1fr)); gap:12px; margin-top:10px; }
.card{ padding:12px; border:1px solid #eee; border-radius:12px; cursor:pointer; }
.card:hover{ box-shadow:0 6px 18px rgba(0,0,0,0.06); }
.title{ font-weight:600; }
.sub{ color:#888; font-size:12px; margin-top:2px; }
.muted{ color:#999; margin-top:16px; }
</style>
