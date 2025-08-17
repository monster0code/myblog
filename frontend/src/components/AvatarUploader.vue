<template>
  <div class="avatar-uploader">
    <div class="avatar-preview mb-3">
      <img 
        :src="previewUrl || modelValue || '/images/default-avatar.jpg'" 
        :alt="alt"
        class="avatar-image"
        @error="handleImageError"
      />
    </div>
    
    <div class="upload-controls">
      <input 
        type="file" 
        ref="fileInput" 
        @change="handleFileChange" 
        accept="image/*"
        class="d-none"
      />
      
      <div class="btn-group w-100">
        <button 
          type="button" 
          class="btn btn-outline-primary" 
          @click="selectFile"
          :disabled="uploading"
        >
          <i class="fas fa-upload me-2"></i>
          {{ uploading ? '上传中...' : '选择图片' }}
        </button>
        
        <button 
          v-if="previewUrl" 
          type="button" 
          class="btn btn-outline-success" 
          @click="uploadImage"
          :disabled="uploading"
        >
          <span v-if="uploading" class="spinner-border spinner-border-sm me-2"></span>
          <i v-else class="fas fa-cloud-upload-alt me-2"></i>
          {{ uploading ? '上传中...' : '上传' }}
        </button>
        
        <button 
          v-if="previewUrl" 
          type="button" 
          class="btn btn-outline-secondary" 
          @click="cancelUpload"
          :disabled="uploading"
        >
          <i class="fas fa-times me-2"></i>
          取消
        </button>
      </div>
    </div>
    
    <div v-if="error" class="alert alert-danger mt-2">
      {{ error }}
    </div>
    
    <div class="form-text">
      支持 JPG、PNG、GIF 格式，建议尺寸 200x200 像素
    </div>
  </div>
</template>

<script>
import { ref, watch } from 'vue'
import axios from 'axios'

export default {
  name: 'AvatarUploader',
  props: {
    modelValue: {
      type: String,
      default: ''
    },
    alt: {
      type: String,
      default: 'Avatar'
    }
  },
  emits: ['update:modelValue', 'upload-success', 'upload-error'],
  setup(props, { emit }) {
    const fileInput = ref(null)
    const previewUrl = ref('')
    const uploading = ref(false)
    const error = ref('')
    const selectedFile = ref(null)

    const selectFile = () => {
      fileInput.value.click()
    }

    const handleFileChange = (event) => {
      const file = event.target.files[0]
      if (!file) return

      // 验证文件类型
      if (!file.type.startsWith('image/')) {
        error.value = '请选择图片文件'
        return
      }

      // 验证文件大小 (2MB)
      if (file.size > 2 * 1024 * 1024) {
        error.value = '图片大小不能超过 2MB'
        return
      }

      error.value = ''
      selectedFile.value = file

      // 创建预览
      const reader = new FileReader()
      reader.onload = (e) => {
        previewUrl.value = e.target.result
      }
      reader.readAsDataURL(file)
    }

    const uploadImage = async () => {
      if (!selectedFile.value) return

      uploading.value = true
      error.value = ''

      try {
        const formData = new FormData()
        formData.append('avatar', selectedFile.value)

        const response = await axios.post('http://localhost:8081/api/users/upload-avatar', formData, {
          headers: {
            'Content-Type': 'multipart/form-data',
            'Authorization': `Bearer ${localStorage.getItem('token')}`
          }
        })

        if (response.data.url) {
          emit('update:modelValue', response.data.url)
          emit('upload-success', response.data.url)
          previewUrl.value = ''
          selectedFile.value = null
          if (fileInput.value) {
            fileInput.value.value = ''
          }
        }
      } catch (err) {
        console.error('上传失败:', err)
        error.value = err.response?.data?.error || '上传失败，请重试'
        emit('upload-error', error.value)
      } finally {
        uploading.value = false
      }
    }

    const cancelUpload = () => {
      previewUrl.value = ''
      selectedFile.value = null
      error.value = ''
      if (fileInput.value) {
        fileInput.value.value = ''
      }
    }

    const handleImageError = (event) => {
      event.target.src = '/images/default-avatar.jpg'
    }

    // 监听 modelValue 变化，清除预览
    watch(() => props.modelValue, (newValue) => {
      if (!newValue) {
        previewUrl.value = ''
        selectedFile.value = null
      }
    })

    return {
      fileInput,
      previewUrl,
      uploading,
      error,
      selectFile,
      handleFileChange,
      uploadImage,
      cancelUpload,
      handleImageError
    }
  }
}
</script>

<style scoped>
.avatar-uploader {
  text-align: center;
}

.avatar-preview {
  display: inline-block;
  position: relative;
}

.avatar-image {
  width: 120px;
  height: 120px;
  border-radius: 50%;
  object-fit: cover;
  border: 3px solid #e3f2fd;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.upload-controls {
  margin-top: 15px;
}

.btn-group {
  display: flex;
  gap: 5px;
}

.btn-group .btn {
  flex: 1;
  font-size: 0.875rem;
}

.form-text {
  font-size: 0.75rem;
  color: #6c757d;
  margin-top: 10px;
}
</style> 