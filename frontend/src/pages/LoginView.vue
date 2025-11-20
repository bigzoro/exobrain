<template>
  <div class="login-page">
    <div class="login-background">
      <div class="bg-gradient"></div>
      <div class="bg-pattern"></div>
    </div>
    
    <div class="login-container">
      <div class="login-card" :class="{ 'register-mode': isRegister }">
        <div class="login-header">
          <div class="logo-wrapper">
            <div class="logo-icon">
              <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                <path d="M12 2L2 7L12 12L22 7L12 2Z" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
                <path d="M2 17L12 22L22 17" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
                <path d="M2 12L12 17L22 12" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
              </svg>
            </div>
            <h1 class="login-title">Exobrain</h1>
          </div>
          <p class="login-subtitle">个人外脑和智能助理</p>
        </div>

        <transition name="fade">
          <div v-if="error" class="error-message">
            <svg class="error-icon" viewBox="0 0 20 20" fill="currentColor">
              <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clip-rule="evenodd"/>
            </svg>
            <span>{{ error }}</span>
          </div>
        </transition>

        <form @submit.prevent="handleSubmit" class="login-form">
          <div class="form-group">
            <label for="username">
              <svg class="label-icon" viewBox="0 0 20 20" fill="currentColor">
                <path d="M10 9a3 3 0 100-6 3 3 0 000 6zm-7 9a7 7 0 1114 0H3z"/>
              </svg>
              用户名
            </label>
            <div class="input-wrapper">
              <input
                  id="username"
                  v-model="form.username"
                  type="text"
                  class="input"
                  placeholder="请输入用户名（3-64个字符）"
                  required
                  autocomplete="username"
                  :class="{ 'has-value': form.username }"
              />
            </div>
          </div>

          <transition name="slide">
            <div v-if="isRegister" class="form-group">
              <label for="email">
                <svg class="label-icon" viewBox="0 0 20 20" fill="currentColor">
                  <path d="M2.003 5.884L10 9.882l7.997-3.998A2 2 0 0016 4H4a2 2 0 00-1.997 1.884z"/>
                  <path d="M18 8.118l-8 4-8-4V14a2 2 0 002 2h12a2 2 0 002-2V8.118z"/>
                </svg>
                邮箱（可选）
              </label>
              <div class="input-wrapper">
                <input
                    id="email"
                    v-model="form.email"
                    type="email"
                    class="input"
                    placeholder="请输入邮箱"
                    autocomplete="email"
                    :class="{ 'has-value': form.email }"
                />
              </div>
            </div>
          </transition>

          <div class="form-group">
            <label for="password">
              <svg class="label-icon" viewBox="0 0 20 20" fill="currentColor">
                <path fill-rule="evenodd" d="M5 9V7a5 5 0 0110 0v2a2 2 0 012 2v5a2 2 0 01-2 2H5a2 2 0 01-2-2v-5a2 2 0 012-2zm8-2v2H7V7a3 3 0 016 0z" clip-rule="evenodd"/>
              </svg>
              密码
            </label>
            <div class="input-wrapper">
              <input
                  id="password"
                  v-model="form.password"
                  type="password"
                  class="input"
                  :placeholder="isRegister ? '请输入密码（至少6个字符）' : '请输入密码'"
                  required
                  autocomplete="current-password"
                  :class="{ 'has-value': form.password }"
              />
            </div>
          </div>

          <button
              type="submit"
              class="btn-submit"
              :disabled="pending"
              :class="{ 'loading': pending }"
          >
            <span v-if="!pending" class="btn-text">
              {{ isRegister ? '注册' : '登录' }}
            </span>
            <span v-else class="btn-loading">
              <svg class="spinner" viewBox="0 0 24 24">
                <circle cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" fill="none" stroke-dasharray="32" stroke-dashoffset="32">
                  <animate attributeName="stroke-dasharray" dur="2s" values="0 32;16 16;0 32;0 32" repeatCount="indefinite"/>
                  <animate attributeName="stroke-dashoffset" dur="2s" values="0;-16;-32;-32" repeatCount="indefinite"/>
                </circle>
              </svg>
              {{ isRegister ? '注册中...' : '登录中...' }}
            </span>
          </button>
        </form>

        <div class="login-footer">
          <div class="divider">
            <span></span>
          </div>
          <button
              class="link"
              @click="toggleMode"
          >
            {{ isRegister ? '已有账号？去登录' : '没有账号？去注册' }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '../api/api'

const router = useRouter()

const isRegister = ref(false)
const pending = ref(false)
const error = ref('')

const form = ref({
  username: '',
  email: '',
  password: ''
})

function toggleMode() {
  isRegister.value = !isRegister.value
  error.value = ''
  form.value = { username: '', email: '', password: '' }
}

async function handleSubmit() {
  error.value = ''
  
  if (!form.value.username.trim()) {
    error.value = '请输入用户名'
    return
  }

  if (isRegister.value) {
    if (form.value.password.length < 6) {
      error.value = '密码长度至少6个字符'
      return
    }
  }

  pending.value = true

  try {
    let res
    if (isRegister.value) {
      res = await api.register(form.value.username, form.value.email, form.value.password)
    } else {
      res = await api.login(form.value.username, form.value.password)
    }

    // request 函数返回的是 data.data，即 {token, user, expires_at}
    if (res && res.token) {
      // 保存 Token
      localStorage.setItem('auth_token', res.token)
      localStorage.setItem('auth_user', JSON.stringify(res.user))
      
      // 跳转到首页
      router.push('/')
    } else {
      error.value = '操作失败'
    }
  } catch (e) {
    console.error('auth error', e)
    error.value = e.message || '网络错误，请重试'
  } finally {
    pending.value = false
  }
}

onMounted(() => {
  // 如果已登录，跳转到首页
  if (localStorage.getItem('auth_token')) {
    router.push('/')
  }
})
</script>

<style scoped>
.login-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
  position: relative;
  overflow: hidden;
}

