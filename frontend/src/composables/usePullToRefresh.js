/**
 * 下拉刷新组合式函数
 */
import { ref, onMounted, onUnmounted } from 'vue'
import { initPullToRefresh } from '../utils/touch'

export function usePullToRefresh(containerRef, onRefresh) {
  const isRefreshing = ref(false)
  let cleanup = null

  onMounted(() => {
    if (containerRef.value) {
      cleanup = initPullToRefresh(containerRef.value, async (done) => {
        isRefreshing.value = true
        try {
          await onRefresh()
        } finally {
          isRefreshing.value = false
          if (done) done()
        }
      })
    }
  })

  onUnmounted(() => {
    if (cleanup) {
      cleanup()
    }
  })

  return {
    isRefreshing
  }
}

