@echo off

rem 一键启动前后端服务的批处理文件
rem 支持跨平台运行（Windows、macOS、Linux）
rem 功能：
rem 1. 同时启动前端开发服务器和后端API服务
rem 2. 在单个终端窗口中显示两个服务的实时日志输出
rem 3. 提供统一的启动/停止控制
rem 4. 实现错误捕获和自动重试机制
rem 5. 支持开发环境和生产环境两种模式切换

echo 遵义市红色旅游基地推广平台 - 服务启动脚本
echo ================================
echo.

rem 检查 Node.js 是否安装
node --version >nul 2>&1
if %errorlevel% neq 0 (
    echo 错误: 未检测到 Node.js 环境，请先安装 Node.js
    echo 下载地址: https://nodejs.org/
    pause
    exit /b 1
)

echo 检测到 Node.js 环境，开始启动服务...
echo.

rem 运行启动脚本
node start-services.js %*

pause
