/**
 * 触摸操作工具函数
 * 支持滑动删除、长按菜单等
 */

/**
 * 初始化滑动删除功能
 * @param {HTMLElement} element - 要添加滑动删除的元素
 * @param {Function} onDelete - 删除回调函数
 * @param {Object} options - 配置选项
 */
export function initSwipeDelete(element, onDelete, options = {}) {
  const {
    threshold = 80, // 滑动阈值（像素）
    deleteWidth = 100, // 删除按钮宽度
    animationDuration = 300 // 动画时长（毫秒）
  } = options

  let startX = 0
  let currentX = 0
  let isDragging = false
  let deleteButton = null

  // 创建删除按钮
  function createDeleteButton() {
    if (deleteButton) return deleteButton
    
    deleteButton = document.createElement('button')
    deleteButton.className = 'swipe-delete-btn'
    deleteButton.innerHTML = '🗑️ 删除'
    deleteButton.style.cssText = `
      position: absolute;
      right: 0;
      top: 0;
      bottom: 0;
      width: ${deleteWidth}px;
      background: var(--danger);
      color: white;
      border: none;
      display: flex;
      align-items: center;
      justify-content: center;
      cursor: pointer;
      z-index: 10;
    `
    deleteButton.addEventListener('click', () => {
      if (onDelete) {
        onDelete()
      }
      resetSwipe()
    })
    
    element.style.position = 'relative'
    element.style.overflow = 'hidden'
    element.appendChild(deleteButton)
    
    return deleteButton
  }

  function resetSwipe() {
    element.style.transform = 'translateX(0)'
    currentX = 0
    isDragging = false
  }

  // 触摸开始
  function handleTouchStart(e) {
    if (e.touches && e.touches.length > 0) {
      startX = e.touches[0].clientX
    } else {
      startX = e.clientX
    }
    isDragging = true
    createDeleteButton()
  }

  // 触摸移动
  function handleTouchMove(e) {
    if (!isDragging) return
    
    e.preventDefault()
    
    if (e.touches && e.touches.length > 0) {
      currentX = e.touches[0].clientX - startX
    } else {
      currentX = e.clientX - startX
    }
    
    // 限制滑动方向（只能向左滑动）
    if (currentX > 0) {
      currentX = 0
    }
    
    // 限制最大滑动距离
    if (Math.abs(currentX) > deleteWidth) {
      currentX = -deleteWidth
    }
    
    element.style.transform = `translateX(${currentX}px)`
    element.style.transition = 'none'
  }

  // 触摸结束
  function handleTouchEnd() {
    if (!isDragging) return
    
    isDragging = false
    element.style.transition = `transform ${animationDuration}ms ease-out`
    
    // 判断是否超过阈值
    if (Math.abs(currentX) >= threshold) {
      // 滑动到删除位置
      element.style.transform = `translateX(-${deleteWidth}px)`
    } else {
      // 回弹
      resetSwipe()
    }
  }

  // 绑定事件
  element.addEventListener('touchstart', handleTouchStart, { passive: false })
  element.addEventListener('touchmove', handleTouchMove, { passive: false })
  element.addEventListener('touchend', handleTouchEnd)
  
  // 鼠标事件（用于桌面端测试）
  element.addEventListener('mousedown', handleTouchStart)
  element.addEventListener('mousemove', handleTouchMove)
  element.addEventListener('mouseup', handleTouchEnd)
  element.addEventListener('mouseleave', handleTouchEnd)

  // 返回清理函数
  return () => {
    element.removeEventListener('touchstart', handleTouchStart)
    element.removeEventListener('touchmove', handleTouchMove)
    element.removeEventListener('touchend', handleTouchEnd)
    element.removeEventListener('mousedown', handleTouchStart)
    element.removeEventListener('mousemove', handleTouchMove)
    element.removeEventListener('mouseup', handleTouchEnd)
    element.removeEventListener('mouseleave', handleTouchEnd)
    if (deleteButton) {
      deleteButton.remove()
    }
  }
}

/**
 * 初始化长按菜单
 * @param {HTMLElement} element - 要添加长按菜单的元素
 * @param {Function} onLongPress - 长按回调函数
 * @param {Object} options - 配置选项
 */
