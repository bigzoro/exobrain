<template>
  <div>
    <!-- 批量操作栏 -->
    <div v-if="selectionMode" class="bulk-actions">
      <span>已选择 {{ selectedIds.size }} 项</span>
      <div class="bulk-buttons">
        <button class="btn btn-ghost" @click="bulkDelete" :disabled="selectedIds.size === 0">
          批量删除
        </button>
        <button class="btn btn-ghost" @click="exitSelectionMode">
          取消
        </button>
      </div>
    </div>
    
    <!-- 选择模式切换 -->
    <div class="list-header">
      <button 
        class="btn btn-ghost" 
        style="padding: 4px 8px; font-size: 12px;"
        @click="toggleSelectionMode"
      >
        {{ selectionMode ? '退出选择' : '批量操作' }}
      </button>
    </div>
    
    <ul>
      <li 
        v-for="n in items" 
        :key="n.id" 
        :ref="el => setupSwipeActions(el, n.id)"
        class="note-item"
        style="padding:12px 0;border-bottom:1px solid var(--border);"
      >
        <div class="row" style="justify-content: space-between; align-items: center;">
          <div class="row" style="align-items: center; gap: 8px; flex: 1;">
            <!-- 选择框 -->
            <input 
              v-if="selectionMode"
              type="checkbox" 
              :checked="selectedIds.has(n.id)"
              @change="toggleSelect(n.id)"
              style="cursor: pointer;"
            />
            <div>
              <strong>#{{ n.id }} · {{ n.title }}</strong>
              <small class="muted" style="margin-left: 8px;">{{ new Date(n.created_at).toLocaleString() }}</small>
            </div>
          </div>
          <div v-if="!selectionMode" class="row" style="gap: 4px;">
            <button 
              class="btn btn-ghost" 
              style="padding: 4px 8px; font-size: 12px;"
              @click="handleEdit(n)"
              title="编辑笔记"
            >
              ✏️ 编辑
            </button>
            <button 
              class="btn btn-ghost" 
              style="padding: 4px 8px; font-size: 12px;"
              @click="handleDelete(n.id)"
              title="删除笔记"
            >
              🗑️ 删除
            </button>
          </div>
        </div>
      <div class="mt-1 muted" v-if="n.source">来源：{{ n.source }}</div>
      <div class="mt-2" style="white-space: pre-wrap;">{{ n.raw.slice(0, 240) }}<span v-if="n.raw.length>240">…</span></div>
      <div class="mt-2" v-if="n.url"><a :href="n.url" target="_blank">原链接</a></div>
    </li>
  </ul>

  <!-- 编辑对话框 -->
  <div v-if="editingNote" class="edit-dialog-overlay" @click.self="cancelEdit">
    <div class="edit-dialog">
      <h3>编辑笔记</h3>
      <div class="mt-2">
        <input 
          v-model="editForm.title" 
          class="input" 
          placeholder="标题（必填）" 
          style="width: 100%; margin-bottom: 8px;"
        />
        <textarea 
          v-model="editForm.raw" 
          class="textarea" 
          placeholder="内容（必填）"
          style="width: 100%; min-height: 200px;"
        ></textarea>
        <input 
          v-model="editForm.source" 
          class="input" 
          placeholder="来源（可选）"
          style="width: 100%; margin-top: 8px;"
        />
        <input 
          v-model="editForm.url" 
          class="input" 
          placeholder="URL（可选）"
          style="width: 100%; margin-top: 8px;"
        />
      </div>
      <div class="row mt-3" style="justify-content: flex-end; gap: 8px;">
        <button class="btn btn-ghost" @click="cancelEdit">取消</button>
        <button class="btn" @click="saveEdit" :disabled="!editForm.title || !editForm.raw">保存</button>
      </div>
    </div>
  </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import { api } from '../api/api'
import { toast } from '../ui/toast'
import { initSwipeDelete, initSwipeActions } from '../utils/touch'

const props = defineProps({ items: { type: Array, default: () => [] } })
const emit = defineEmits(['deleted', 'updated', 'bulk-deleted'])

const editingNote = ref(null)
const editForm = ref({
  title: '',
  raw: '',
  source: '',
  url: ''
})

const selectionMode = ref(false)
const selectedIds = ref(new Set())
const cleanupFunctions = ref([])

