<template>
  <div class="home">
    <!-- 英雄区域 -->
    <div class="hero-section text-center py-5 mb-5">
      <div class="container">
        <h1 class="display-4 fw-bold text-primary mb-3">
          欢迎来到 MyBlog
        </h1>
        <p class="lead text-muted mb-4">
          分享技术，记录生活，探索世界的美好
        </p>
        <router-link to="/articles" class="btn btn-primary btn-lg">
          开始阅读
        </router-link>
      </div>
    </div>

    <!-- 最新文章 -->
    <div class="container">
      <div class="row align-items-start">
        <div class="col-lg-9">
          <h2 class="mb-4">最新文章</h2>
          <div v-if="loading" class="text-center py-5">
            <div class="loading"></div>
            <p class="mt-3">加载中...</p>
          </div>
          <div v-else-if="articles.length === 0" class="text-center py-5">
            <p class="text-muted">暂无文章</p>
          </div>
          <div v-else>
            <div v-for="article in articles" :key="article.id" class="card mb-4 article-card">
              <div class="card-body">
                <div class="d-flex justify-content-between align-items-start mb-2">
                  <h5 class="card-title">
                    <router-link :to="`/articles/${article.id}`" class="article-title">
                      {{ article.title }}
                    </router-link>
                  </h5>
                  <span v-if="article.status === 'draft'" class="badge bg-warning">草稿</span>
                </div>
                <p class="card-text text-muted">{{ article.summary || article.content.substring(0, 150) + '...' }}</p>
                <div class="d-flex justify-content-between align-items-center">
                  <div class="article-meta">
                    <small>
                      <i class="fas fa-user me-1"></i>{{ article.author.username }}
                      <i class="fas fa-calendar ms-3 me-1"></i>{{ formatDate(article.created_at) }}
                      <i class="fas fa-eye ms-3 me-1"></i>{{ article.view_count }}
                      <i class="fas fa-heart ms-3 me-1"></i>{{ article.like_count }}
                    </small>
                  </div>
                  <div class="tags">
                    <span v-for="tag in article.tags" :key="tag.id" 
                          class="badge me-1" 
                          :style="{ backgroundColor: tag.color, color: 'white' }">
                      {{ tag.name }}
                    </span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- 侧边栏 -->
        <div class="col-lg-3">
          <HomeSidebar />
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import { ref, onMounted } from 'vue'
import axios from 'axios'
import HomeSidebar from '@/components/HomeSidebar.vue'

export default {
  name: 'Home',
  components: {
    HomeSidebar
  },
  setup() {
    const articles = ref([])
    const loading = ref(true)

    const fetchArticles = async () => {
      try {
        loading.value = true
        const response = await axios.get('http://localhost:8081/api/articles?limit=5')
        articles.value = response.data.articles
      } catch (error) {
        console.error('Failed to fetch articles:', error)
      } finally {
        loading.value = false
      }
    }

    const formatDate = (dateString) => {
      return new Date(dateString).toLocaleDateString('zh-CN')
    }

    onMounted(() => {
      fetchArticles()
    })

    return {
      articles,
      loading,
      formatDate
    }
  }
}
</script>

<style scoped>
.hero-section {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  border-radius: 0 0 30px 30px;
  margin-bottom: 2rem;
}

.hero-section h1 {
  color: white !important;
}

.hero-section .lead {
  color: rgba(255, 255, 255, 0.9) !important;
}

.card-title {
  margin-bottom: 0.5rem;
}

.article-title {
  color: var(--text-dark);
  text-decoration: none;
  font-weight: 600;
}

.article-title:hover {
  color: var(--primary-color);
}

.tags .badge {
  cursor: pointer;
  transition: opacity 0.3s ease;
}

.tags .badge:hover {
  opacity: 0.8;
}
</style> 