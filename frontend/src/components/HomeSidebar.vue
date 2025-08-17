<template>
  <div class="home-sidebar">
    <!-- 小窝公告栏 -->
    <div class="card mb-4 notice-board">
      <div class="card-body">
        <h6 class="card-title text-primary mb-2">小窝公告栏</h6>
        <p class="card-text text-muted mb-0">{{ currentUser.signature || '天行健,君子以自强不息' }}</p>
      </div>
    </div>

    <!-- 片刻 -->
    <div class="card mb-4 moments">
      <div class="card-body">
        <h6 class="card-title text-dark mb-2">片刻</h6>
        <p class="card-text text-muted mb-3">孩儿立志出乡关,学不成名誓不还</p>
        
        <!-- 导航链接 -->
        <div class="nav-links">
          <router-link to="/" class="nav-link">
            <i class="fas fa-home me-2"></i>首页
          </router-link>
          <router-link to="/articles" class="nav-link">
            <i class="fas fa-book-open me-2"></i>文章
          </router-link>
          <router-link to="/talks" class="nav-link">
            <i class="fas fa-comment me-2"></i>说说
          </router-link>
          <router-link to="/archive" class="nav-link">
            <i class="fas fa-clock me-2"></i>归档
          </router-link>
        </div>
      </div>
    </div>

    <!-- 个人简介 -->
    <div class="card profile-card">
      <div class="card-body">
        <h6 class="card-title text-dark mb-3">个人简介</h6>
        
        <!-- 头像和姓名 -->
        <div class="text-center mb-3">
          <img 
            :src="currentUser.avatar || '/images/default-avatar.jpg'" 
            :alt="currentUser.nickname || 'Avatar'"
            class="avatar rounded-circle mb-2"
          />
          <h6 class="text-primary mb-1">{{ currentUser.nickname || currentUser.username || '用户' }}</h6>
          <div class="description">
            <span class="dots">•••</span>
            <span class="text-muted">{{ currentUser.description || '重度精神内耗患者' }}</span>
            <span class="dots">•••</span>
          </div>
        </div>

        <!-- 统计数据 -->
        <div class="stats mb-3">
          <div class="row text-center">
            <div class="col-4">
              <div class="stat-item">
                <div class="stat-number">{{ siteStats.article_count || 0 }}</div>
                <div class="stat-label">文章</div>
              </div>
            </div>
            <div class="col-4">
              <div class="stat-item">
                <div class="stat-number">{{ siteStats.category_count || 0 }}</div>
                <div class="stat-label">分类</div>
              </div>
            </div>
            <div class="col-4">
              <div class="stat-item">
                <div class="stat-number">{{ siteStats.tag_count || 0 }}</div>
                <div class="stat-label">标签</div>
              </div>
            </div>
          </div>
        </div>

        <!-- 链接 -->
        <div class="links">
          <div class="link-section text-center mb-3">
            <i class="fas fa-link me-2"></i>Links
          </div>
          <div class="social-links d-flex justify-content-center gap-3">
            <!-- 音乐链接 -->
            <a v-if="currentUser.music && currentUser.music.trim()" :href="currentUser.music" target="_blank" class="link-item" title="Music">
              <i class="fas fa-music"></i>
            </a>
            <span v-else class="link-item" title="Music (未设置)">
              <i class="fas fa-music"></i>
            </span>
            
            <!-- Bilibili链接 -->
            <a v-if="currentUser.bilibili && currentUser.bilibili.trim()" :href="currentUser.bilibili" target="_blank" class="link-item" title="Bilibili">
              <i class="fab fa-bilibili"></i>
            </a>
            <span v-else class="link-item" title="Bilibili (未设置)">
              <i class="fab fa-bilibili"></i>
            </span>
            
            <!-- GitHub链接 -->
            <a v-if="currentUser.github && currentUser.github.trim()" :href="currentUser.github" target="_blank" class="link-item" title="GitHub">
              <i class="fab fa-github"></i>
            </a>
            <span v-else class="link-item" title="GitHub (未设置)">
              <i class="fab fa-github"></i>
            </span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import { ref, onMounted, computed } from 'vue'
import axios from 'axios'
import { useAuthStore } from '@/stores/auth'