export function initLongPress(element, onLongPress, options = {}) {
  const {
    delay = 500, // 长按延迟（毫秒）
    hapticFeedback = true // 是否启用触觉反馈
  } = options

  let pressTimer = null
  let hasLongPressed = false

  function handleTouchStart(e) {
    hasLongPressed = false
    pressTimer = setTimeout(() => {
      hasLongPressed = true
      
      // 触觉反馈
      if (hapticFeedback && navigator.vibrate) {
        navigator.vibrate(50)
      }
      
      if (onLongPress) {
        onLongPress(e)
      }
    }, delay)
  }

  function handleTouchEnd(e) {
    if (pressTimer) {
      clearTimeout(pressTimer)
      pressTimer = null
    }
    
    // 如果已经触发了长按，阻止默认的点击事件
    if (hasLongPressed) {
      e.preventDefault()
      e.stopPropagation()
    }
  }

  function handleTouchMove() {
    if (pressTimer) {
      clearTimeout(pressTimer)
      pressTimer = null
    }
  }

  element.addEventListener('touchstart', handleTouchStart)
  element.addEventListener('touchend', handleTouchEnd)
  element.addEventListener('touchmove', handleTouchMove)
  element.addEventListener('touchcancel', handleTouchMove)

  // 返回清理函数
  return () => {
    element.removeEventListener('touchstart', handleTouchStart)
    element.removeEventListener('touchend', handleTouchEnd)
    element.removeEventListener('touchmove', handleTouchMove)
    element.removeEventListener('touchcancel', handleTouchMove)
    if (pressTimer) {
      clearTimeout(pressTimer)
    }
  }
}

/**
 * 初始化滑动操作（支持左滑删除、右滑归档）
 * @param {HTMLElement} element - 要添加滑动操作的元素
 * @param {Object} callbacks - 回调函数
 * @param {Object} options - 配置选项
 */
