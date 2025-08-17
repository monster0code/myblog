<template>
  <div class="image-uploader">
    <div class="upload-area" @click="triggerFileInput" @drop="handleDrop" @dragover.prevent @dragenter.prevent>
      <input 
        ref="fileInput" 
        type="file" 
        accept="image/*" 
        @change="handleFileSelect" 
        style="display: none;"
      >
      <div class="upload-content">
        <i class="fas fa-cloud-upload-alt fa-3x text-muted mb-3"></i>
        <p class="text-muted">点击或拖拽图片到此处上传</p>
        <small class="text-muted">支持 JPG、PNG、GIF 格式，最大 5MB</small>
      </div>
    </div>
    
    <div v-if="uploading" class="upload-progress mt-3">
      <div class="progress">
        <div class="progress-bar" :style="{ width: progress + '%' }"></div>
      </div>
      <small class="text-muted">{{ progress }}%</small>
    </div>
    
    <div v-if="uploadedUrl" class="uploaded-image mt-3">
      <img :src="uploadedUrl" alt="上传的图片" class="img-fluid rounded">
      <div class="mt-2">
        <button @click="copyUrl" class="btn btn-sm btn-outline-primary me-2">
          <i class="fas fa-copy"></i> 复制链接
        </button>
        <button @click="clearUpload" class="btn btn-sm btn-outline-danger">
          <i class="fas fa-trash"></i> 删除
        </button>
      </div>
    </div>
  </div>
</template>

<script>
import { ref } from 'vue'

export default {
  name: 'ImageUploader',
  emits: ['upload-success'],
  setup(props, { emit }) {
    const fileInput = ref(null)
    const uploading = ref(false)
    const progress = ref(0)
    const uploadedUrl = ref('')

    const triggerFileInput = () => {
      fileInput.value.click()
    }

    const handleFileSelect = (event) => {
      const file = event.target.files[0]
      if (file) {
        uploadImage(file)
      }
    }

    const handleDrop = (event) => {
      event.preventDefault()
      const files = event.dataTransfer.files
      if (files.length > 0) {
        uploadImage(files[0])
      }
    }

    const uploadImage = async (file) => {
      // 验证文件类型和大小
      if (!file.type.startsWith('image/')) {
        alert('请选择图片文件')
        return
      }

      if (file.size > 5 * 1024 * 1024) {
        alert('图片大小不能超过 5MB')
        return
      }

      uploading.value = true
      progress.value = 0

      try {
        // 模拟上传进度
        const progressInterval = setInterval(() => {
          if (progress.value < 90) {
            progress.value += 10
          }
        }, 100)

        // 这里应该调用实际的上传API
        // 目前使用模拟上传
        await new Promise(resolve => setTimeout(resolve, 2000))
        
        clearInterval(progressInterval)
        progress.value = 100

        // 模拟上传成功，返回一个占位图片URL
        const imageUrl = `https://via.placeholder.com/800x600/007bff/ffffff?text=${encodeURIComponent(file.name)}`
        uploadedUrl.value = imageUrl
        
        emit('upload-success', imageUrl)
        
        // 在实际项目中，这里应该返回真实的图片URL
        console.log('图片上传成功:', imageUrl)
        
      } catch (error) {
        console.error('上传失败:', error)
        alert('图片上传失败')
      } finally {
        uploading.value = false
        progress.value = 0
      }
    }

    const copyUrl = () => {
      navigator.clipboard.writeText(uploadedUrl.value).then(() => {
        alert('链接已复制到剪贴板')
      }).catch(() => {
        // 降级方案
        const textArea = document.createElement('textarea')
        textArea.value = uploadedUrl.value
        document.body.appendChild(textArea)
        textArea.select()
        document.execCommand('copy')
        document.body.removeChild(textArea)
        alert('链接已复制到剪贴板')
      })
    }

    const clearUpload = () => {
      uploadedUrl.value = ''
      if (fileInput.value) {
        fileInput.value.value = ''
      }
    }

    return {
      fileInput,
      uploading,
      progress,
      uploadedUrl,
      triggerFileInput,
      handleFileSelect,
      handleDrop,
      copyUrl,
      clearUpload
    }
  }
}
</script>

<style scoped>
.upload-area {
  border: 2px dashed #dee2e6;
  border-radius: 0.5rem;
  padding: 2rem;
  text-align: center;
  cursor: pointer;
  transition: all 0.3s ease;
}

.upload-area:hover {
  border-color: #007bff;
  background-color: #f8f9fa;
}

.upload-content {
  pointer-events: none;
}

.uploaded-image {
  text-align: center;
}

.progress {
  height: 0.5rem;
  border-radius: 0.25rem;
  overflow: hidden;
}

.progress-bar {
  background-color: #007bff;
  transition: width 0.3s ease;
}
</style> 