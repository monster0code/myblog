# MyBlog 安装和运行指南

## 环境要求

### 必需软件
- **Go 1.21+** - 后端开发语言
- **Node.js 16+** - 前端开发环境
- **MySQL 8.0+** - 数据库
- **Git** - 版本控制

### 推荐工具
- **Visual Studio Code** - 代码编辑器
- **MySQL Workbench** - 数据库管理工具
- **Postman** - API测试工具

## 安装步骤

### 1. 克隆项目
```bash
git clone <your-repo-url>
cd myBlog
```

### 2. 数据库设置

#### 2.1 安装MySQL
- Windows: 下载并安装 [MySQL Community Server](https://dev.mysql.com/downloads/mysql/)
- 确保MySQL服务正在运行

#### 2.2 创建数据库
```bash
# 登录MySQL
mysql -u root -p

# 创建数据库
CREATE DATABASE myblog CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

# 退出MySQL
exit
```

#### 2.3 初始化数据库
```bash
# 运行初始化脚本
mysql -u root -p myblog < database/init.sql
```

### 3. 后端设置

#### 3.1 安装Go依赖
```bash
cd backend
go mod tidy
```

#### 3.2 配置环境变量
编辑 `backend/config.env` 文件：
```env
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=your_mysql_password
DB_NAME=myblog

JWT_SECRET=your_jwt_secret_key_here
SERVER_PORT=8081
```

**注意：** 请将 `your_mysql_password` 替换为你的MySQL密码，将 `your_jwt_secret_key_here` 替换为一个安全的随机字符串。

#### 3.3 启动后端服务器
```bash
go run main.go
```

如果一切正常，你应该看到：
```
Database connected successfully
Server starting on port 8081
```

### 4. 前端设置

#### 4.1 安装Node.js依赖
```bash
cd frontend
npm install
```

#### 4.2 启动前端开发服务器
```bash
npm run serve
```

如果一切正常，你应该看到：
```
App running at:
- Local:   http://localhost:8080/
- Network: http://192.168.x.x:8080/
```

## 快速启动

### 使用批处理文件（Windows）
```bash
# 双击运行
start.bat
```

### 手动启动
```bash
# 终端1 - 启动后端
cd backend
go run main.go

# 终端2 - 启动前端
cd frontend
npm run serve
```

## 访问应用

- **前端地址**: http://localhost:8080
- **后端API**: http://localhost:8081

## 默认账户

数据库初始化后会创建一个默认管理员账户：
- **用户名**: admin
- **密码**: admin123
- **邮箱**: admin@myblog.com

## 功能测试

### 1. 用户注册
1. 访问 http://localhost:8080/register
2. 填写注册信息
3. 点击注册按钮

### 2. 用户登录
1. 访问 http://localhost:8080/login
2. 使用注册的账户或默认管理员账户登录
3. 登录成功后会自动跳转到首页

### 3. 浏览文章
1. 访问首页查看最新文章
2. 点击文章标题查看详情
3. 使用搜索功能查找文章

## 常见问题

### 1. 数据库连接失败
- 检查MySQL服务是否正在运行
- 确认数据库配置信息正确
- 检查防火墙设置

### 2. 前端无法访问后端API
- 确认后端服务器正在运行
- 检查CORS配置
- 确认端口8081没有被其他程序占用

### 3. 依赖安装失败
- 检查网络连接
- 尝试使用国内镜像源
- 清除缓存后重新安装

### 4. 端口被占用
```bash
# Windows查看端口占用
netstat -ano | findstr :8081

# 杀死占用进程
taskkill /PID <进程ID> /F
```

## 开发建议

### 1. 代码结构
- 后端代码在 `backend/` 目录
- 前端代码在 `frontend/` 目录
- 数据库脚本在 `database/` 目录

### 2. API文档
后端API遵循RESTful设计：
- `GET /api/articles` - 获取文章列表
- `POST /api/articles` - 创建文章
- `GET /api/articles/:id` - 获取文章详情
- `PUT /api/articles/:id` - 更新文章
- `DELETE /api/articles/:id` - 删除文章

### 3. 开发工具
- 使用VS Code的Go和Vue.js插件
- 安装ESLint和Prettier进行代码格式化
- 使用Postman测试API接口

## 部署说明

### 生产环境部署
1. 构建前端项目：`npm run build`
2. 配置生产环境变量
3. 使用PM2或Docker部署后端
4. 配置Nginx反向代理

详细的部署说明请参考各目录下的README文件。

## 技术支持

如果遇到问题，请：
1. 检查控制台错误信息
2. 查看日志文件
3. 确认环境配置正确
4. 参考常见问题解决方案

---

**祝您使用愉快！** 🎉 