export default {
  name: 'HomeSidebar',
  setup() {
    const authStore = useAuthStore()
    const siteStats = ref({})
    const loading = ref(true)
    const currentUser = ref({})

    const fetchUserStats = async () => {
      try {
        console.log('🔍 获取统计数据...')
        
        // 获取管理员信息
        console.log('   获取管理员信息...')
        console.log('token', authStore.token.value)
        const userResponse = await axios.get(
          'http://localhost:8081/api/stats/admin',
          {
            headers: {
              Authorization: `Bearer ${authStore.token.value}`
            }
          }
        )
        console.log('   管理员信息成功:', userResponse.data)
        
        if (userResponse.data.user) {
          // 直接设置当前用户信息
          currentUser.value = userResponse.data.user
          console.log('   设置当前用户:', currentUser.value)
          
          // 同时更新认证store
          authStore.updateUser(userResponse.data.user)
        }
        
        // 获取网站总体统计
        const statsResponse = await axios.get('http://localhost:8081/api/stats/site')
        console.log('   网站统计成功:', statsResponse.data)
        siteStats.value = statsResponse.data
        
      } catch (error) {
        console.error('❌ 获取统计数据失败:', error)
        console.error('   状态码:', error.response?.status)
        console.error('   错误信息:', error.response?.data)
        
        // 设置默认值
        siteStats.value = {
          article_count: 0,
          category_count: 0,
          tag_count: 0
        }
      }
    }

    onMounted(async () => {
      console.log('🏠 侧边栏组件挂载')
      await fetchUserStats()
      loading.value = false
      console.log('   最终currentUser:', currentUser.value)
    })

    return {
      currentUser,
      siteStats,
      loading
    }
  }
}
</script>

<style scoped>
.home-sidebar {
  margin-top: 4rem;
}

.notice-board {
  background-color: #e3f2fd;
  border: none;
  border-radius: 12px;
}

.moments {
  background-color: #e3f2fd;
  border: none;
  border-radius: 12px;
}

.profile-card {
  border: none;
  border-radius: 12px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.avatar {
  width: 80px;
  height: 80px;
  object-fit: cover;
  border: 3px solid #e3f2fd;
}

.description {
  font-size: 0.875rem;
}

.dots {
  color: #dc3545;
  font-size: 0.75rem;
  margin: 0 0.5rem;
}

.stats {
  border-top: 1px solid #e9ecef;
  border-bottom: 1px solid #e9ecef;
  padding: 1rem 0;
}

.stat-item {
  padding: 0.5rem;
}

.stat-number {
  font-size: 1.25rem;
  font-weight: bold;
  color: #007bff;
}

.stat-label {
  font-size: 0.75rem;
  color: #6c757d;
  margin-top: 0.25rem;
}

.nav-links {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.nav-link {
  color: #6c757d;
  text-decoration: none;
  padding: 0.5rem;
  border-radius: 6px;
  transition: all 0.3s ease;
}

.nav-link:hover {
  background-color: #f8f9fa;
  color: #007bff;
  text-decoration: none;
}

.nav-link.router-link-active {
  background-color: #007bff;
  color: white;
}

.links {
  margin-top: 1rem;
}

.link-item {
  display: block;
  color: #6c757d;
  text-decoration: none;
  padding: 0.5rem 0;
  transition: color 0.3s ease;
}

.link-item:hover {
  color: #007bff;
  text-decoration: none;
}

.social-links .link-item {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  border-radius: 50%;
  background-color: #f8f9fa;
  color: #6c757d;
  text-decoration: none;
  transition: all 0.3s ease;
  font-size: 1.1rem;
  cursor: pointer;
  position: relative;
  z-index: 1;
  pointer-events: auto;
}

.social-links .link-item:hover {
  background-color: #007bff;
  color: white;
  transform: translateY(-2px);
  box-shadow: 0 4px 8px rgba(0, 123, 255, 0.3);
}

/* 占位符样式（未设置链接时） */
.social-links .link-item:not([href]) {
  opacity: 0.5;
  cursor: not-allowed;
}

.social-links .link-item:not([href]):hover {
  background-color: #f8f9fa;
  color: #6c757d;
  transform: none;
  box-shadow: none;
}

.link-section {
  color: #6c757d;
  font-weight: 500;
  margin-bottom: 0.5rem;
}

hr {
  border-color: #e9ecef;
  margin: 0.5rem 0;
}

.card-title {
  font-weight: 600;
  margin-bottom: 1rem;
}

.text-primary {
  color: #007bff !important;
}

.text-dark {
  color: #343a40 !important;
}

.text-muted {
  color: #6c757d !important;
}
</style> 