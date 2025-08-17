<template>
  <div class="markdown-editor">
    <div class="editor-toolbar mb-3">
      <div class="d-flex justify-content-between align-items-center">
        <div class="btn-group" role="group">
          <button type="button" class="btn btn-outline-secondary btn-sm" @click="insertText('**', '**')" title="粗体">
            <i class="fas fa-bold"></i>
          </button>
          <button type="button" class="btn btn-outline-secondary btn-sm" @click="insertText('*', '*')" title="斜体">
            <i class="fas fa-italic"></i>
          </button>
          <button type="button" class="btn btn-outline-secondary btn-sm" @click="insertText('~~', '~~')" title="删除线">
            <i class="fas fa-strikethrough"></i>
          </button>
          <div class="btn-group" role="group">
            <button type="button" class="btn btn-outline-secondary btn-sm dropdown-toggle" data-bs-toggle="dropdown">
              <i class="fas fa-heading"></i>
            </button>
            <ul class="dropdown-menu">
              <li><a class="dropdown-item" href="#" @click="insertText('# ', '')">H1</a></li>
              <li><a class="dropdown-item" href="#" @click="insertText('## ', '')">H2</a></li>
              <li><a class="dropdown-item" href="#" @click="insertText('### ', '')">H3</a></li>
            </ul>
          </div>
          <button type="button" class="btn btn-outline-secondary btn-sm" @click="insertText('- ', '')" title="无序列表">
            <i class="fas fa-list-ul"></i>
          </button>
          <button type="button" class="btn btn-outline-secondary btn-sm" @click="insertText('1. ', '')" title="有序列表">
            <i class="fas fa-list-ol"></i>
          </button>
          <button type="button" class="btn btn-outline-secondary btn-sm" @click="insertText('[', '](url)')" title="链接">
            <i class="fas fa-link"></i>
          </button>
          <button type="button" class="btn btn-outline-secondary btn-sm" @click="insertText('![alt](', ')')" title="图片">
            <i class="fas fa-image"></i>
          </button>
          <button type="button" class="btn btn-outline-secondary btn-sm" @click="insertText('```\n', '\n```')" title="代码块">
            <i class="fas fa-code"></i>
          </button>
          <button type="button" class="btn btn-outline-secondary btn-sm" @click="insertText('`', '`')" title="行内代码">
            <i class="fas fa-terminal"></i>
          </button>
          <button type="button" class="btn btn-outline-secondary btn-sm" @click="insertText('> ', '')" title="引用">
            <i class="fas fa-quote-left"></i>
          </button>
          <button type="button" class="btn btn-outline-secondary btn-sm" @click="insertText('---', '')" title="分割线">
            <i class="fas fa-minus"></i>
          </button>
        </div>
        
        <div class="btn-group" role="group">
          <button type="button" class="btn btn-outline-info btn-sm" @click="clearContent" title="清空内容">
            <i class="fas fa-eraser"></i>
          </button>
          <button type="button" class="btn btn-outline-warning btn-sm" @click="insertSample" title="插入示例">
            <i class="fas fa-magic"></i>
          </button>
        </div>
      </div>
    </div>
    
    <div class="row">
      <div class="col-md-6">
        <div class="form-group">
          <label class="form-label">Markdown 内容</label>
          <textarea
            ref="editor"
            class="form-control"
            :value="modelValue"
            @input="updateValue"
            rows="20"
            placeholder="在这里输入Markdown内容..."
          ></textarea>
        </div>
      </div>
      <div class="col-md-6">
        <div class="form-group">
          <label class="form-label">预览</label>
          <div class="preview-container">
            <div class="markdown-preview" v-html="renderedContent"></div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import { ref, computed, nextTick, onMounted } from 'vue'
import { marked } from 'marked'
import hljs from 'highlight.js'

