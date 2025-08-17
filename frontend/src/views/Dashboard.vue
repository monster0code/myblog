<template>
  <div class="dashboard-page">
    <div class="container">
      <div class="row justify-content-center">
        <div class="col-lg-10">
          <div class="card">
            <div class="card-header d-flex justify-content-between align-items-center">
              <h4 class="mb-0">管理后台</h4>
              <router-link to="/articles/edit" class="btn btn-primary">
                <i class="fas fa-plus me-2"></i>创建文章
              </router-link>
            </div>
            <div class="card-body">
              <div class="row">
                <div class="col-md-4">
                  <div class="card text-center mb-3">
                    <div class="card-body">
                      <h5 class="card-title">{{ stats.totalArticles }}</h5>
                      <p class="card-text">总文章数</p>
                    </div>
                  </div>
                </div>
                <div class="col-md-4">
                  <div class="card text-center mb-3">
                    <div class="card-body">
                      <h5 class="card-title">{{ stats.publishedArticles }}</h5>
                      <p class="card-text">已发布</p>
                    </div>
                  </div>
                </div>
                <div class="col-md-4">
                  <div class="card text-center mb-3">
                    <div class="card-body">
                      <h5 class="card-title">{{ stats.draftArticles }}</h5>
                      <p class="card-text">草稿</p>
                    </div>
                  </div>
                </div>
              </div>

              <h5 class="mt-4 mb-3">我的文章</h5>
              <div v-if="loading" class="text-center py-3">
                <div class="spinner-border" role="status">
                  <span class="visually-hidden">加载中...</span>
                </div>
              </div>
              <div v-else-if="myArticles.length === 0" class="text-center py-3">
                <p class="text-muted">暂无文章</p>
                <router-link to="/articles/edit" class="btn btn-primary">创建第一篇文章</router-link>
              </div>
              <div v-else class="table-responsive">
                <table class="table table-hover">
                  <thead>
                    <tr>
                      <th>标题</th>
                      <th>状态</th>
                      <th>创建时间</th>
                      <th>操作</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="article in myArticles" :key="article.id">
                      <td>
                        <router-link :to="`/articles/${article.id}`" class="text-decoration-none">
                          {{ article.title }}
                        </router-link>
                      </td>
                      <td>
                        <span :class="getStatusBadgeClass(article.status)">
                          {{ article.status === 'published' ? '已发布' : '草稿' }}
                        </span>
                      </td>
                      <td>{{ formatDate(article.created_at) }}</td>
                      <td>
                        <router-link :to="`/articles/edit/${article.id}`" class="btn btn-sm btn-outline-primary me-2">
                          编辑
                        </router-link>
                        <button @click="deleteArticle(article.id)" class="btn btn-sm btn-outline-danger">
                          删除
                        </button>
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import { ref, onMounted } from 'vue'
import axios from 'axios'

export default {
  name: 'Dashboard',
  setup() {
    const loading = ref(true)
    const myArticles = ref([])
    const stats = ref({
      totalArticles: 0,
      publishedArticles: 0,
      draftArticles: 0
    })

    const fetchMyArticles = async () => {
      try {
        const token = localStorage.getItem('token')
        const response = await axios.get('http://localhost:8081/api/articles/my', {
          headers: { Authorization: `Bearer ${token}` }
        })
        myArticles.value = response.data.articles
        
        // 计算统计信息
        stats.value.totalArticles = myArticles.value.length
        stats.value.publishedArticles = myArticles.value.filter(a => a.status === 'published').length
        stats.value.draftArticles = myArticles.value.filter(a => a.status === 'draft').length
      } catch (error) {
        console.error('Failed to fetch articles:', error)
      } finally {
        loading.value = false
      }
    }

    const deleteArticle = async (articleId) => {
      if (!confirm('确定要删除这篇文章吗？')) return
      
      try {
        const token = localStorage.getItem('token')
        await axios.delete(`http://localhost:8081/api/articles/${articleId}`, {
          headers: { Authorization: `Bearer ${token}` }
        })
        await fetchMyArticles()
        alert('文章删除成功')
      } catch (error) {
        console.error('Failed to delete article:', error)
        alert('删除失败')
      }
    }

    const formatDate = (dateString) => {
      return new Date(dateString).toLocaleDateString('zh-CN')
    }

    const getStatusBadgeClass = (status) => {
      return status === 'published' ? 'badge bg-success' : 'badge bg-warning'
    }

    onMounted(() => {
      fetchMyArticles()
    })

    return {
      loading,
      myArticles,
      stats,
      deleteArticle,
      formatDate,
      getStatusBadgeClass
    }
  }
}
</script> 