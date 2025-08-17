<template>
  <div class="register-page">
    <div class="container">
      <div class="row justify-content-center">
        <div class="col-md-6 col-lg-4">
          <div class="card shadow-lg">
            <div class="card-header text-center">
              <h4 class="mb-0">用户注册</h4>
            </div>
            <div class="card-body">
              <form @submit.prevent="handleRegister">
                <div class="mb-3">
                  <label for="username" class="form-label">用户名</label>
                  <input 
                    type="text" 
                    class="form-control" 
                    id="username" 
                    v-model="form.username"
                    required
                    minlength="3"
                  >
                </div>
                <div class="mb-3">
                  <label for="email" class="form-label">邮箱</label>
                  <input 
                    type="email" 
                    class="form-control" 
                    id="email" 
                    v-model="form.email"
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
                    minlength="6"
                  >
                </div>
                <div class="d-grid">
                  <button type="submit" class="btn btn-primary" :disabled="loading">
                    <span v-if="loading" class="loading me-2"></span>
                    {{ loading ? '注册中...' : '注册' }}
                  </button>
                </div>
              </form>
              
              <div class="text-center mt-3">
                <p class="mb-0">已有账号？ 
                  <router-link to="/login" class="text-primary">立即登录</router-link>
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
import axios from 'axios'

export default {
  name: 'Register',
  setup() {
    const router = useRouter()
    const loading = ref(false)
    const form = ref({
      username: '',
      email: '',
      password: ''
    })

    const handleRegister = async () => {
      loading.value = true
      try {
        const response = await axios.post('http://localhost:8081/api/auth/register', form.value)
        alert('注册成功！请登录')
        router.push('/login')
      } catch (error) {
        console.error('Register failed:', error)
        alert('注册失败：' + (error.response?.data?.error || '未知错误'))
      } finally {
        loading.value = false
      }
    }

    return {
      form,
      loading,
      handleRegister
    }
  }
}
</script>

<style scoped>
.register-page {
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