export function initSwipeActions(element, callbacks = {}, options = {}) {
  const {
    threshold = 80, // 滑动阈值（像素）
    deleteWidth = 100, // 删除按钮宽度
    archiveWidth = 100, // 归档按钮宽度
    animationDuration = 300 // 动画时长（毫秒）
  } = options

  const {
    onSwipeLeft = null, // 左滑回调（删除）
    onSwipeRight = null, // 右滑回调（归档/完成）
    onLongPress = null // 长按回调
  } = callbacks

  let startX = 0
  let startY = 0
  let currentX = 0
  let currentY = 0
  let isDragging = false
  let deleteButton = null
  let archiveButton = null

  // 创建操作按钮
  function createActionButtons() {
    if (deleteButton || archiveButton) return

    element.style.position = 'relative'
    element.style.overflow = 'hidden'

    // 删除按钮（左侧）
    if (onSwipeLeft) {
      deleteButton = document.createElement('button')
      deleteButton.className = 'swipe-action-btn swipe-delete-btn'
      deleteButton.innerHTML = '🗑️'
      deleteButton.style.cssText = `
        position: absolute;
        left: 0;
        top: 0;
        bottom: 0;
        width: ${deleteWidth}px;
        background: var(--danger, #ff6b6b);
        color: white;
        border: none;
        display: flex;
        align-items: center;
        justify-content: center;
        cursor: pointer;
        z-index: 10;
        font-size: 20px;
      `
      deleteButton.addEventListener('click', () => {
        if (onSwipeLeft) onSwipeLeft()
        resetSwipe()
      })
      element.appendChild(deleteButton)
    }

    // 归档按钮（右侧）
    if (onSwipeRight) {
      archiveButton = document.createElement('button')
      archiveButton.className = 'swipe-action-btn swipe-archive-btn'
      archiveButton.innerHTML = '✓'
      archiveButton.style.cssText = `
        position: absolute;
        right: 0;
        top: 0;
        bottom: 0;
        width: ${archiveWidth}px;
        background: var(--success, #47d18c);
        color: white;
        border: none;
        display: flex;
        align-items: center;
        justify-content: center;
        cursor: pointer;
        z-index: 10;
        font-size: 20px;
      `
      archiveButton.addEventListener('click', () => {
        if (onSwipeRight) onSwipeRight()
        resetSwipe()
      })
      element.appendChild(archiveButton)
    }
  }

  function resetSwipe() {
    element.style.transform = 'translateX(0)'
    currentX = 0
    isDragging = false
  }

  let longPressTimer = null
  let hasLongPressed = false

  // 触摸开始
  function handleTouchStart(e) {
    if (e.touches && e.touches.length > 0) {
      startX = e.touches[0].clientX
      startY = e.touches[0].clientY
    } else {
      startX = e.clientX
      startY = e.clientY
    }
    isDragging = true
    hasLongPressed = false

    // 长按检测
    if (onLongPress) {
      longPressTimer = setTimeout(() => {
        hasLongPressed = true
        if (navigator.vibrate) navigator.vibrate(50)
        if (onLongPress) onLongPress(e)
        resetSwipe()
      }, 500)
    }

    createActionButtons()
  }

  // 触摸移动
  function handleTouchMove(e) {
    if (!isDragging) return

    // 取消长按
    if (longPressTimer) {
      clearTimeout(longPressTimer)
      longPressTimer = null
    }

    e.preventDefault()

    let clientX, clientY
    if (e.touches && e.touches.length > 0) {
      clientX = e.touches[0].clientX
      clientY = e.touches[0].clientY
    } else {
      clientX = e.clientX
      clientY = e.clientY
    }

    currentX = clientX - startX
    currentY = clientY - startY

    // 判断是水平滑动还是垂直滑动
    if (Math.abs(currentY) > Math.abs(currentX)) {
      // 垂直滑动，不处理
      return
    }

    // 限制滑动距离
    const maxSwipe = Math.max(deleteWidth, archiveWidth)
    if (Math.abs(currentX) > maxSwipe) {
      currentX = currentX > 0 ? maxSwipe : -maxSwipe
    }

    element.style.transform = `translateX(${currentX}px)`
    element.style.transition = 'none'
  }

  // 触摸结束
  function handleTouchEnd() {
    if (longPressTimer) {
      clearTimeout(longPressTimer)
      longPressTimer = null
    }

    if (!isDragging || hasLongPressed) {
      isDragging = false
      return
    }

    isDragging = false
    element.style.transition = `transform ${animationDuration}ms ease-out`

    // 判断滑动方向
    if (Math.abs(currentX) >= threshold) {
      if (currentX > 0 && onSwipeRight) {
        // 右滑
        element.style.transform = `translateX(${archiveWidth}px)`
        setTimeout(() => {
          if (onSwipeRight) onSwipeRight()
          resetSwipe()
        }, 100)
      } else if (currentX < 0 && onSwipeLeft) {
        // 左滑
        element.style.transform = `translateX(-${deleteWidth}px)`
        setTimeout(() => {
          if (onSwipeLeft) onSwipeLeft()
          resetSwipe()
        }, 100)
      } else {
        resetSwipe()
      }
    } else {
      resetSwipe()
    }
  }

  // 绑定事件
  element.addEventListener('touchstart', handleTouchStart, { passive: false })
  element.addEventListener('touchmove', handleTouchMove, { passive: false })
  element.addEventListener('touchend', handleTouchEnd)
  element.addEventListener('touchcancel', handleTouchEnd)

  // 鼠标事件（用于桌面端测试）
  element.addEventListener('mousedown', handleTouchStart)
  element.addEventListener('mousemove', handleTouchMove)
  element.addEventListener('mouseup', handleTouchEnd)
  element.addEventListener('mouseleave', handleTouchEnd)

  // 返回清理函数
  return () => {
    element.removeEventListener('touchstart', handleTouchStart)
    element.removeEventListener('touchmove', handleTouchMove)
    element.removeEventListener('touchend', handleTouchEnd)
    element.removeEventListener('touchcancel', handleTouchEnd)
    element.removeEventListener('mousedown', handleTouchStart)
    element.removeEventListener('mousemove', handleTouchMove)
    element.removeEventListener('mouseup', handleTouchEnd)
    element.removeEventListener('mouseleave', handleTouchEnd)
    if (deleteButton) deleteButton.remove()
    if (archiveButton) archiveButton.remove()
    if (longPressTimer) clearTimeout(longPressTimer)
  }
}

