<template>
  <div 
    ref="containerRef" 
    class="virtual-list-container"
    :style="{ height: containerHeight + 'px', overflow: 'auto' }"
    @scroll="handleScroll"
  >
    <!-- 占位符：上方未渲染的项目 -->
    <div :style="{ height: offsetY + 'px' }"></div>
    
    <!-- 可见区域的项目 -->
    <div class="virtual-list-items">
      <slot 
        v-for="item in visibleItems" 
        :key="getItemKey(item, item.index)"
        :item="item.data"
        :index="item.index"
      />
    </div>
    
    <!-- 占位符：下方未渲染的项目 -->
    <div :style="{ height: (totalHeight - offsetY - visibleHeight) + 'px' }"></div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'

const props = defineProps({
  items: {
    type: Array,
    required: true
  },
  itemHeight: {
    type: Number,
    default: 50
  },
  containerHeight: {
    type: Number,
    default: 400
  },
  overscan: {
    type: Number,
    default: 3 // 上下额外渲染的项目数
  },
  getItemKey: {
    type: Function,
    default: (item, index) => item?.id || index
  }
})

const containerRef = ref(null)
const scrollTop = ref(0)

// 计算可见区域
const visibleStart = computed(() => {
  const start = Math.floor(scrollTop.value / props.itemHeight)
  return Math.max(0, start - props.overscan)
})

const visibleEnd = computed(() => {
  const end = Math.ceil((scrollTop.value + props.containerHeight) / props.itemHeight)
  return Math.min(props.items.length, end + props.overscan)
})

const visibleItems = computed(() => {
  const items = []
  for (let i = visibleStart.value; i < visibleEnd.value; i++) {
    items.push({
      data: props.items[i],
      index: i
    })
  }
  return items
})

const totalHeight = computed(() => {
  return props.items.length * props.itemHeight
})

const offsetY = computed(() => {
  return visibleStart.value * props.itemHeight
})

const visibleHeight = computed(() => {
  return (visibleEnd.value - visibleStart.value) * props.itemHeight
})

function handleScroll(event) {
  scrollTop.value = event.target.scrollTop
}

// 监听items变化，重置滚动位置（可选）
watch(() => props.items.length, () => {
  // 可以在这里添加逻辑，比如保持滚动位置或滚动到底部
})

onMounted(() => {
  // 组件挂载后的初始化逻辑
})

onUnmounted(() => {
  // 清理逻辑
})
</script>

<style scoped>
.virtual-list-container {
  position: relative;
  overflow-y: auto;
  overflow-x: hidden;
  -webkit-overflow-scrolling: touch; /* iOS平滑滚动 */
}

.virtual-list-items {
  position: relative;
}
</style>

