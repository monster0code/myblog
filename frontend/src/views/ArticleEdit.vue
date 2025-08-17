<template>
  <div class="article-edit-page">
    <div class="container">
      <div class="row justify-content-center">
        <div class="col-lg-10">
          <div class="card">
            <div class="card-header d-flex justify-content-between align-items-center">
              <h4 class="mb-0">{{ isEdit ? '编辑文章' : '创建文章' }}</h4>
              <div>
                <button @click="cancelEdit" class="btn btn-outline-danger me-2">
                  <i class="fas fa-times"></i> 取消
                </button>
                <button @click="saveDraft" class="btn btn-outline-secondary me-2" :disabled="saving">
                  <i class="fas fa-save"></i> {{ saving ? '保存中...' : '保存草稿' }}
                </button>
                <button @click="publishArticle" class="btn btn-primary" :disabled="saving">
                  <i class="fas fa-paper-plane"></i> {{ saving ? '发布中...' : '发布文章' }}
                </button>
              </div>
            </div>
            <div class="card-body">
              <form @submit.prevent="publishArticle">
                <div class="row">
                  <div class="col-md-8">
                    <!-- 标题 -->
                    <div class="mb-3">
                      <label class="form-label">文章标题 *</label>
                      <input 
                        type="text" 
                        class="form-control" 
                        v-model="article.title" 
                        placeholder="输入文章标题..."
                        required
                      >
                    </div>

                    <!-- 摘要 -->
                    <div class="mb-3">
                      <label class="form-label">文章摘要</label>
                      <textarea 
                        class="form-control" 
                        v-model="article.summary" 
                        rows="3" 
                        placeholder="输入文章摘要..."
                      ></textarea>
                    </div>

                    <!-- 封面图片 -->
                    <div class="mb-3">
                      <label class="form-label">封面图片</label>
                      <div class="row">
                        <div class="col-md-8">
                          <input 
                            type="url" 
                            class="form-control" 
                            v-model="article.cover_image" 
                            placeholder="https://example.com/image.jpg"
                          >
                        </div>
                        <div class="col-md-4">
                          <button type="button" class="btn btn-outline-secondary" @click="showImageUploader = !showImageUploader">
                            <i class="fas fa-upload"></i> 上传图片
                          </button>
                        </div>
                      </div>
                      
                      <div v-if="showImageUploader" class="mt-3">
                        <ImageUploader @upload-success="handleImageUpload" />
                      </div>
                      
                      <div v-if="article.cover_image" class="mt-3">
                        <img :src="article.cover_image" alt="封面图片" class="img-fluid rounded" style="max-height: 200px;">
                      </div>
                    </div>
                  </div>

                  <div class="col-md-4">
                    <!-- 分类 -->
                    <div class="mb-3">
                      <label class="form-label">分类</label>
                      <select class="form-select" v-model="article.category_id">
                        <option value="">选择分类</option>
                        <option v-for="category in categories" :key="category.id" :value="category.id">
                          {{ category.name }}
                        </option>
                      </select>
                    </div>

                    <!-- 标签 -->
                    <div class="mb-3">
                      <label class="form-label">标签</label>
                      <div class="tag-selector">
                        <div v-for="tag in tags" :key="tag.id" class="form-check">
                          <input 
                            class="form-check-input" 
                            type="checkbox" 
                            :value="tag.id" 
                            :id="'tag-' + tag.id"
                            v-model="selectedTagIds"
                          >
                          <label class="form-check-label" :for="'tag-' + tag.id">
                            <span class="badge" :style="{ backgroundColor: tag.color, color: 'white' }">
                              {{ tag.name }}
                            </span>
                          </label>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Markdown编辑器 -->
                <div class="mb-3">
                  <label class="form-label">文章内容 *</label>
                  <MarkdownEditor v-model="article.content" />
                </div>
              </form>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import axios from 'axios'
import MarkdownEditor from '@/components/MarkdownEditor.vue'
import ImageUploader from '@/components/ImageUploader.vue'