.login-background {
  position: absolute;
  inset: 0;
  z-index: 0;
}

.bg-gradient {
  position: absolute;
  width: 100%;
  height: 100%;
  background: 
    radial-gradient(1200px 800px at 70% -10%, rgba(106,161,255,.15), transparent 55%),
    radial-gradient(800px 600px at 30% 80%, rgba(106,161,255,.08), transparent 50%),
    var(--bg);
  animation: gradient-shift 20s ease infinite;
}

@keyframes gradient-shift {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.8; }
}

.bg-pattern {
  position: absolute;
  width: 100%;
  height: 100%;
  background-image: 
    radial-gradient(circle at 1px 1px, rgba(106,161,255,.03) 1px, transparent 0);
  background-size: 40px 40px;
  opacity: 0.5;
}

.login-container {
  width: 100%;
  max-width: 420px;
  position: relative;
  z-index: 1;
  animation: fade-in-up 0.6s ease-out;
}

@keyframes fade-in-up {
  from {
    opacity: 0;
    transform: translateY(20px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.login-card {
  background: linear-gradient(180deg, rgba(255,255,255,.03), rgba(255,255,255,.01)), var(--card);
  border: 1px solid var(--border);
  border-radius: var(--r-xl);
  padding: 48px 40px;
  box-shadow: 
    0 20px 60px rgba(0,0,0,.3),
    0 0 0 1px rgba(106,161,255,.1);
  backdrop-filter: blur(20px) saturate(180%);
  transition: all 0.3s ease;
  position: relative;
  overflow: hidden;
}

.login-card::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 2px;
  background: linear-gradient(90deg, transparent, var(--primary), transparent);
  opacity: 0.6;
}

.login-card:hover {
  box-shadow: 
    0 24px 70px rgba(0,0,0,.35),
    0 0 0 1px rgba(106,161,255,.15);
  transform: translateY(-2px);
}

.login-header {
  text-align: center;
  margin-bottom: 36px;
}

.logo-wrapper {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 12px;
  margin-bottom: 12px;
}

.logo-icon {
  width: 40px;
  height: 40px;
  color: var(--primary);
  display: flex;
  align-items: center;
  justify-content: center;
  animation: float 3s ease-in-out infinite;
}

@keyframes float {
  0%, 100% { transform: translateY(0); }
  50% { transform: translateY(-8px); }
}

.logo-icon svg {
  width: 100%;
  height: 100%;
  filter: drop-shadow(0 0 8px rgba(106,161,255,.4));
}

.login-title {
  font-size: 36px;
  font-weight: 700;
  margin: 0;
  background: linear-gradient(135deg, var(--primary), var(--primary-600), #8bb5ff);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
  letter-spacing: -0.5px;
}

.login-subtitle {
  color: var(--muted);
  font-size: 15px;
  margin: 0;
  font-weight: 400;
}

.error-message {
  display: flex;
  align-items: center;
  gap: 10px;
  background: color-mix(in oklab, var(--danger) 15%, transparent);
  border: 1px solid color-mix(in oklab, var(--danger) 40%, transparent);
  color: var(--danger);
  padding: 14px 16px;
  border-radius: var(--r-md);
  margin-bottom: 24px;
  font-size: 14px;
  animation: shake 0.4s ease;
}

@keyframes shake {
  0%, 100% { transform: translateX(0); }
  25% { transform: translateX(-8px); }
  75% { transform: translateX(8px); }
}

.error-icon {
  width: 18px;
  height: 18px;
  flex-shrink: 0;
}

.fade-enter-active, .fade-leave-active {
  transition: all 0.3s ease;
}

.fade-enter-from, .fade-leave-to {
  opacity: 0;
  transform: translateY(-10px);
}

.login-form {
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.form-group {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.form-group label {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 14px;
  font-weight: 500;
  color: var(--text);
}

.label-icon {
  width: 16px;
  height: 16px;
  color: var(--muted);
  flex-shrink: 0;
}

.input-wrapper {
  position: relative;
}

.input {
  width: 100%;
  padding: 14px 16px;
  border: 1px solid var(--border);
  border-radius: var(--r-md);
  background: var(--input);
  color: var(--text);
  font-size: 15px;
  font-family: inherit;
  transition: all 0.25s cubic-bezier(0.4, 0, 0.2, 1);
  box-sizing: border-box;
}

.input:hover {
  border-color: color-mix(in oklab, var(--primary) 30%, transparent);
}

.input:focus {
  outline: none;
  border-color: var(--primary);
  background: color-mix(in oklab, var(--input) 100%, var(--primary) 2%);
  box-shadow: 
    0 0 0 3px color-mix(in oklab, var(--primary) 15%, transparent),
    0 4px 12px rgba(106,161,255,.1);
  transform: translateY(-1px);
}

.input.has-value {
  border-color: color-mix(in oklab, var(--primary) 40%, transparent);
}

.input::placeholder {
  color: var(--muted);
  opacity: 0.6;
}

.btn-submit {
  width: 100%;
  padding: 14px 24px;
  margin-top: 8px;
  background: linear-gradient(135deg, var(--primary), var(--primary-600));
  color: #fff;
  border: none;
  border-radius: var(--r-md);
  font-size: 15px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.25s cubic-bezier(0.4, 0, 0.2, 1);
  box-shadow: 
    0 6px 20px rgba(106,161,255,.3),
    0 0 0 0 rgba(106,161,255,.5);
  position: relative;
  overflow: hidden;
}

.btn-submit::before {
  content: '';
  position: absolute;
  top: 50%;
  left: 50%;
  width: 0;
  height: 0;
  border-radius: 50%;
  background: rgba(255,255,255,.2);
  transform: translate(-50%, -50%);
  transition: width 0.6s, height 0.6s;
}

.btn-submit:hover:not(:disabled) {
  background: linear-gradient(135deg, var(--primary-600), var(--primary-700));
  box-shadow: 
    0 8px 24px rgba(106,161,255,.4),
    0 0 0 4px rgba(106,161,255,.1);
  transform: translateY(-2px);
}

.btn-submit:active:not(:disabled) {
  transform: translateY(0);
  box-shadow: 
    0 4px 12px rgba(106,161,255,.3),
    0 0 0 2px rgba(106,161,255,.2);
}

.btn-submit:disabled {
  opacity: 0.7;
  cursor: not-allowed;
  transform: none;
}

.btn-text {
  position: relative;
  z-index: 1;
}

.btn-loading {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 10px;
  position: relative;
  z-index: 1;
}

.spinner {
  width: 18px;
  height: 18px;
  color: currentColor;
}

.login-footer {
  margin-top: 32px;
}

.divider {
  display: flex;
  align-items: center;
  margin-bottom: 20px;
}

.divider span {
  flex: 1;
  height: 1px;
  background: linear-gradient(90deg, transparent, var(--border), transparent);
}

.link {
  display: block;
  text-align: center;
  background: none;
  border: none;
  color: var(--primary);
  cursor: pointer;
  font-size: 14px;
  padding: 8px;
  border-radius: var(--r-sm);
  transition: all 0.2s ease;
  text-decoration: none;
}

.link:hover {
  color: var(--primary-600);
  background: color-mix(in oklab, var(--primary) 8%, transparent);
}

.slide-enter-active, .slide-leave-active {
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  overflow: hidden;
}

.slide-enter-from {
  opacity: 0;
  max-height: 0;
  margin-top: 0;
  margin-bottom: 0;
}

.slide-enter-to {
  opacity: 1;
  max-height: 100px;
}

.slide-leave-from {
  opacity: 1;
  max-height: 100px;
}

.slide-leave-to {
  opacity: 0;
  max-height: 0;
  margin-top: 0;
  margin-bottom: 0;
}

/* 注册模式特殊样式 */
.login-card.register-mode {
  padding-bottom: 48px;
}

.login-card.register-mode::before {
  background: linear-gradient(90deg, transparent, var(--success), transparent);
}

@media (max-width: 480px) {
  .login-card {
    padding: 36px 28px;
  }
  
  .login-title {
    font-size: 30px;
  }
}
</style>