// 设置滑动操作（增强版：支持左滑删除、右滑归档）
function setupSwipeActions(el, noteId) {
  if (!el || selectionMode.value) return
  
  // 只在移动端启用滑动操作
  if (window.innerWidth > 768) return
  
  const cleanup = initSwipeActions(el, {
    onSwipeLeft: () => {
      if (confirm('确定要删除这条笔记吗？')) {
        handleDelete(noteId)
      }
    },
    onSwipeRight: () => {
      // 右滑归档（可以扩展为完成/归档功能）
      handleArchive(noteId)
    },
    onLongPress: () => {
      // 长按显示操作菜单
      showNoteMenu(noteId)
    }
  }, {
    threshold: 80,
    deleteWidth: 100,
    archiveWidth: 100
  })
  
  if (cleanup) {
    cleanupFunctions.value.push(cleanup)
  }
}

async function handleArchive(noteId) {
  const note = items.value.find(n => n.id === noteId)
  if (!note) return

  const action = note.is_archived ? '取消归档' : '归档'
  if (!confirm(`确定要${action}这条笔记吗？`)) return

  try {
    await api.updateNote(noteId, {
      is_archived: !note.is_archived
    })
    toast(`${action}成功`)
    // 更新本地状态
    note.is_archived = !note.is_archived
    emit('updated', note)
  } catch (err) {
    toast(`${action}失败: ` + err.message)
  }
}

function showNoteMenu(noteId) {
  // 显示操作菜单（编辑、删除、分享等）
  const note = items.value.find(n => n.id === noteId)
  if (note) {
    handleEdit(note)
  }
}

onUnmounted(() => {
  cleanupFunctions.value.forEach(cleanup => cleanup())
  cleanupFunctions.value = []
})

function handleEdit(note) {
  editingNote.value = note
  editForm.value = {
    title: note.title || '',
    raw: note.raw || '',
    source: note.source || '',
    url: note.url || ''
  }
}

function cancelEdit() {
  editingNote.value = null
  editForm.value = { title: '', raw: '', source: '', url: '' }
}

async function saveEdit() {
  if (!editForm.value.title || !editForm.value.raw) {
    toast('标题和内容不能为空')
    return
  }
  
  try {
    await api.updateNote(editingNote.value.id, {
      title: editForm.value.title,
      raw: editForm.value.raw,
      source: editForm.value.source || undefined,
      url: editForm.value.url || undefined
    })
    toast('笔记已更新')
    editingNote.value = null
    emit('updated')
  } catch (err) {
    toast('更新失败: ' + err.message)
  }
}

function toggleSelectionMode() {
  selectionMode.value = !selectionMode.value
  if (!selectionMode.value) {
    selectedIds.value.clear()
  }
}

function exitSelectionMode() {
  selectionMode.value = false
  selectedIds.value.clear()
}

function toggleSelect(id) {
  if (selectedIds.value.has(id)) {
    selectedIds.value.delete(id)
  } else {
    selectedIds.value.add(id)
  }
}

async function bulkDelete() {
  if (selectedIds.value.size === 0) return
  
  if (!confirm(`确定要删除选中的 ${selectedIds.value.size} 条笔记吗？此操作不可恢复。`)) {
    return
  }
  
  try {
    const ids = Array.from(selectedIds.value)
    for (const id of ids) {
      await api.deleteNote(id)
    }
    toast(`已删除 ${ids.length} 条笔记`)
    selectedIds.value.clear()
    selectionMode.value = false
    emit('bulk-deleted', ids)
  } catch (err) {
    toast('批量删除失败: ' + err.message)
  }
}

async function handleDelete(id) {
  if (!confirm('确定要删除这条笔记吗？此操作不可恢复。')) {
    return
  }
  
  try {
    await api.deleteNote(id)
    toast('笔记已删除')
    emit('deleted', id)
  } catch (err) {
    toast('删除失败: ' + err.message)
  }
}
</script>

<style scoped>
.edit-dialog-overlay {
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

.edit-dialog {
  background: white;
  padding: 24px;
  border-radius: 12px;
  max-width: 600px;
  width: 90%;
  max-height: 80vh;
  overflow-y: auto;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.3);
}

.edit-dialog h3 {
  margin: 0 0 16px 0;
}

.input, .textarea {
  padding: 8px 12px;
  border: 1px solid #ddd;
  border-radius: 6px;
  font-size: 14px;
}

.textarea {
  resize: vertical;
  font-family: inherit;
}

.list-header {
  margin-bottom: 12px;
}

.bulk-actions {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px;
  background: var(--card-2, #0f1420);
  border: 1px solid var(--border);
  border-radius: var(--r-sm);
  margin-bottom: 12px;
}

.bulk-buttons {
  display: flex;
  gap: 8px;
}
</style>
