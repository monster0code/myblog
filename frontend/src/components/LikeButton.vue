<template>
  <div class="like-button">
    <button 
      @click="handleLike" 
      :disabled="loading"
      class="btn btn-outline-primary btn-sm"
      :class="{ 'liked': isLiked, 'compact': compact }"
    >
      <i class="fas" :class="isLiked ? 'fa-heart text-danger' : 'fa-heart'"></i>
      <span class="ms-1">{{ likeCount }}</span>
    </button>
  </div>
</template>

<script>
import { ref, onMounted, watch } from 'vue'
import axios from 'axios'

export default {
  name: 'LikeButton',
  props: {
    articleId: {
      type: Number,
      required: true
    },
    initialLikeCount: {
      type: Number,
      default: 0
    },
    compact: {
      type: Boolean,
      default: false
    }
  },
  emits: ['like-updated'],
  setup(props, { emit }) {
    const isLiked = ref(false)
    const likeCount = ref(props.initialLikeCount)
    const loading = ref(false)

    const fetchLikeStatus = async () => {
      try {
        const token = localStorage.getItem('token')
        if (!token) {
          // 未登录用户显示初始点赞数
          likeCount.value = props.initialLikeCount
          isLiked.value = false
          return
        }

        const response = await axios.get(`http://localhost:8081/api/likes/status/${props.articleId}`, {
          headers: { Authorization: `Bearer ${token}` }
        })

        isLiked.value = response.data.liked
        likeCount.value = response.data.count
        
        // 调试信息
        console.log('Like status for article', props.articleId, ':', response.data)
      } catch (error) {
        console.error('Failed to fetch like status:', error)
        // 出错时使用初始值
        likeCount.value = props.initialLikeCount
        isLiked.value = false
      }
    }

    const handleLike = async () => {
      const token = localStorage.getItem('token')
      if (!token) {
        alert('请先登录后再点赞')
        return
      }

      loading.value = true
      try {
        if (isLiked.value) {
          // 取消点赞
          const unlikeResponse = await axios.delete(`http://localhost:8081/api/likes/${props.articleId}`, {
            headers: { Authorization: `Bearer ${token}` }
          })
          isLiked.value = false
          likeCount.value = unlikeResponse.data.new_count || Math.max(0, likeCount.value - 1)
        } else {
          // 点赞
          const likeResponse = await axios.post('http://localhost:8081/api/likes', {
            article_id: props.articleId
          }, {
            headers: { Authorization: `Bearer ${token}` }
          })
          isLiked.value = true
          likeCount.value = likeResponse.data.new_count || (likeCount.value + 1)
        }

        // 通知父组件点赞状态更新
        emit('like-updated', {
          liked: isLiked.value,
          count: likeCount.value,
          articleId: props.articleId
        })
      } catch (error) {
        console.error('Failed to toggle like:', error)
        if (error.response?.status === 409) {
          alert('您已经点赞过这篇文章了')
        } else {
          alert('操作失败，请重试')
        }
      } finally {
        loading.value = false
      }
    }

    // 监听文章ID变化
    watch(() => props.articleId, () => {
      fetchLikeStatus()
    })

    // 监听初始点赞数变化
    watch(() => props.initialLikeCount, (newCount) => {
      if (!isLiked.value) {
        likeCount.value = newCount
      }
    })

    onMounted(() => {
      fetchLikeStatus()
    })

    return {
      isLiked,
      likeCount,
      loading,
      handleLike
    }
  }
}
</script>

<style scoped>
.like-button {
  display: inline-block;
}

.like-button .btn {
  transition: all 0.3s ease;
  border-radius: 20px;
  padding: 0.375rem 0.75rem;
}

.like-button .btn.compact {
  padding: 0.125rem 0.375rem;
  font-size: 0.75rem;
  border-radius: 12px;
  margin-left: 0.5rem;
}

.like-button .btn:hover {
  transform: scale(1.05);
}

.like-button .btn.compact:hover {
  transform: scale(1.02);
}

.like-button .btn.liked {
  background-color: #dc3545;
  border-color: #dc3545;
  color: white;
}

.like-button .btn.liked:hover {
  background-color: #c82333;
  border-color: #bd2130;
}

.like-button .btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
  transform: none;
}

.like-button .fa-heart {
  transition: all 0.3s ease;
}

.like-button .btn.liked .fa-heart {
  animation: heartBeat 0.6s ease-in-out;
}

@keyframes heartBeat {
  0% {
    transform: scale(1);
  }
  50% {
    transform: scale(1.2);
  }
  100% {
    transform: scale(1);
  }
}
</style> 