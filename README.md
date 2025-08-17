# MyBlog - 个人博客系统

一个基于Vue.js + Go Gin + MySQL的现代化个人博客系统。

## 技术栈

### 前端
- Vue.js 3
- Bootstrap 5
- Axios (HTTP客户端)
- Vue Router (路由管理)

### 后端
- Go 1.21+
- Gin框架 (Web框架)
- GORM (ORM框架)
- JWT (身份认证)
- MySQL 8.0+

## 功能特性

- ✅ 用户注册/登录系统
- ✅ 文章发布/编辑/删除
- ✅ 评论系统
- ✅ 标签/分类管理
- ✅ 文章搜索功能
- ✅ 响应式设计
- ✅ 天蓝色主题

## 项目结构

```
myBlog/
├── backend/          # Go Gin后端
│   ├── main.go
│   ├── config/
│   ├── controllers/
│   ├── models/
│   ├── routes/
│   └── middleware/
├── frontend/         # Vue.js前端
│   ├── src/
│   ├── public/
│   └── package.json
├── database/         # 数据库脚本
└── README.md
```

## 快速开始

### 1. 克隆项目
```bash
git clone <your-repo-url>
cd myBlog
```

### 2. 数据库设置
```bash
# 创建MySQL数据库
mysql -u root -p
CREATE DATABASE myblog CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

### 3. 后端设置
```bash
cd backend
go mod init myblog
go mod tidy
go run main.go
```

### 4. 前端设置
```bash
cd frontend
npm install
npm run serve
```

### 5. 访问应用
- 前端: http://localhost:8080
- 后端API: http://localhost:8081

## 开发环境要求

- Go 1.21+
- Node.js 16+
- MySQL 8.0+
- Git

## 部署

详细的部署说明请参考各目录下的README文件。 