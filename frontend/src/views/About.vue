<template>
  <div class="about-page">
    <div class="container">
      <div class="row justify-content-center">
        <div class="col-lg-8">
          <div class="card">
            <div class="card-header text-center">
              <h3 class="mb-0">关于 MyBlog</h3>
            </div>
            <div class="card-body">
              <p class="lead">
                欢迎来到 MyBlog，这是一个基于现代技术栈构建的个人博客系统。
              </p>
              
              <h5>技术栈</h5>
              <ul>
                <li><strong>前端：</strong>Vue.js 3 + Bootstrap 5</li>
                <li><strong>后端：</strong>Go + Gin框架</li>
                <li><strong>数据库：</strong>MySQL</li>
                <li><strong>认证：</strong>JWT</li>
              </ul>
              
              <h5>功能特性</h5>
              <ul>
                <li>用户注册和登录</li>
                <li>文章的发布、编辑和删除</li>
                <li>评论系统</li>
                <li>标签和分类管理</li>
                <li>文章搜索功能</li>
                <li>响应式设计</li>
              </ul>
              
              <h5>开发说明</h5>
              <p>
                这是一个学习项目，展示了如何使用现代Web技术构建一个完整的博客系统。
                项目采用前后端分离的架构，具有良好的可扩展性和维护性。
              </p>
              
              <div class="text-center mt-4">
                <router-link to="/articles" class="btn btn-primary">
                  开始阅读文章
                </router-link>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
export default {
  name: 'About'
}
</script>

<style scoped>
.about-page {
  min-height: 60vh;
}

.card {
  border-radius: 15px;
}

.card-header {
  background: linear-gradient(135deg, var(--primary-color) 0%, var(--accent-color) 100%);
  color: white;
  border-radius: 15px 15px 0 0 !important;
}
</style> 