/**
 * 初始化下拉刷新
 * @param {HTMLElement} element - 要添加下拉刷新的容器
 * @param {Function} onRefresh - 刷新回调函数
 * @param {Object} options - 配置选项
 */
export function initPullToRefresh(element, onRefresh, options = {}) {
  const {
    threshold = 80, // 下拉阈值（像素）
    resistance = 2.5 // 阻力系数
  } = options

  let startY = 0
  let currentY = 0
  let isPulling = false
  let refreshIndicator = null

  // 创建刷新指示器
  function createRefreshIndicator() {
    if (refreshIndicator) return refreshIndicator

    refreshIndicator = document.createElement('div')
    refreshIndicator.className = 'pull-refresh-indicator'
    refreshIndicator.innerHTML = '⬇️ 下拉刷新'
    refreshIndicator.style.cssText = `
      position: absolute;
      top: -50px;
      left: 50%;
      transform: translateX(-50%);
      padding: 12px 24px;
      background: var(--card, #121724);
      border: 1px solid var(--border, #1a2130);
      border-radius: 24px;
      color: var(--text, #e8edf7);
      font-size: 14px;
      white-space: nowrap;
      z-index: 1000;
      transition: opacity 0.3s;
    `
    element.style.position = 'relative'
    element.appendChild(refreshIndicator)
    return refreshIndicator
  }

  function resetPull() {
    if (refreshIndicator) {
      refreshIndicator.style.opacity = '0'
    }
    element.style.transform = 'translateY(0)'
    element.style.transition = 'transform 0.3s'
    currentY = 0
    isPulling = false
  }

  // 触摸开始
  function handleTouchStart(e) {
    // 只在顶部时才能下拉刷新
    if (element.scrollTop > 0) return

    if (e.touches && e.touches.length > 0) {
      startY = e.touches[0].clientY
    } else {
      startY = e.clientY
    }
    isPulling = true
    createRefreshIndicator()
  }

  // 触摸移动
  function handleTouchMove(e) {
    if (!isPulling || element.scrollTop > 0) return

    let clientY
    if (e.touches && e.touches.length > 0) {
      clientY = e.touches[0].clientY
    } else {
      clientY = e.clientY
    }

    currentY = clientY - startY

    // 只允许向下拉
    if (currentY < 0) {
      currentY = 0
      return
    }

    // 应用阻力
    const pullDistance = currentY / resistance

    if (pullDistance > 0) {
      e.preventDefault()
      element.style.transform = `translateY(${pullDistance}px)`
      element.style.transition = 'none'

      // 更新指示器
      if (refreshIndicator) {
        refreshIndicator.style.opacity = '1'
        if (pullDistance >= threshold) {
          refreshIndicator.innerHTML = '⬆️ 释放刷新'
          refreshIndicator.style.background = 'var(--primary, #6aa1ff)'
        } else {
          refreshIndicator.innerHTML = '⬇️ 下拉刷新'
          refreshIndicator.style.background = 'var(--card, #121724)'
        }
      }
    }
  }

  // 触摸结束
  function handleTouchEnd() {
    if (!isPulling) return

    isPulling = false
    element.style.transition = 'transform 0.3s'

    if (currentY / resistance >= threshold) {
      // 触发刷新
      if (refreshIndicator) {
        refreshIndicator.innerHTML = '🔄 刷新中...'
      }
      if (onRefresh) {
        onRefresh(() => {
          // 刷新完成回调
          resetPull()
        })
      } else {
        resetPull()
      }
    } else {
      resetPull()
    }
  }

  // 绑定事件
  element.addEventListener('touchstart', handleTouchStart, { passive: true })
  element.addEventListener('touchmove', handleTouchMove, { passive: false })
  element.addEventListener('touchend', handleTouchEnd)
  element.addEventListener('touchcancel', handleTouchEnd)

  // 返回清理函数
  return () => {
    element.removeEventListener('touchstart', handleTouchStart)
    element.removeEventListener('touchmove', handleTouchMove)
    element.removeEventListener('touchend', handleTouchEnd)
    element.removeEventListener('touchcancel', handleTouchEnd)
    if (refreshIndicator) refreshIndicator.remove()
  }
}

