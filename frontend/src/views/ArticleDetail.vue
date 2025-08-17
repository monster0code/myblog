<template>
  <div class="article-detail">
    <div class="container">
      <div class="row justify-content-center">
        <div class="col-lg-8">
          <div v-if="loading" class="text-center py-5">
            <div class="loading"></div>
            <p class="mt-3">加载中...</p>
          </div>
          <div v-else-if="!article" class="text-center py-5">
            <p class="text-muted">文章不存在</p>
          </div>
          <div v-else>
            <!-- 文章内容 -->
            <div class="card mb-4">
              <div class="card-body">
                <!-- 封面图片 -->
                <div v-if="article.cover_image" class="cover-image mb-4">
                  <img :src="article.cover_image" :alt="article.title" class="img-fluid rounded">
                </div>
                
                <h1 class="card-title mb-3">{{ article.title }}</h1>
                <div class="article-meta mb-4">
                  <div class="d-flex justify-content-between align-items-center">
                    <small class="text-muted">
                      <i class="fas fa-user me-1"></i>{{ article.author.username }}
                      <i class="fas fa-calendar ms-3 me-1"></i>{{ formatDate(article.created_at) }}
                      <i class="fas fa-eye ms-3 me-1"></i>{{ article.view_count }}
                      <i class="fas fa-heart ms-3 me-1"></i>{{ article.like_count }}
                    </small>
                    <LikeButton 
                      :article-id="article.id" 
                      :initial-like-count="article.like_count"
                      @like-updated="handleLikeUpdated"
                    />
                  </div>
                </div>
                
                <div class="tags mb-4">
                  <span v-for="tag in article.tags" :key="tag.id" 
                        class="badge me-2" 
                        :style="{ backgroundColor: tag.color, color: 'white' }">
                    {{ tag.name }}
                  </span>
                </div>
                
                <MarkdownRenderer :content="article.content" />
              </div>
            </div>

            <!-- 评论区域 -->
            <div class="card">
              <div class="card-header">
                <h5 class="mb-0">评论 ({{ article.comments?.length || 0 }})</h5>
              </div>
              <div class="card-body">
                <div v-if="!isLoggedIn" class="text-center py-3">
                  <p>请 <router-link to="/login">登录</router-link> 后发表评论</p>
                </div>
                <div v-else>
                  <form @submit.prevent="submitComment" class="mb-4">
                    <div class="mb-3">
                      <textarea 
                        class="form-control" 
                        v-model="newComment" 
                        rows="3" 
                        placeholder="写下你的评论..."
                        required
                      ></textarea>
                    </div>
                    <button type="submit" class="btn btn-primary" :disabled="submitting">
                      {{ submitting ? '发表中...' : '发表评论' }}
                    </button>
                  </form>
                </div>
                
                <div v-if="article.comments && article.comments.length > 0">
                  <CommentItem 
                    v-for="comment in article.comments" 
                    :key="comment.id" 
                    :comment="comment" 
                    :level="0"
                    @reply="handleReply"
                    @delete="deleteComment"
                    :can-delete="canDeleteComment(comment)"
                    :current-user="currentUser"
                  />
                </div>
                <div v-else class="text-center py-3">
                  <p class="text-muted">暂无评论</p>
                </div>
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
import { useRoute } from 'vue-router'
import axios from 'axios'
import MarkdownRenderer from '@/components/MarkdownRenderer.vue'
import CommentItem from '@/components/CommentItem.vue'
import LikeButton from '@/components/LikeButton.vue'

