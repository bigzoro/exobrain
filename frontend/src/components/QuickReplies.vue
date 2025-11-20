<template>
  <div v-if="show && replies.length > 0" class="quick-replies">
    <div class="quick-replies-label">快速回复：</div>
    <div class="quick-replies-list">
      <button
        v-for="(reply, index) in replies"
        :key="index"
        class="quick-reply-btn"
        @click="handleReply(reply)"
      >
        {{ reply }}
      </button>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  show: {
    type: Boolean,
    default: true
  },
  context: {
    type: String,
    default: ''
  }
})

const emit = defineEmits(['reply'])

// 根据上下文生成快速回复
const replies = computed(() => {
  const context = props.context.toLowerCase()
  
  // 通用回复
  const commonReplies = ['好的', '收到', '稍后处理', '知道了']
  
  // 根据上下文定制
  if (context.includes('提醒') || context.includes('安排')) {
    return ['好的，我会记得', '已记录', '稍后提醒我', ...commonReplies]
  }
  
  if (context.includes('问题') || context.includes('帮助')) {
    return ['明白了', '谢谢', '好的', ...commonReplies]
  }
  
  if (context.includes('完成') || context.includes('任务')) {
    return ['已完成', '好的', '收到', ...commonReplies]
  }
  
  return commonReplies
})

function handleReply(reply) {
  emit('reply', reply)
}
</script>

<style scoped>
.quick-replies {
  padding: 12px 16px;
  background: var(--card-2, #0f1420);
  border-top: 1px solid var(--border, #1a2130);
}

.quick-replies-label {
  font-size: 12px;
  color: var(--muted, #9aa4b2);
  margin-bottom: 8px;
}

.quick-replies-list {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.quick-reply-btn {
  padding: 6px 12px;
  background: var(--card, #121724);
  border: 1px solid var(--border, #1a2130);
  border-radius: 16px;
  color: var(--text, #e8edf7);
  font-size: 13px;
  cursor: pointer;
  transition: all 0.2s;
  white-space: nowrap;
}

.quick-reply-btn:hover {
  background: var(--primary, #6aa1ff);
  border-color: var(--primary, #6aa1ff);
  color: white;
}

.quick-reply-btn:active {
  transform: scale(0.95);
}
</style>

