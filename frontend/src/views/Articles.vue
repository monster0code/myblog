<template>
  <div class="articles-page">
    <div class="container">
      <div class="row align-items-start">
        <div class="col-lg-9">
          <div class="d-flex justify-content-between align-items-center mb-4">
            <h2>文章列表</h2>
            <router-link v-if="isLoggedIn" to="/articles/edit" class="btn btn-primary">
              <i class="fas fa-plus me-2"></i>写文章
            </router-link>
          </div>

          <!-- 搜索框 -->
          <div class="card mb-4">
            <div class="card-body">
              <div class="search-box position-relative">
                <i class="fas fa-search search-icon"></i>
                <input 
                  type="text" 
                  class="form-control" 
                  v-model="searchQuery" 
                  placeholder="搜索文章..."
                  @input="handleSearch"
                >
                <button v-if="searchQuery" @click="clearSearch" 
                        class="btn btn-sm btn-outline-secondary clear-search">
                  <i class="fas fa-times"></i>
                </button>
              </div>
            </div>
          </div>

          <!-- 文章列表 -->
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
                <p class="card-text text-muted">{{ article.summary || article.content.substring(0, 200) + '...' }}</p>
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

            <!-- 分页 -->
            <nav v-if="totalPages > 1">
              <ul class="pagination justify-content-center">
                <li class="page-item" :class="{ disabled: currentPage === 1 }">
                  <a class="page-link" href="#" @click.prevent="changePage(currentPage - 1)">上一页</a>
                </li>
                <li v-for="page in visiblePages" :key="page" 
                    class="page-item" :class="{ active: page === currentPage }">
                  <a class="page-link" href="#" @click.prevent="changePage(page)">{{ page }}</a>
                </li>
                <li class="page-item" :class="{ disabled: currentPage === totalPages }">
                  <a class="page-link" href="#" @click.prevent="changePage(currentPage + 1)">下一页</a>
                </li>
              </ul>
            </nav>
          </div>
        </div>

        <!-- 侧边栏 -->
        <div class="col-lg-3">
          <!-- 添加顶部间距，与左侧文章对齐 -->
          <div class="sidebar-top-spacing"></div>
          
          <div class="card mb-4">
            <div class="card-header d-flex justify-content-between align-items-center">
              <h5 class="mb-0">分类</h5>
              <button v-if="selectedCategory" @click="clearCategoryFilter" 
                      class="btn btn-sm btn-outline-secondary">
                <i class="fas fa-times"></i> 清除
              </button>
            </div>
            <div class="card-body">
              <div v-for="category in categories" :key="category.id" class="mb-2">
                <a href="#" class="text-decoration-none" 
                   :class="{ 'text-primary fw-bold': selectedCategory === category.id }"
                   @click="filterByCategory(category.id)">
                  {{ category.name }}
                </a>
              </div>
            </div>
          </div>

          <div class="card">
            <div class="card-header d-flex justify-content-between align-items-center">
              <h5 class="mb-0">热门标签</h5>
              <button v-if="selectedTag" @click="clearTagFilter" 
                      class="btn btn-sm btn-outline-secondary">
                <i class="fas fa-times"></i> 清除
              </button>
            </div>
            <div class="card-body">
              <div class="tags">
                <span v-for="tag in tags" :key="tag.id" 
                      class="badge me-2 mb-2" 
                      :style="{ 
                        backgroundColor: selectedTag === tag.id ? '#dc3545' : tag.color, 
                        color: 'white',
                        border: selectedTag === tag.id ? '2px solid #dc3545' : 'none'
                      }"
                      @click="filterByTag(tag.id)">
                  {{ tag.name }}
                </span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import { ref, computed, onMounted } from 'vue'
import axios from 'axios'

