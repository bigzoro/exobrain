<template>
  <div class="card">
    <NoteForm @created="reload" />
  </div>

  <div class="card mt-3" ref="containerRef">
    <div class="row" style="justify-content: space-between;">
      <input v-model="q" class="input" placeholder="搜索标题/正文…" @keyup.enter="reload" />
      <div class="row">
        <button class="btn" @click="reload">搜索</button>
        <button class="btn btn-ghost" @click="clear">清空</button>
      </div>
    </div>
      <NotesList :items="items" class="mt-3" @deleted="reload" @updated="reload" @bulk-deleted="reload" />
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { api } from '../api/api'
import NoteForm from '../components/NoteForm.vue'
import NotesList from '../components/NotesList.vue'
import { useOfflineSync } from '../composables/useOfflineSync'
import { usePullToRefresh } from '../composables/usePullToRefresh'

const { saveNote, getData } = useOfflineSync()
const containerRef = ref(null)
const { isRefreshing } = usePullToRefresh(containerRef, async () => {
  await reload()
})

const q = ref('')
const items = ref([])

async function reload() { items.value = await api.listNotes(q.value) }
function clear(){ q.value=''; reload() }

onMounted(reload)
</script>
