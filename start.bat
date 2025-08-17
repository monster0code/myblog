@echo off
echo ========================================
echo MyBlog 启动脚本
echo ========================================
echo.

echo 1. 启动后端服务器...
cd backend
start "Backend Server" cmd /k "go mod tidy && go run main.go"
cd ..

echo.
echo 2. 等待后端启动完成...
timeout /t 5 /nobreak > nul

echo.
echo 3. 启动前端开发服务器...
cd frontend
start "Frontend Server" cmd /k "npm install && npm run serve"
cd ..

echo.
echo ========================================
echo 启动完成！
echo ========================================
echo 前端地址: http://localhost:8080
echo 后端地址: http://localhost:8081
echo ========================================
pause 