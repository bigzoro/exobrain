<template>
  <div class="card">
    <h3>OCR 图片转笔记</h3>
    <div class="row mt-3">
      <input class="input" type="file" accept="image/*" @change="onPick" />
      <button class="btn" :disabled="!picked" @click="upload">开始识别</button>
    </div>
    <div class="mt-2 muted">支持 jpg/png/webp；识别成功将自动创建笔记并参与检索。</div>
    <div class="mt-2" v-if="busy">正在识别…</div>
  </div>

  <div class="card mt-3" v-if="result">
    <h3>识别结果</h3>
    <p class="muted">已自动创建笔记 #{{ result.note?.id }}</p>
    <pre>{{ result.text }}</pre>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { api } from '../api/api'
const picked = ref(null)
const busy = ref(false)
const result = ref(null)

function onPick(e){ picked.value = e.target.files?.[0] || null }

async function upload(){
  if(!picked.value) return
  busy.value = true
  try {
    result.value = await api.ocrUpload(picked.value)
  } catch (e) {
    alert(e.message || e)
  } finally {
    busy.value = false
  }
}
</script>

<style scoped>
.muted { color: var(--muted); font-size: 12px; }
</style>
