<template>
  <div class="card">
    <h3>导入聊天截图</h3>
    <div class="row mt-2" style="gap:8px; align-items:center;">
      <input v-model="person" class="input" placeholder="联系人姓名/昵称（必填）" style="max-width:240px;">
      <select v-model="platform" class="select" style="max-width:160px;">
        <option value="">平台（可选）</option>
        <option value="wechat">微信</option>
        <option value="qq">QQ</option>
        <option value="telegram">Telegram</option>
        <option value="whatsapp">WhatsApp</option>
        <option value="sms">短信</option>
        <option value="other">其他</option>
      </select>
      <input v-model="author" class="input" placeholder="作者（可选，自己或备注）" style="max-width:220px;">
    </div>
    <div class="row mt-2" style="gap:8px; align-items:center;">
      <input ref="fileInput" class="input" type="file" accept="image/*" multiple @change="onPick">
      <button class="btn" :disabled="!files.length || !person || busy" @click="upload">{{ busy ? '上传中…' : '开始导入' }}</button>
    </div>
    <div class="mt-2 muted">支持 jpg/png/webp；将进行 OCR 并创建笔记，自动关联到联系人。</div>
    <div class="mt-2" v-if="files.length">
      <small class="muted">已选择 {{ files.length }} 张图片</small>
    </div>
  </div>

  <div class="card mt-3" v-if="result">
    <h3>导入完成</h3>
    <p class="muted">联系人 #{{ result.person_id }} · <RouterLink :to="`/people/${result.person_id}`">查看联系人</RouterLink></p>
    <ul class="list mt-1">
      <li v-for="n in result.notes" :key="n.id">#{{ n.id }} · {{ n.title }}</li>
    </ul>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import api from '../api/api'
import { RouterLink } from 'vue-router'

const person = ref('')
const platform = ref('wechat')
const author = ref('')
const files = ref([])
const busy = ref(false)
const result = ref(null)
const fileInput = ref(null)

function onPick (e) {
  files.value = Array.from(e.target.files || [])
}

async function upload () {
  if (!person.value) { alert('请填写联系人姓名/昵称'); return }
  if (!files.value.length) { alert('请先选择图片'); return }

  const fd = new FormData()
  fd.append('person', person.value)
  if (platform.value) fd.append('platform', platform.value)
  if (author.value) fd.append('author', author.value)
  for (const f of files.value) fd.append('files', f, f.name)

  busy.value = true
  try {
    result.value = await api.chatshotImport(fd)
    // 清空选择
    files.value = []
    if (fileInput.value) fileInput.value.value = ''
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
