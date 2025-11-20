<template>
  <div class="fab-container">
    <!-- 主按钮 -->
    <button 
      class="fab"
      :class="{ 'fab-expanded': showMenu }"
      @click="toggleMenu"
      ref="fabButton"
    >
      <span class="fab-icon" :class="{ 'fab-icon-rotate': showMenu }">+</span>
    </button>

    <!-- 遮罩层（放在菜单之前，确保菜单在其之上） -->
    <transition name="fab-overlay">
      <div 
        v-if="showMenu" 
        class="fab-overlay"
        @click="closeMenu"
      ></div>
    </transition>

    <!-- 快捷菜单 -->
    <transition name="fab-menu">
      <div v-if="showMenu" class="fab-menu" @click.stop>
        <button 
          class="fab-menu-item"
          @click.stop="handleQuickAction('note')"
          title="新建笔记"
        >
          <span class="fab-menu-icon">📝</span>
          <span class="fab-menu-label">笔记</span>
        </button>
        <button 
          class="fab-menu-item"
          @click.stop="handleQuickAction('reminder')"
          title="新建提醒"
        >
          <span class="fab-menu-icon">⏰</span>
          <span class="fab-menu-label">提醒</span>
        </button>
        <button 
          class="fab-menu-item"
          @click.stop="handleQuickAction('voice')"
          title="语音输入"
        >
          <span class="fab-menu-icon">🎤</span>
          <span class="fab-menu-label">语音</span>
        </button>
        <button 
          class="fab-menu-item"
          @click.stop="handleQuickAction('camera')"
          title="拍照识别"
        >
          <span class="fab-menu-icon">📷</span>
          <span class="fab-menu-label">拍照</span>
        </button>
        <button 
          class="fab-menu-item"
          @click.stop="handleQuickAction('chat')"
          title="AI对话"
        >
          <span class="fab-menu-icon">💬</span>
          <span class="fab-menu-label">对话</span>
        </button>
      </div>
    </transition>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'

const router = useRouter()
const showMenu = ref(false)
const fabButton = ref(null)

function toggleMenu() {
  showMenu.value = !showMenu.value
}

function closeMenu(e) {
  // 阻止事件冒泡
  if (e) {
    e.stopPropagation()
  }
  showMenu.value = false
}


function handleQuickAction(action) {
  closeMenu()

  switch (action) {
    case 'note':
      router.push('/notes')
      // 触发新建笔记事件
      setTimeout(() => {
        window.dispatchEvent(new CustomEvent('quick-create-note'))
      }, 100)
      break
    case 'reminder':
      router.push('/reminders')
      setTimeout(() => {
        window.dispatchEvent(new CustomEvent('quick-create-reminder'))
      }, 100)
      break
    case 'voice':
      // 触发语音输入
      window.dispatchEvent(new CustomEvent('quick-voice-input'))
      break
    case 'camera':
      // 触发相机扫描
      window.dispatchEvent(new CustomEvent('quick-camera-scan'))
      break
    case 'chat':
      router.push('/chat')
      break
  }
}

// 点击外部关闭菜单
function handleClickOutside(e) {
  if (showMenu.value && !e.target.closest('.fab-container')) {
    closeMenu()
  }
}

onMounted(() => {
  document.addEventListener('click', handleClickOutside)
})

onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
})
</script>

<style scoped>
.fab-container {
  position: fixed;
  bottom: 20px;
  right: 20px;
  z-index: 1000;
  pointer-events: none; /* 允许点击穿透到子元素 */
}

.fab-container > * {
  pointer-events: auto; /* 子元素可以接收点击事件 */
}

.fab {
  width: 56px;
  height: 56px;
  border-radius: 50%;
  background: var(--primary, #6aa1ff);
  color: white;
  border: none;
  box-shadow: 0 4px 12px rgba(106, 161, 255, 0.4);
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  position: relative;
  z-index: 1001;
  user-select: none; /* 防止文本选择 */
}

.fab:hover {
  transform: scale(1.1);
  box-shadow: 0 6px 16px rgba(106, 161, 255, 0.5);
}

.fab:active {
  transform: scale(0.95);
}

.fab-icon {
  font-size: 28px;
  font-weight: 300;
  line-height: 1;
  transition: transform 0.3s;
}

.fab-icon-rotate {
  transform: rotate(45deg);
}

.fab-menu {
  position: absolute;
  bottom: 70px;
  right: 0;
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin-bottom: 12px;
  z-index: 1002; /* 确保菜单在遮罩层之上 */
}

.fab-menu-item {
  width: 48px;
  height: 48px;
  border-radius: 50%;
  background: var(--card, #121724);
  border: 1px solid var(--border, #1a2130);
  color: var(--text, #e8edf7);
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 4px;
  cursor: pointer;
  transition: all 0.2s;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.2);
  position: relative;
  z-index: 1003; /* 确保菜单项可以点击 */
  pointer-events: auto; /* 确保可以接收点击事件 */
  user-select: none; /* 防止文本选择 */
}

.fab-menu-item:hover {
  transform: scale(1.1);
  background: var(--card-2, #0f1420);
}

.fab-menu-item:active {
  transform: scale(0.95);
}

.fab-menu-icon {
  font-size: 20px;
  line-height: 1;
}

.fab-menu-label {
  font-size: 10px;
  opacity: 0.8;
}

.fab-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.3);
  z-index: 999; /* 降低遮罩层 z-index，确保菜单在其之上 */
  backdrop-filter: blur(2px);
  pointer-events: auto; /* 确保遮罩层可以接收点击事件 */
}

/* 动画 */
.fab-menu-enter-active,
.fab-menu-leave-active {
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
}

.fab-menu-enter-from {
  opacity: 0;
  transform: translateY(10px) scale(0.8);
}

.fab-menu-leave-to {
  opacity: 0;
  transform: translateY(10px) scale(0.8);
}

.fab-overlay-enter-active,
.fab-overlay-leave-active {
  transition: opacity 0.3s;
}

.fab-overlay-enter-from,
.fab-overlay-leave-to {
  opacity: 0;
}

</style>

