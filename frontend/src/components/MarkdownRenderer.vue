<template>
  <div class="markdown-content" v-html="renderedContent" @load="handleImageLoad" @error="handleImageError"></div>
</template>

<script>
import { computed, onMounted, nextTick } from 'vue'
import { marked } from 'marked'
import hljs from 'highlight.js'

export default {
  name: 'MarkdownRenderer',
  props: {
    content: {
      type: String,
      default: ''
    }
  },
  setup(props) {
    // 配置marked
    marked.setOptions({
      highlight: function(code, lang) {
        if (lang && hljs.getLanguage(lang)) {
          try {
            return hljs.highlight(code, { language: lang }).value
          } catch (err) {}
        }
        return hljs.highlightAuto(code).value
      },
      breaks: true,
      gfm: true
    })

    const renderedContent = computed(() => {
      if (!props.content) return ''
      const html = marked(props.content)
      console.log('Rendered HTML:', html) // 调试信息
      return html
    })

    const handleImageLoad = (event) => {
      console.log('图片加载成功:', event.target.src)
    }

    const handleImageError = (event) => {
      console.log('图片加载失败:', event.target.src)
      // 设置默认图片
      event.target.src = 'https://via.placeholder.com/400x300/f8f9fa/6c757d?text=图片加载失败'
      event.target.alt = '图片加载失败'
    }

    // 处理图片加载
    const setupImageHandlers = () => {
      nextTick(() => {
        const images = document.querySelectorAll('.markdown-content img')
        images.forEach(img => {
          img.addEventListener('load', () => {
            console.log('图片加载成功:', img.src)
          })
          img.addEventListener('error', () => {
            console.log('图片加载失败:', img.src)
            img.src = 'https://via.placeholder.com/400x300/f8f9fa/6c757d?text=图片加载失败'
            img.alt = '图片加载失败'
          })
        })
      })
    }

    onMounted(() => {
      setupImageHandlers()
    })

    return {
      renderedContent,
      handleImageLoad,
      handleImageError,
      setupImageHandlers
    }
  }
}
</script>

<style scoped>
.markdown-content {
  line-height: 1.8;
  font-size: 1.1rem;
}

.markdown-content h1,
.markdown-content h2,
.markdown-content h3,
.markdown-content h4,
.markdown-content h5,
.markdown-content h6 {
  margin-top: 2rem;
  margin-bottom: 1rem;
  font-weight: 600;
  color: #2c3e50;
}

.markdown-content h1 { 
  font-size: 2.5rem; 
  border-bottom: 2px solid #007bff;
  padding-bottom: 0.5rem;
}

.markdown-content h2 { 
  font-size: 2rem; 
  border-bottom: 1px solid #e9ecef;
  padding-bottom: 0.3rem;
}

.markdown-content h3 { font-size: 1.5rem; }

.markdown-content p {
  margin-bottom: 1.5rem;
  text-align: justify;
}

.markdown-content ul,
.markdown-content ol {
  margin-bottom: 1.5rem;
  padding-left: 2rem;
}

.markdown-content li {
  margin-bottom: 0.5rem;
}

.markdown-content blockquote {
  border-left: 4px solid #007bff;
  padding: 1rem 1.5rem;
  margin: 1.5rem 0;
  background-color: #f8f9fa;
  border-radius: 0.375rem;
  color: #6c757d;
  font-style: italic;
}

.markdown-content blockquote p {
  margin-bottom: 0;
}

.markdown-content code {
  background-color: #f8f9fa;
  padding: 0.2rem 0.4rem;
  border-radius: 0.25rem;
  font-size: 0.875em;
  color: #e83e8c;
  border: 1px solid #e9ecef;
}

.markdown-content pre {
  background-color: #f8f9fa;
  padding: 1.5rem;
  border-radius: 0.5rem;
  overflow-x: auto;
  margin: 1.5rem 0;
  border: 1px solid #e9ecef;
}

.markdown-content pre code {
  background-color: transparent;
  padding: 0;
  border: none;
  color: inherit;
}

.markdown-content img {
  max-width: 100%;
  height: auto;
  border-radius: 0.5rem;
  box-shadow: 0 0.125rem 0.25rem rgba(0, 0, 0, 0.075);
  margin: 1rem 0;
}

.markdown-content table {
  width: 100%;
  border-collapse: collapse;
  margin: 1.5rem 0;
  box-shadow: 0 0.125rem 0.25rem rgba(0, 0, 0, 0.075);
  border-radius: 0.375rem;
  overflow: hidden;
}

.markdown-content th,
.markdown-content td {
  border: 1px solid #dee2e6;
  padding: 0.75rem;
  text-align: left;
}

.markdown-content th {
  background-color: #007bff;
  color: white;
  font-weight: 600;
}

.markdown-content tr:nth-child(even) {
  background-color: #f8f9fa;
}

.markdown-content tr:hover {
  background-color: #e9ecef;
}

.markdown-content a {
  color: #007bff;
  text-decoration: none;
}

.markdown-content a:hover {
  text-decoration: underline;
}

.markdown-content hr {
  border: none;
  border-top: 2px solid #e9ecef;
  margin: 2rem 0;
}

.markdown-content strong {
  font-weight: 600;
  color: #2c3e50;
}

.markdown-content em {
  font-style: italic;
  color: #6c757d;
}

.markdown-content del {
  text-decoration: line-through;
  color: #6c757d;
}
</style> 