<template>
  <div class="profile-page">
    <div class="container">
      <div class="row">
        <div class="col-lg-8 mx-auto">
          <div class="card">
            <div class="card-header">
              <h4 class="mb-0">个人资料设置</h4>
            </div>
            <div class="card-body">
              <form @submit.prevent="updateProfile">
                <!-- 基本信息 -->
                <div class="row mb-4">
                  <div class="col-md-6">
                    <label class="form-label">用户名</label>
                    <input type="text" class="form-control" v-model="profile.username" readonly>
                  </div>
                  <div class="col-md-6">
                    <label class="form-label">邮箱</label>
                    <input type="email" class="form-control" v-model="profile.email" readonly>
                  </div>
                </div>

                <!-- 头像 -->
                <div class="mb-4">
                  <label class="form-label">头像</label>
                  <AvatarUploader 
                    v-model="profile.avatar" 
                    :alt="profile.nickname || profile.username"
                    @upload-success="handleAvatarUploadSuccess"
                    @upload-error="handleAvatarUploadError"
                  />
                </div>

                <!-- 个人简介 -->
                <div class="mb-4">
                  <label class="form-label">个人简介</label>
                  <textarea class="form-control" v-model="profile.bio" rows="3" placeholder="写一段个人简介..."></textarea>
                </div>

                <!-- 昵称 -->
                <div class="mb-4">
                  <label class="form-label">昵称</label>
                  <input type="text" class="form-control" v-model="profile.nickname" placeholder="输入昵称">
                </div>

                <!-- 个人描述 -->
                <div class="mb-4">
                  <label class="form-label">个人描述</label>
                  <input type="text" class="form-control" v-model="profile.description" placeholder="例如：重度精神内耗患者">
                </div>

                <!-- 公告栏签名 -->
                <div class="mb-4">
                  <label class="form-label">公告栏签名</label>
                  <textarea class="form-control" v-model="profile.signature" rows="2" placeholder="输入公告栏显示的内容..."></textarea>
                  <div class="form-text">这段文字将显示在首页右侧的"小窝公告栏"中</div>
                </div>

                <!-- 社交链接 -->
                <h5 class="mb-3">社交链接</h5>
                <div class="row mb-4">
                  <div class="col-md-4">
                    <label class="form-label">GitHub</label>
                    <input type="url" class="form-control" v-model="profile.github" placeholder="https://github.com/yourname">
                  </div>
                  <div class="col-md-4">
                    <label class="form-label">音乐</label>
                    <input type="url" class="form-control" v-model="profile.music" placeholder="https://music.163.com">
                  </div>
                  <div class="col-md-4">
                    <label class="form-label">Bilibili</label>
                    <input type="url" class="form-control" v-model="profile.bilibili" placeholder="https://space.bilibili.com/yourname">
                  </div>
                </div>

                <!-- 提交按钮 -->
                <div class="d-flex justify-content-between">
                  <button type="button" class="btn btn-secondary" @click="resetForm">
                    重置
                  </button>
                  <button type="submit" class="btn btn-primary" :disabled="saving">
                    <span v-if="saving" class="spinner-border spinner-border-sm me-2"></span>
                    {{ saving ? '保存中...' : '保存更改' }}
                  </button>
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
import { ref, onMounted } from 'vue'
import axios from 'axios'
import { useAuthStore } from '@/stores/auth'
import AvatarUploader from '@/components/AvatarUploader.vue' // Added import for AvatarUploader

export default {
  name: 'Profile',
  components: { // Added components property
    AvatarUploader
  },
  setup() {
    const authStore = useAuthStore()
    const profile = ref({
      username: '',
      email: '',
      avatar: '',
      bio: '',
      nickname: '',
      description: '',
      signature: '',
      github: '',
      music: '',
      bilibili: ''
    })
    const saving = ref(false)
    const originalProfile = ref({})

    const fetchProfile = async () => {
      try {
        console.log('🔍 获取个人资料...')
        console.log('   Token:', authStore.token.value ? '存在' : '不存在')
        
        const response = await axios.get('http://localhost:8081/api/users/profile', {
          headers: {
            Authorization: `Bearer ${authStore.token.value}`
          }
        })
        
        console.log('✅ 获取个人资料成功:', response.data)
        
        // 设置个人资料数据
        profile.value = { ...response.data.user }
        originalProfile.value = { ...response.data.user }
        
        console.log('   当前个人资料:', profile.value)
      } catch (error) {
        console.error('❌ 获取个人资料失败:', error)
        console.error('   状态码:', error.response?.status)
        console.error('   错误信息:', error.response?.data)
        alert('获取个人资料失败，请重试')
      }
    }

    const updateProfile = async () => {
      try {
        saving.value = true
        console.log('🔄 更新个人资料...')
        console.log('   更新数据:', profile.value)
        
        const response = await axios.put('http://localhost:8081/api/users/profile', profile.value, {
          headers: {
            Authorization: `Bearer ${authStore.token.value}`,
            'Content-Type': 'application/json'
          }
        })
        
        console.log('✅ 更新个人资料成功:', response.data)
        
        // 更新本地存储的用户信息
        authStore.updateUser(response.data.user)
        originalProfile.value = { ...response.data.user }
        
        alert('个人资料更新成功！')
      } catch (error) {
        console.error('❌ 更新个人资料失败:', error)
        console.error('   状态码:', error.response?.status)
        console.error('   错误信息:', error.response?.data)
        alert('更新失败，请重试')
      } finally {
        saving.value = false
      }
    }

    const resetForm = () => {
      profile.value = { ...originalProfile.value }
      console.log('🔄 重置表单到原始值:', originalProfile.value)
    }

    const handleAvatarUploadSuccess = (url) => {
      profile.value.avatar = url;
      console.log('Avatar uploaded successfully:', url);
    };

    const handleAvatarUploadError = (error) => {
      console.error('Avatar upload failed:', error);
      alert('头像上传失败，请重试');
    };

    onMounted(async () => {
      console.log('🏠 个人资料页面挂载')
      await fetchProfile()
    })

    return {
      profile,
      saving,
      updateProfile,
      resetForm,
      handleAvatarUploadSuccess, // Added to return
      handleAvatarUploadError // Added to return
    }
  }
}
</script>

<style scoped>
.profile-page {
  padding: 2rem 0;
}

.card {
  border: none;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  border-radius: 12px;
}

.card-header {
  background-color: #f8f9fa;
  border-bottom: 1px solid #e9ecef;
  border-radius: 12px 12px 0 0 !important;
}

.form-label {
  font-weight: 500;
  color: #495057;
}

.form-control:read-only {
  background-color: #f8f9fa;
  color: #6c757d;
}

.form-text {
  font-size: 0.875rem;
  color: #6c757d;
}

.btn {
  border-radius: 8px;
  padding: 0.5rem 1.5rem;
}

.btn-primary {
  background-color: #007bff;
  border-color: #007bff;
}

.btn-primary:hover {
  background-color: #0056b3;
  border-color: #0056b3;
}

.btn-secondary {
  background-color: #6c757d;
  border-color: #6c757d;
}

.btn-secondary:hover {
  background-color: #545b62;
  border-color: #545b62;
}
</style> 