export default {
  name: 'ArticleDetail',
  components: {
    MarkdownRenderer,
    CommentItem,
    LikeButton
  },
  setup() {
    const route = useRoute()
    const article = ref(null)
    const loading = ref(true)
    const newComment = ref('')
    const submitting = ref(false)
    const replyingTo = ref(null)
    const replyContent = ref('')
    const currentUser = ref(null)

    const isLoggedIn = computed(() => {
      return !!localStorage.getItem('token')
    })

    const fetchArticle = async () => {
      try {
        const response = await axios.get(`http://localhost:8081/api/articles/${route.params.id}`)
        article.value = response.data.article
      } catch (error) {
        console.error('Failed to fetch article:', error)
      } finally {
        loading.value = false
      }
    }

    const formatDate = (dateString) => {
      return new Date(dateString).toLocaleDateString('zh-CN')
    }

    const getCurrentUser = async () => {
      const token = localStorage.getItem('token')
      if (token) {
        try {
          const response = await axios.get('http://localhost:8081/api/auth/profile', {
            headers: { Authorization: `Bearer ${token}` }
          })
          currentUser.value = response.data.user
        } catch (error) {
          console.error('Failed to get current user:', error)
        }
      }
    }

    const canDeleteComment = (comment) => {
      if (!currentUser.value) return false
      return comment.user.id === currentUser.value.id || currentUser.value.role === 'admin'
    }

    const submitComment = async () => {
      if (!newComment.value.trim()) return
      
      submitting.value = true
      try {
        const token = localStorage.getItem('token')
        await axios.post('http://localhost:8081/api/comments', {
          content: newComment.value,
          article_id: article.value.id
        }, {
          headers: { Authorization: `Bearer ${token}` }
        })
        
        newComment.value = ''
        await fetchArticle() // 重新获取文章以更新评论
      } catch (error) {
        console.error('Failed to submit comment:', error)
        alert('评论发表失败')
      } finally {
        submitting.value = false
      }
    }

    const showReplyForm = (commentId) => {
      if (!isLoggedIn.value) {
        alert('请先登录后再回复')
        return
      }
      replyingTo.value = commentId
      replyContent.value = ''
    }

    const cancelReply = () => {
      replyingTo.value = null
      replyContent.value = ''
    }

    const submitReply = async (commentId) => {
      if (!replyContent.value.trim()) return
      
      submitting.value = true
      try {
        const token = localStorage.getItem('token')
        await axios.post('http://localhost:8081/api/comments', {
          content: replyContent.value,
          article_id: article.value.id,
          parent_id: commentId
        }, {
          headers: { Authorization: `Bearer ${token}` }
        })
        
        replyContent.value = ''
        replyingTo.value = null
        await fetchArticle() // 重新获取文章以更新评论
      } catch (error) {
        console.error('Failed to submit reply:', error)
        alert('回复发表失败')
      } finally {
        submitting.value = false
      }
    }

    const deleteComment = async (commentId) => {
      if (!confirm('确定要删除这条评论吗？')) return
      
      try {
        const token = localStorage.getItem('token')
        await axios.delete(`http://localhost:8081/api/comments/${commentId}`, {
          headers: { Authorization: `Bearer ${token}` }
        })
        
        await fetchArticle() // 重新获取文章以更新评论
      } catch (error) {
        console.error('Failed to delete comment:', error)
        alert('删除评论失败')
      }
    }

    const handleReply = async (commentId) => {
      // 重新获取文章以更新评论
      await fetchArticle()
    }

    const handleLikeUpdated = (likeData) => {
      // 更新文章的点赞数
      if (article.value) {
        article.value.like_count = likeData.count
      }
    }

    onMounted(() => {
      fetchArticle()
      getCurrentUser()
    })

    return {
      article,
      loading,
      newComment,
      submitting,
      replyingTo,
      replyContent,
      currentUser,
      isLoggedIn,
      formatDate,
      getCurrentUser,
      canDeleteComment,
      submitComment,
      showReplyForm,
      cancelReply,
      submitReply,
      deleteComment,
      handleReply,
      handleLikeUpdated
    }
  }
}
</script>

<style scoped>
.article-content {
  line-height: 1.8;
  font-size: 1.1rem;
}

.avatar {
  width: 40px;
  height: 40px;
  border-radius: 50%;
  background: var(--primary-color);
  color: white;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: bold;
}

.comment {
  border-bottom: 1px solid var(--border-color);
  padding-bottom: 1rem;
}

.comment:last-child {
  border-bottom: none;
}

.avatar-sm {
  width: 30px;
  height: 30px;
  font-size: 0.8rem;
}

.comment-actions {
  opacity: 0.7;
  transition: opacity 0.3s ease;
}

.comment:hover .comment-actions {
  opacity: 1;
}

.reply-form {
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 15px;
  border-left: 3px solid var(--primary-color);
}

.replies {
  border-left: 2px solid #e9ecef;
  padding-left: 15px;
}

.reply {
  background-color: #f8f9fa;
  border-radius: 6px;
  padding: 10px;
  margin-bottom: 10px;
}

.comment-content {
  line-height: 1.6;
  color: #333;
}

.comment-header {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
}

.comment-header strong {
  color: var(--primary-color);
  font-weight: 600;
}

.comment-header .badge {
  font-size: 0.7rem;
  padding: 0.2rem 0.5rem;
}

.btn-sm {
  font-size: 0.8rem;
  padding: 0.25rem 0.5rem;
}

.gap-2 {
  gap: 0.5rem;
}
</style> 