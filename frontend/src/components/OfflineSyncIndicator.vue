<template>
  <div v-if="showIndicator" class="offline-sync-indicator" :class="{ 'syncing': isSyncing }">
    <div class="sync-content">
      <span class="sync-icon">{{ syncIcon }}</span>
      <span class="sync-text">{{ syncText }}</span>
      <button 
        v-if="!isOnline && syncStatus.pending > 0" 
        class="sync-btn"
        @click="manualSync"
        :disabled="isSyncing"
      >
        {{ isSyncing ? '同步中...' : '立即同步' }}
      </button>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useOfflineSync } from '../composables/useOfflineSync'

const { syncStatus, isOnline, isSyncing, manualSync } = useOfflineSync()

const showIndicator = computed(() => {
  return !isOnline.value || syncStatus.value.pending > 0 || syncStatus.value.failed > 0
})

const syncIcon = computed(() => {
  if (!isOnline.value) return '📴'
  if (isSyncing.value) return '🔄'
  if (syncStatus.value.pending > 0) return '⏳'
  if (syncStatus.value.failed > 0) return '⚠️'
  return '✅'
})

const syncText = computed(() => {
  if (!isOnline.value) {
    return '离线模式'
  }
  if (isSyncing.value) {
    return '正在同步...'
  }
  if (syncStatus.value.pending > 0) {
    return `${syncStatus.value.pending} 项待同步`
  }
  if (syncStatus.value.failed > 0) {
    return `${syncStatus.value.failed} 项同步失败`
  }
  return '已同步'
})
</script>

<style scoped>
.offline-sync-indicator {
  position: fixed;
  top: 60px;
  left: 50%;
  transform: translateX(-50%);
  background: var(--card, #121724);
  border: 1px solid var(--border, #1a2130);
  border-radius: 8px;
  padding: 8px 16px;
  z-index: 1000;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.2);
  animation: slideDown 0.3s ease-out;
}

@keyframes slideDown {
  from {
    transform: translateX(-50%) translateY(-100%);
    opacity: 0;
  }
  to {
    transform: translateX(-50%) translateY(0);
    opacity: 1;
  }
}

.sync-content {
  display: flex;
  align-items: center;
  gap: 8px;
  color: var(--text, #e8edf7);
  font-size: 14px;
}

.sync-icon {
  font-size: 16px;
}

.sync-text {
  flex: 1;
}

.sync-btn {
  padding: 4px 8px;
  background: var(--primary, #6aa1ff);
  color: white;
  border: none;
  border-radius: 4px;
  font-size: 12px;
  cursor: pointer;
}

.sync-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.offline-sync-indicator.syncing .sync-icon {
  animation: spin 1s linear infinite;
}

@keyframes spin {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}
</style>

