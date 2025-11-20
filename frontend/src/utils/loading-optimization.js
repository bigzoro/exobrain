/**
 * 启动速度优化
 * 骨架屏、预加载、代码分割等
 */

/**
 * 创建骨架屏
 */
export function createSkeletonScreen(container, type = 'list') {
  const skeleton = document.createElement('div')
  skeleton.className = 'skeleton-screen'

  switch (type) {
    case 'list':
      skeleton.innerHTML = `
        <div class="skeleton-item">
          <div class="skeleton-line skeleton-title"></div>
          <div class="skeleton-line skeleton-text"></div>
          <div class="skeleton-line skeleton-text short"></div>
        </div>
        <div class="skeleton-item">
          <div class="skeleton-line skeleton-title"></div>
          <div class="skeleton-line skeleton-text"></div>
          <div class="skeleton-line skeleton-text short"></div>
        </div>
        <div class="skeleton-item">
          <div class="skeleton-line skeleton-title"></div>
          <div class="skeleton-line skeleton-text"></div>
          <div class="skeleton-line skeleton-text short"></div>
        </div>
      `
      break
    case 'card':
      skeleton.innerHTML = `
        <div class="skeleton-card">
          <div class="skeleton-line skeleton-title"></div>
          <div class="skeleton-line skeleton-text"></div>
          <div class="skeleton-line skeleton-text"></div>
          <div class="skeleton-line skeleton-text short"></div>
        </div>
      `
      break
    case 'dashboard':
      skeleton.innerHTML = `
        <div class="skeleton-grid">
          <div class="skeleton-card"></div>
          <div class="skeleton-card"></div>
          <div class="skeleton-card"></div>
          <div class="skeleton-card"></div>
        </div>
      `
      break
  }

  // 添加样式
  if (!document.querySelector('#skeleton-styles')) {
    const style = document.createElement('style')
    style.id = 'skeleton-styles'
    style.textContent = `
      .skeleton-screen {
        padding: 16px;
      }
      .skeleton-item, .skeleton-card {
        background: var(--card, #121724);
        border: 1px solid var(--border, #1a2130);
        border-radius: 8px;
        padding: 16px;
        margin-bottom: 12px;
      }
      .skeleton-line {
        height: 16px;
        background: linear-gradient(90deg, 
          var(--card-2, #0f1420) 0%, 
          var(--border, #1a2130) 50%, 
          var(--card-2, #0f1420) 100%);
        background-size: 200% 100%;
        animation: skeleton-loading 1.5s ease-in-out infinite;
        border-radius: 4px;
        margin-bottom: 8px;
      }
      .skeleton-title {
        width: 60%;
        height: 20px;
      }
      .skeleton-text {
        width: 100%;
      }
      .skeleton-text.short {
        width: 80%;
      }
      .skeleton-grid {
        display: grid;
        grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
        gap: 16px;
      }
      @keyframes skeleton-loading {
        0% {
          background-position: 200% 0;
        }
        100% {
          background-position: -200% 0;
        }
      }
    `
    document.head.appendChild(style)
  }

  container.appendChild(skeleton)
  return skeleton
}

/**
 * 移除骨架屏
 */
export function removeSkeletonScreen(skeleton) {
  if (skeleton && skeleton.parentElement) {
    skeleton.remove()
  }
}

/**
 * 预加载关键数据
 */
export async function preloadCriticalData() {
  try {
    const { api } = await import('../api/api')
    
    // 并行预加载
    const [reminders, notes] = await Promise.all([
      api.listReminders().catch(() => []),
      api.listNotes().catch(() => [])
    ])

    // 缓存到 localStorage
    localStorage.setItem('preload_reminders', JSON.stringify(reminders))
    localStorage.setItem('preload_notes', JSON.stringify(notes))
    localStorage.setItem('preload_timestamp', Date.now().toString())

    return { reminders, notes }
  } catch (error) {
    console.error('预加载失败:', error)
    return { reminders: [], notes: [] }
  }
}

/**
 * 获取预加载的数据
 */
export function getPreloadedData() {
  const timestamp = parseInt(localStorage.getItem('preload_timestamp') || '0')
  const now = Date.now()
  
  // 如果数据超过5分钟，认为过期
  if (now - timestamp > 5 * 60 * 1000) {
    return null
  }

  try {
    const reminders = JSON.parse(localStorage.getItem('preload_reminders') || '[]')
    const notes = JSON.parse(localStorage.getItem('preload_notes') || '[]')
    return { reminders, notes }
  } catch (e) {
    return null
  }
}

/**
 * 智能预加载（根据使用习惯）
 */
export function initSmartPreload() {
  // 记录访问模式
  const accessPattern = JSON.parse(localStorage.getItem('access_pattern') || '{}')
  const currentHour = new Date().getHours()
  
  // 根据时间预加载
  if (currentHour >= 9 && currentHour <= 18) {
    // 工作时间，预加载提醒和笔记
    preloadCriticalData()
  }

  // 记录当前访问
  const today = new Date().toISOString().split('T')[0]
  if (!accessPattern[today]) {
    accessPattern[today] = []
  }
  accessPattern[today].push({
    hour: currentHour,
    path: window.location.pathname
  })

  // 只保留最近7天
  const sevenDaysAgo = new Date(Date.now() - 7 * 24 * 60 * 60 * 1000).toISOString().split('T')[0]
  Object.keys(accessPattern).forEach(date => {
    if (date < sevenDaysAgo) {
      delete accessPattern[date]
    }
  })

  localStorage.setItem('access_pattern', JSON.stringify(accessPattern))
}

/**
 * 延迟加载非关键资源
 */
export function lazyLoadResources() {
  // 图片懒加载
  if ('IntersectionObserver' in window) {
    const imageObserver = new IntersectionObserver((entries, observer) => {
      entries.forEach(entry => {
        if (entry.isIntersecting) {
          const img = entry.target
          if (img.dataset.src) {
            img.src = img.dataset.src
            img.removeAttribute('data-src')
            observer.unobserve(img)
          }
        }
      })
    })

    document.querySelectorAll('img[data-src]').forEach(img => {
      imageObserver.observe(img)
    })
  }

  // 路由懒加载（Vue Router 已支持）
  // 组件懒加载
  const componentObserver = new IntersectionObserver((entries) => {
    entries.forEach(entry => {
      if (entry.isIntersecting) {
        const component = entry.target
        if (component.dataset.component) {
          // 动态加载组件
          import(`../components/${component.dataset.component}.vue`).then(module => {
            // 渲染组件
          })
        }
      }
    })
  })

  document.querySelectorAll('[data-component]').forEach(el => {
    componentObserver.observe(el)
  })
}