export default {
  name: 'ArticleEdit',
  components: {
    MarkdownEditor,
    ImageUploader
  },
  setup() {
    const route = useRoute()
    const router = useRouter()
    const saving = ref(false)
    const categories = ref([])
    const tags = ref([])
    const selectedTagIds = ref([])
    const showImageUploader = ref(false)

    const isEdit = computed(() => {
      // 检查是否有有效的文章ID（数字）
      const id = route.params.id
      return id !== undefined && id !== 'edit' && !isNaN(parseInt(id))
    })

    const article = ref({
      title: '',
      content: '',
      summary: '',
      cover_image: '',
      category_id: '',
      status: 'draft'
    })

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

    const fetchArticle = async () => {
      // 只有在编辑模式下才获取文章
      if (!isEdit.value) {
        // 创建新文章时，初始化空数据
        article.value = {
          title: '',
          content: '',
          summary: '',
          cover_image: '',
          category_id: '',
          status: 'draft'
        }
        selectedTagIds.value = []
        return
      }
      
      // 确保有文章ID
      if (!route.params.id) {
        console.error('No article ID provided for edit mode')
        return
      }
      
      try {
        const response = await axios.get(`http://localhost:8081/api/articles/${route.params.id}`)
        const articleData = response.data.article
        
        article.value = {
          title: articleData.title,
          content: articleData.content,
          summary: articleData.summary || '',
          cover_image: articleData.cover_image || '',
          category_id: articleData.category?.id || '',
          status: articleData.status
        }
        
        selectedTagIds.value = articleData.tags.map(tag => tag.id)
      } catch (error) {
        console.error('Failed to fetch article:', error)
        // 只在编辑模式下显示错误
        if (isEdit.value && route.params.id) {
          alert('获取文章失败')
        }
      }
    }

    const saveArticle = async (status) => {
      if (!article.value.title.trim() || !article.value.content.trim()) {
        alert('请填写标题和内容')
        return
      }

      saving.value = true
      try {
        const token = localStorage.getItem('token')
        
        // 处理category_id，确保格式正确
        let categoryID = null
        if (article.value.category_id && article.value.category_id !== '') {
          categoryID = parseInt(article.value.category_id)
        }
        
        const articleData = {
          title: article.value.title.trim(),
          content: article.value.content.trim(),
          summary: article.value.summary.trim(),
          cover_image: article.value.cover_image.trim(),
          category_id: categoryID,
          tag_ids: selectedTagIds.value,
          status: status
        }

        console.log('Sending article data:', articleData)
        console.log('isEdit:', isEdit.value)
        console.log('route.params.id:', route.params.id)

        let response
        if (isEdit.value) {
          console.log('Using PUT request for editing')
          response = await axios.put(
            `http://localhost:8081/api/articles/${route.params.id}`,
            articleData,
            { headers: { Authorization: `Bearer ${token}` } }
          )
        } else {
          console.log('Using POST request for creating')
          response = await axios.post(
            'http://localhost:8081/api/articles',
            articleData,
            { headers: { Authorization: `Bearer ${token}` } }
          )
        }

        console.log('Response:', response.data)
        alert(status === 'published' ? '文章发布成功！' : '草稿保存成功！')
        router.push(`/articles/${response.data.article.id}`)
      } catch (error) {
        console.error('Failed to save article:', error)
        console.error('Error response:', error.response?.data)
        console.error('Error status:', error.response?.status)
        console.error('Error message:', error.message)
        
        let errorMessage = '保存失败'
        if (error.response?.data?.error) {
          errorMessage += `: ${error.response.data.error}`
        } else if (error.message) {
          errorMessage += `: ${error.message}`
        }
        
        alert(errorMessage)
      } finally {
        saving.value = false
      }
    }

    const saveDraft = () => saveArticle('draft')
    const publishArticle = () => saveArticle('published')

    const handleImageUpload = (imageUrl) => {
      article.value.cover_image = imageUrl
      showImageUploader.value = false
    }

    const cancelEdit = () => {
      if (hasUnsavedChanges()) {
        if (confirm('您有未保存的更改，确定要离开吗？')) {
          router.back()
        }
      } else {
        router.back()
      }
    }

    const hasUnsavedChanges = () => {
      // 检查是否有未保存的更改
      return article.value.title.trim() !== '' || 
             article.value.content.trim() !== '' || 
             article.value.summary.trim() !== '' ||
             article.value.cover_image.trim() !== ''
    }

    onMounted(() => {
      fetchCategories()
      fetchTags()
      fetchArticle()
    })

    return {
      article,
      categories,
      tags,
      selectedTagIds,
      saving,
      isEdit,
      showImageUploader,
      saveDraft,
      publishArticle,
      handleImageUpload,
      cancelEdit
    }
  }
}
</script>

<style scoped>
.tag-selector {
  max-height: 200px;
  overflow-y: auto;
  border: 1px solid #dee2e6;
  border-radius: 0.375rem;
  padding: 0.5rem;
}

.form-check {
  margin-bottom: 0.5rem;
}

.form-check-label {
  cursor: pointer;
  user-select: none;
}
</style> 