export default {
  name: 'MarkdownEditor',
  props: {
    modelValue: {
      type: String,
      default: ''
    }
  },
  emits: ['update:modelValue'],
  setup(props, { emit }) {
    const editor = ref(null)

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
      if (!props.modelValue) return '<p class="text-muted">预览区域</p>'
      return marked(props.modelValue)
    })

    const updateValue = (event) => {
      emit('update:modelValue', event.target.value)
    }

    const insertText = (before, after) => {
      const textarea = editor.value
      const start = textarea.selectionStart
      const end = textarea.selectionEnd
      const selectedText = textarea.value.substring(start, end)
      const newText = before + selectedText + after
      
      const newValue = textarea.value.substring(0, start) + newText + textarea.value.substring(end)
      emit('update:modelValue', newValue)
      
      nextTick(() => {
        textarea.focus()
        textarea.setSelectionRange(start + before.length, start + before.length + selectedText.length)
      })
    }

    const clearContent = () => {
      if (confirm('确定要清空所有内容吗？')) {
        emit('update:modelValue', '')
        nextTick(() => {
          editor.value?.focus()
        })
      }
    }

    const insertSample = () => {
      const sampleContent = `# 文章标题

## 简介

这是一篇示例文章，展示了Markdown的各种功能。

## 文本格式

**粗体文本** 和 *斜体文本* 以及 ~~删除线文本~~

## 列表

### 无序列表
- 项目1
- 项目2
- 项目3

### 有序列表
1. 第一步
2. 第二步
3. 第三步

## 代码

### 行内代码
使用 \`console.log()\` 输出信息

### 代码块
\`\`\`javascript
function hello() {
  console.log('Hello, World!');
}
\`\`\`

## 引用

> 这是一段引用文本
> 可以包含多行内容

## 链接和图片

[访问百度](https://www.baidu.com)

![示例图片](https://via.placeholder.com/400x300/007bff/ffffff?text=示例图片)

## 表格

| 列1 | 列2 | 列3 |
|-----|-----|-----|
| 内容1 | 内容2 | 内容3 |
| 内容4 | 内容5 | 内容6 |

---

*文章结束*`
      
      emit('update:modelValue', sampleContent)
      nextTick(() => {
        editor.value?.focus()
      })
    }

    // 设置键盘快捷键
    onMounted(() => {
      const handleKeydown = (event) => {
        // Ctrl/Cmd + B: 粗体
        if ((event.ctrlKey || event.metaKey) && event.key === 'b') {
          event.preventDefault()
          insertText('**', '**')
        }
        // Ctrl/Cmd + I: 斜体
        if ((event.ctrlKey || event.metaKey) && event.key === 'i') {
          event.preventDefault()
          insertText('*', '*')
        }
        // Ctrl/Cmd + K: 链接
        if ((event.ctrlKey || event.metaKey) && event.key === 'k') {
          event.preventDefault()
          insertText('[', '](url)')
        }
      }

      const textarea = editor.value
      if (textarea) {
        textarea.addEventListener('keydown', handleKeydown)
      }
    })

    return {
      editor,
      renderedContent,
      updateValue,
      insertText,
      clearContent,
      insertSample
    }
  }
}
</script>

<style scoped>
.markdown-editor {
  border: 1px solid #dee2e6;
  border-radius: 0.5rem;
  padding: 1.5rem;
  background-color: #fff;
  box-shadow: 0 0.125rem 0.25rem rgba(0, 0, 0, 0.075);
}

.editor-toolbar {
  border-bottom: 2px solid #e9ecef;
  padding-bottom: 1rem;
  margin-bottom: 1.5rem;
}

.editor-toolbar .btn {
  margin-right: 0.25rem;
  border-radius: 0.375rem;
  transition: all 0.2s ease;
}

.editor-toolbar .btn:hover {
  transform: translateY(-1px);
  box-shadow: 0 0.125rem 0.25rem rgba(0, 0, 0, 0.15);
}

.preview-container {
  border: 1px solid #dee2e6;
  border-radius: 0.5rem;
  padding: 1.5rem;
  height: 100%;
  min-height: 400px;
  overflow-y: auto;
  background-color: #f8f9fa;
  box-shadow: inset 0 0.125rem 0.25rem rgba(0, 0, 0, 0.075);
}

.form-control {
  border-radius: 0.375rem;
  border: 1px solid #ced4da;
  transition: border-color 0.15s ease-in-out, box-shadow 0.15s ease-in-out;
}

.form-control:focus {
  border-color: #007bff;
  box-shadow: 0 0 0 0.2rem rgba(0, 123, 255, 0.25);
}

.markdown-preview {
  line-height: 1.6;
}

.markdown-preview h1,
.markdown-preview h2,
.markdown-preview h3,
.markdown-preview h4,
.markdown-preview h5,
.markdown-preview h6 {
  margin-top: 1.5rem;
  margin-bottom: 1rem;
  font-weight: 600;
}

.markdown-preview h1 { font-size: 2rem; }
.markdown-preview h2 { font-size: 1.75rem; }
.markdown-preview h3 { font-size: 1.5rem; }

.markdown-preview p {
  margin-bottom: 1rem;
}

.markdown-preview ul,
.markdown-preview ol {
  margin-bottom: 1rem;
  padding-left: 2rem;
}

.markdown-preview blockquote {
  border-left: 4px solid #007bff;
  padding-left: 1rem;
  margin: 1rem 0;
  color: #6c757d;
}

.markdown-preview code {
  background-color: #f8f9fa;
  padding: 0.2rem 0.4rem;
  border-radius: 0.25rem;
  font-size: 0.875em;
}

.markdown-preview pre {
  background-color: #f8f9fa;
  padding: 1rem;
  border-radius: 0.375rem;
  overflow-x: auto;
  margin: 1rem 0;
}

.markdown-preview pre code {
  background-color: transparent;
  padding: 0;
}

.markdown-preview img {
  max-width: 100%;
  height: auto;
  border-radius: 0.375rem;
}

.markdown-preview table {
  width: 100%;
  border-collapse: collapse;
  margin: 1rem 0;
}

.markdown-preview th,
.markdown-preview td {
  border: 1px solid #dee2e6;
  padding: 0.5rem;
  text-align: left;
}

.markdown-preview th {
  background-color: #f8f9fa;
  font-weight: 600;
}
</style> 