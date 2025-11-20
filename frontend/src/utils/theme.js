// 主题管理工具

// 定义所有可用主题
export const themes = {
  dark: {
    name: '深色',
    icon: '🌙',
    colors: {
      '--bg': '#0b0d12',
      '--bg-soft': '#0e131d',
      '--card': '#121724',
      '--card-2': '#0f1420',
      '--text': '#e8edf7',
      '--muted': '#9aa4b2',
      '--border': '#1a2130',
      '--input': '#0f1320',
      '--primary': '#6aa1ff',
      '--primary-600': '#5a8ff0',
      '--primary-700': '#4578d9',
      '--success': '#47d18c',
      '--warning': '#ffc857',
      '--danger': '#ff6b6b',
    },
    bodyGradient: 'radial-gradient(1200px 800px at 70% -10%, rgba(80,120,255,.14), transparent 55%), var(--bg)',
  },
  light: {
    name: '浅色',
    icon: '☀️',
    colors: {
      '--bg': '#ffffff',
      '--bg-soft': '#f8f9fa',
      '--card': '#ffffff',
      '--card-2': '#f5f6f8',
      '--text': '#1a1f2e',
      '--muted': '#6b7280',
      '--border': '#e5e7eb',
      '--input': '#ffffff',
      '--primary': '#3b82f6',
      '--primary-600': '#2563eb',
      '--primary-700': '#1d4ed8',
      '--success': '#10b981',
      '--warning': '#f59e0b',
      '--danger': '#ef4444',
    },
    bodyGradient: 'linear-gradient(135deg, rgba(59,130,246,.05) 0%, transparent 50%), var(--bg)',
  },
  auto: {
    name: '跟随系统',
    icon: '🔄',
    colors: null, // 动态根据系统偏好设置
    bodyGradient: null,
  },
  blue: {
    name: '蓝色',
    icon: '💙',
    colors: {
      '--bg': '#0a1628',
      '--bg-soft': '#0d1b2f',
      '--card': '#132238',
      '--card-2': '#0f1a2d',
      '--text': '#e0e7ff',
      '--muted': '#9ca3af',
      '--border': '#1e293b',
      '--input': '#0f172a',
      '--primary': '#60a5fa',
      '--primary-600': '#3b82f6',
      '--primary-700': '#2563eb',
      '--success': '#34d399',
      '--warning': '#fbbf24',
      '--danger': '#f87171',
    },
    bodyGradient: 'radial-gradient(1200px 800px at 70% -10%, rgba(59,130,246,.18), transparent 55%), var(--bg)',
  },
  green: {
    name: '绿色',
    icon: '💚',
    colors: {
      '--bg': '#0a1f0f',
      '--bg-soft': '#0d2514',
      '--card': '#13281a',
      '--card-2': '#0f1f15',
      '--text': '#e0f2e9',
      '--muted': '#9ca3af',
      '--border': '#1e2e24',
      '--input': '#0f1a12',
      '--primary': '#4ade80',
      '--primary-600': '#22c55e',
      '--primary-700': '#16a34a',
      '--success': '#34d399',
      '--warning': '#fbbf24',
      '--danger': '#f87171',
    },
    bodyGradient: 'radial-gradient(1200px 800px at 70% -10%, rgba(34,197,94,.18), transparent 55%), var(--bg)',
  },
  purple: {
    name: '紫色',
    icon: '💜',
    colors: {
      '--bg': '#1a0f28',
      '--bg-soft': '#1f132f',
      '--card': '#252038',
      '--card-2': '#1f1a2d',
      '--text': '#f3e8ff',
      '--muted': '#a78bfa',
      '--border': '#2e1f3b',
      '--input': '#1f172a',
      '--primary': '#a78bfa',
      '--primary-600': '#8b5cf6',
      '--primary-700': '#7c3aed',
      '--success': '#34d399',
      '--warning': '#fbbf24',
      '--danger': '#f87171',
    },
    bodyGradient: 'radial-gradient(1200px 800px at 70% -10%, rgba(139,92,246,.18), transparent 55%), var(--bg)',
  },
}

// 获取当前主题
export function getCurrentTheme() {
  return localStorage.getItem('theme') || 'dark'
}

// 设置主题
export function setTheme(themeName) {
  if (!themes[themeName]) {
    console.warn(`主题 "${themeName}" 不存在，使用默认主题 "dark"`)
    themeName = 'dark'
  }

  const theme = themes[themeName]
  const root = document.documentElement

  if (themeName === 'auto') {
    // 自动模式：根据系统偏好设置
    const prefersDark = window.matchMedia('(prefers-color-scheme: dark)').matches
    const systemTheme = prefersDark ? 'dark' : 'light'
    applyThemeColors(themes[systemTheme], root)
  } else {
    // 应用指定主题的颜色
    applyThemeColors(theme, root)
  }

  // 保存主题选择
  localStorage.setItem('theme', themeName)

  // 触发主题变更事件
  window.dispatchEvent(new CustomEvent('theme-changed', { detail: { theme: themeName } }))
}

// 应用主题颜色
function applyThemeColors(theme, root) {
  if (!theme.colors) return

  // 应用所有颜色变量
  Object.entries(theme.colors).forEach(([key, value]) => {
    root.style.setProperty(key, value)
  })

  // 应用背景渐变
  if (theme.bodyGradient) {
    document.body.style.background = theme.bodyGradient
  }
}

// 初始化主题（在应用启动时调用）
export function initTheme() {
  const savedTheme = getCurrentTheme()
  setTheme(savedTheme)

  // 如果使用自动模式，监听系统主题变化
  if (savedTheme === 'auto') {
    const mediaQuery = window.matchMedia('(prefers-color-scheme: dark)')
    mediaQuery.addEventListener('change', () => {
      setTheme('auto') // 重新应用自动主题
    })
  }
}

// 获取所有可用主题列表
export function getAvailableThemes() {
  return Object.entries(themes).map(([key, theme]) => ({
    key,
    name: theme.name,
    icon: theme.icon,
  }))
}

