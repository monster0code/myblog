<template>
  <div class="comment-item" :class="`level-${level}`">
    <div class="d-flex">
      <div class="flex-shrink-0">
        <div class="avatar" :class="{ 'avatar-sm': level > 0 }">
          {{ comment.user.username.charAt(0).toUpperCase() }}
        </div>
      </div>
      <div class="flex-grow-1 ms-2">
        <div class="comment-header">
          <strong>{{ comment.user.username }}</strong>
          <small class="text-muted ms-2">{{ formatDate(comment.created_at) }}</small>
          <span v-if="comment.user.role === 'admin'" class="badge bg-primary ms-2">管理员</span>
        </div>
        <div class="comment-content mt-1">
          {{ comment.content }}
        </div>
        
        <!-- 操作按钮 -->
        <div class="comment-actions mt-2">
          <button class="btn btn-sm btn-outline-secondary me-2" @click="showReplyForm">
            <i class="fas fa-reply me-1"></i>回复
          </button>
          <button v-if="canDelete" class="btn btn-sm btn-outline-danger" @click="$emit('delete', comment.id)">
            <i class="fas fa-trash me-1"></i>删除
          </button>
        </div>
        
        <!-- 回复表单 -->
        <div v-if="showReply" class="reply-form mt-3">
          <form @submit.prevent="submitReply">
            <div class="mb-2">
              <textarea 
                class="form-control form-control-sm" 
                v-model="replyContent" 
                rows="2" 
                placeholder="写下你的回复..."
                required
              ></textarea>
            </div>
            <div class="d-flex gap-2">
              <button type="submit" class="btn btn-sm btn-primary" :disabled="submitting">
                {{ submitting ? '回复中...' : '发表回复' }}
              </button>
              <button type="button" class="btn btn-sm btn-outline-secondary" @click="cancelReply">
                取消
              </button>
            </div>
          </form>
        </div>
        
        <!-- 递归显示子回复 -->
        <div v-if="comment.replies && comment.replies.length > 0" class="replies mt-3">
          <CommentItem 
            v-for="reply in comment.replies" 
            :key="reply.id" 
            :comment="reply" 
            :level="level + 1"
            @reply="handleReply"
            @delete="$emit('delete', $event)"
            :can-delete="canDeleteComment(reply)"
            :current-user="currentUser"
          />
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import { ref, computed } from 'vue'
import axios from 'axios'

export default {
  name: 'CommentItem',
  props: {
    comment: {
      type: Object,
      required: true
    },
    level: {
      type: Number,
      default: 0
    },
    canDelete: {
      type: Boolean,
      default: false
    },
    currentUser: {
      type: Object,
      default: null
    }
  },
  emits: ['reply', 'delete'],
  setup(props, { emit }) {
    const showReply = ref(false)
    const replyContent = ref('')
    const submitting = ref(false)

    const isLoggedIn = computed(() => {
      return !!localStorage.getItem('token')
    })

    const formatDate = (dateString) => {
      return new Date(dateString).toLocaleDateString('zh-CN')
    }

    const canDeleteComment = (comment) => {
      if (!props.currentUser) return false
      return comment.user.id === props.currentUser.id || props.currentUser.role === 'admin'
    }

    const showReplyForm = () => {
      if (!isLoggedIn.value) {
        alert('请先登录后再回复')
        return
      }
      showReply.value = true
      replyContent.value = ''
    }

    const cancelReply = () => {
      showReply.value = false
      replyContent.value = ''
    }

    const submitReply = async () => {
      if (!replyContent.value.trim()) return
      
      submitting.value = true
      try {
        const token = localStorage.getItem('token')
        await axios.post('http://localhost:8081/api/comments', {
          content: replyContent.value,
          article_id: props.comment.article_id,
          parent_id: props.comment.id
        }, {
          headers: { Authorization: `Bearer ${token}` }
        })
        
        replyContent.value = ''
        showReply.value = false
        
        // 通知父组件刷新评论
        emit('reply', props.comment.id)
      } catch (error) {
        console.error('Failed to submit reply:', error)
        alert('回复发表失败')
      } finally {
        submitting.value = false
      }
    }

    const handleReply = (commentId) => {
      emit('reply', commentId)
    }

    return {
      showReply,
      replyContent,
      submitting,
      isLoggedIn,
      formatDate,
      canDeleteComment,
      showReplyForm,
      cancelReply,
      submitReply,
      handleReply
    }
  }
}
</script>

<style scoped>
.comment-item {
  margin-bottom: 1rem;
}

.comment-item.level-0 {
  margin-left: 0;
}

.comment-item.level-1 {
  margin-left: 2rem;
  border-left: 2px solid #e9ecef;
  padding-left: 1rem;
}

.comment-item.level-2 {
  margin-left: 3rem;
  border-left: 2px solid #dee2e6;
  padding-left: 1rem;
}

.comment-item.level-3 {
  margin-left: 4rem;
  border-left: 2px solid #ced4da;
  padding-left: 1rem;
}

.comment-item.level-4 {
  margin-left: 5rem;
  border-left: 2px solid #adb5bd;
  padding-left: 1rem;
}

.comment-item.level-5 {
  margin-left: 6rem;
  border-left: 2px solid #6c757d;
  padding-left: 1rem;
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

.avatar-sm {
  width: 30px;
  height: 30px;
  font-size: 0.8rem;
}

.comment-actions {
  opacity: 0.7;
  transition: opacity 0.3s ease;
}

.comment-item:hover .comment-actions {
  opacity: 1;
}

.reply-form {
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 15px;
  border-left: 3px solid var(--primary-color);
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

/* 限制最大层级，避免过度缩进 */
.comment-item.level-5 .comment-item {
  margin-left: 0;
  border-left: none;
  padding-left: 0;
}
</style> 