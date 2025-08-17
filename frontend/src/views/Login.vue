<template>
  <div class="login-page">
    <div class="container">
      <div class="row justify-content-center">
        <div class="col-md-6 col-lg-4">
          <div class="card shadow-lg">
            <div class="card-header text-center">
              <h4 class="mb-0">用户登录</h4>
            </div>
            <div class="card-body">
              <form @submit.prevent="handleLogin">
                <div class="mb-3">
                  <label for="username" class="form-label">用户名</label>
                  <input 
                    type="text" 
                    class="form-control" 
                    id="username" 
                    v-model="form.username"
                    required
                  >
                </div>
                <div class="mb-3">
                  <label for="password" class="form-label">密码</label>
                  <input 
                    type="password" 
                    class="form-control" 
                    id="password" 
                    v-model="form.password"
                    required
                  >
                </div>
                <div class="d-grid">
                  <button type="submit" class="btn btn-primary" :disabled="loading">
                    <span v-if="loading" class="loading me-2"></span>
                    {{ loading ? '登录中...' : '登录' }}
                  </button>
                </div>
              </form>
              
              <div class="text-center mt-3">
                <p class="mb-0">还没有账号？ 
                  <router-link to="/register" class="text-primary">立即注册</router-link>
                </p>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import axios from 'axios'

export default {
  name: 'Login',
  setup() {
    const router = useRouter()
    const authStore = useAuthStore()
    const loading = ref(false)
    const form = ref({
      username: '',
      password: ''
    })

    const handleLogin = async () => {
      loading.value = true
      try {
        const response = await axios.post('http://localhost:8081/api/users/login', form.value)
        
        // 使用认证store保存用户信息
        authStore.login(response.data.user, response.data.token)
        
        // 跳转到首页
        router.push('/')
      } catch (error) {
        console.error('Login failed:', error)
        alert('登录失败，请检查用户名和密码')
      } finally {
        loading.value = false
      }
    }

    return {
      form,
      loading,
      handleLogin
    }
  }
}
</script>

<style scoped>
.login-page {
  min-height: 80vh;
  display: flex;
  align-items: center;
}

.card {
  border-radius: 15px;
}

.card-header {
  background: linear-gradient(135deg, var(--primary-color) 0%, var(--accent-color) 100%);
  color: white;
  border-radius: 15px 15px 0 0 !important;
}
</style> 