export default {
  name: 'Articles',
  setup() {
    const articles = ref([])
    const categories = ref([])
    const tags = ref([])
    const loading = ref(true)
    const searchQuery = ref('')
    const selectedCategory = ref(null)
    const selectedTag = ref(null)
    const currentPage = ref(1)
    const totalPages = ref(1)
    const total = ref(0)
    const limit = 10

    const isLoggedIn = computed(() => {
      return !!localStorage.getItem('token')
    })

    const visiblePages = computed(() => {
      const pages = []
      const start = Math.max(1, currentPage.value - 2)
      const end = Math.min(totalPages.value, currentPage.value + 2)
      
      for (let i = start; i <= end; i++) {
        pages.push(i)
      }
      return pages
    })

    const fetchArticles = async () => {
      loading.value = true
      try {
        const params = {
          page: currentPage.value,
          limit: limit
        }
        
        if (searchQuery.value) {
          params.search = searchQuery.value
        }
        
        if (selectedCategory.value) {
          params.category_id = selectedCategory.value
        }
        
        if (selectedTag.value) {
          params.tag_id = selectedTag.value
        }
        
        const response = await axios.get('http://localhost:8081/api/articles', { params })
        articles.value = response.data.articles
        total.value = response.data.total
        totalPages.value = Math.ceil(total.value / limit)
      } catch (error) {
        console.error('Failed to fetch articles:', error)
      } finally {
        loading.value = false
      }
    }

    const fetchCategories = async () => {
      try {
        const response = await axios.get('http://localhost:8081/api/categories')
        categories.value = response.data.categories
      } catch (error) {
        console.error('Failed to fetch categories:', error)
      }
    }

    const fetchTags = async () => {
      try {
        const response = await axios.get('http://localhost:8081/api/tags')
        tags.value = response.data.tags
      } catch (error) {
        console.error('Failed to fetch tags:', error)
      }
    }

    const formatDate = (dateString) => {
      return new Date(dateString).toLocaleDateString('zh-CN')
    }

    let searchTimeout = null

    const handleSearch = () => {
      // 清除之前的定时器
      if (searchTimeout) {
        clearTimeout(searchTimeout)
      }
      
      // 设置新的定时器，防抖500ms
      searchTimeout = setTimeout(() => {
        currentPage.value = 1
        fetchArticles()
      }, 500)
    }

    const changePage = (page) => {
      if (page >= 1 && page <= totalPages.value) {
        currentPage.value = page
        fetchArticles()
      }
    }

    const filterByCategory = (categoryId) => {
      // 实现分类过滤
      selectedCategory.value = categoryId
      selectedTag.value = null // 清除标签选择
      currentPage.value = 1
      fetchArticles()
    }

    const filterByTag = (tagId) => {
      // 实现标签过滤
      selectedTag.value = tagId
      selectedCategory.value = null // 清除分类选择
      currentPage.value = 1
      fetchArticles()
    }

    const clearSearch = () => {
      searchQuery.value = ''
      selectedCategory.value = null
      selectedTag.value = null
      currentPage.value = 1
      fetchArticles()
    }

    const clearCategoryFilter = () => {
      selectedCategory.value = null
      currentPage.value = 1
      fetchArticles()
    }

    const clearTagFilter = () => {
      selectedTag.value = null
      currentPage.value = 1
      fetchArticles()
    }

    onMounted(() => {
      fetchArticles()
      fetchCategories()
      fetchTags()
    })

    return {
      articles,
      categories,
      tags,
      loading,
      searchQuery,
      selectedCategory,
      selectedTag,
      currentPage,
      totalPages,
      isLoggedIn,
      visiblePages,
      formatDate,
      handleSearch,
      changePage,
      filterByCategory,
      filterByTag,
      clearSearch,
      clearCategoryFilter,
      clearTagFilter
    }
  }
}
</script>

<style scoped>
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

.search-box {
  position: relative;
}

.search-icon {
  position: absolute;
  left: 10px;
  top: 50%;
  transform: translateY(-50%);
  color: #6c757d;
  z-index: 2;
}

.search-box input {
  padding-left: 35px;
  padding-right: 40px;
}

.clear-search {
  position: absolute;
  right: 5px;
  top: 50%;
  transform: translateY(-50%);
  z-index: 2;
  padding: 0.25rem 0.5rem;
  font-size: 0.75rem;
}

.card-header .btn {
  font-size: 0.75rem;
  padding: 0.25rem 0.5rem;
}

.card-header .btn:hover {
  background-color: #dc3545;
  border-color: #dc3545;
  color: white;
}

.tags .badge {
  cursor: pointer;
  transition: all 0.3s ease;
}

.tags .badge:hover {
  opacity: 0.8;
  transform: scale(1.05);
}

.sidebar-top-spacing {
  height: 0;
  margin-top: 4rem; /* 调整以匹配左侧标题高度 + mb-4 间距 */
  margin-bottom: 0;
}

/* 确保左侧标题和右侧搜索框对齐 */
.col-lg-8 h2 {
  margin-top: 0;
  padding-top: 0;
}

.col-lg-4 .card:first-of-type {
  margin-top: 0;
}
</style> 