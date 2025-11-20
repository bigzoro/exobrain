<template>
  <h3>快速捕获</h3>
  <div class="grid grid-3 mt-3">
    <input v-model="title" class="input" placeholder="标题（必填）" />
    <input v-model="source" class="input" placeholder="来源（web/wechat/mail…）" />
    <input v-model="url" class="input" placeholder="URL（可选）" />
  </div>
  <textarea v-model="raw" class="textarea mt-3" placeholder="粘贴原文/想法…"></textarea>
  <div class="row mt-2" style="justify-content: space-between;">
    <span class="muted">提交后自动保存至后端，并触发规则抽取 /（可选）语义索引</span>
    <button class="btn" @click="submit">保存</button>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { api } from '../api/api'
const title = ref(''); const source = ref(''); const url = ref(''); const raw = ref('')
const emit = defineEmits(['created'])

async function submit(){
  if(!title.value || !raw.value) return alert('标题与正文必填')
  await api.createNote({ title: title.value, raw: raw.value, source: source.value, url: url.value })
  title.value=''; raw.value=''; url.value=''
  emit('created')
}
</script>
