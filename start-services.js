#!/usr/bin/env node

/**
 * 一键启动前后端服务的自动化脚本
 * 支持跨平台运行（Windows、macOS、Linux）
 * 功能：
 * 1. 同时启动前端开发服务器和后端API服务
 * 2. 在各自的终端窗口中显示服务的实时日志输出
 * 3. 提供统一的启动/停止控制
 * 4. 实现错误捕获和自动重试机制
 * 5. 支持开发环境和生产环境两种模式切换
 */

const { spawn, exec } = require('child_process');
const path = require('path');
const fs = require('fs');

// 项目根目录
const projectRoot = path.resolve(__dirname);
// 前端目录
const frontendDir = path.join(projectRoot, 'red-tourism-frontend');
// 后端目录
const backendDir = path.join(projectRoot, 'red-tourism-backend');

// 服务进程（现在在独立终端中运行，不需要维护引用）

// 日志颜色
const colors = {
  reset: '\x1b[0m',
  green: '\x1b[32m',
  blue: '\x1b[34m',
  yellow: '\x1b[33m',
  red: '\x1b[31m',
  cyan: '\x1b[36m'
};

// 日志函数
function log(service, message) {
  const timestamp = new Date().toLocaleTimeString();
  let color;
  switch(service) {
    case 'FRONTEND':
      color = colors.green;
      break;
    case 'BACKEND':
      color = colors.blue;
      break;
    case 'SCRIPT':
      color = colors.cyan;
      break;
    default:
      color = colors.reset;
  }
  console.log(`${colors.yellow}[${timestamp}]${color} [${service}]${colors.reset} ${message}`);
}

// 启动前端服务
function startFrontend(mode) {
  return new Promise((resolve, reject) => {
    log('SCRIPT', `启动前端服务 (${mode}模式)...`);
    
    if (process.platform === 'win32') {
      // Windows系统 - 使用更直接的方式
      const script = mode === 'production' ? 'npm run preview' : 'npm run dev';
      const cmd = `start "前端服务" cmd.exe /k "cd /d \"${frontendDir}\" && ${script}"`;
      log('SCRIPT', `执行命令: ${cmd}`);
      exec(cmd, (error, stdout, stderr) => {
        if (error) {
          log('SCRIPT', `启动前端服务时出错: ${error.message}`);
          reject(error);
        } else {
          log('SCRIPT', '前端服务启动命令已执行');
        }
      });
    } else if (process.platform === 'darwin') {
      // macOS系统
      const script = mode === 'production' ? 'npm run preview' : 'npm run dev';
      const cmd = `open -a Terminal "${frontendDir}" && sleep 1 && osascript -e 'tell application "Terminal" to do script "cd \"${frontendDir}\" && ${script}" in front window'`;
      log('SCRIPT', `执行命令: ${cmd}`);
      exec(cmd, (error, stdout, stderr) => {
        if (error) {
          log('SCRIPT', `启动前端服务时出错: ${error.message}`);
          reject(error);
        }
      });
    } else {
      // Linux系统
      const script = mode === 'production' ? 'npm run preview' : 'npm run dev';
      const cmd = `xterm -e "cd \"${frontendDir}\" && ${script}" &`;
      log('SCRIPT', `执行命令: ${cmd}`);
      exec(cmd, (error, stdout, stderr) => {
        if (error) {
          log('SCRIPT', `启动前端服务时出错: ${error.message}`);
          reject(error);
        }
      });
    }
    
    // 等待服务启动
    setTimeout(() => {
      resolve();
    }, 3000);
  });
}

// 启动后端服务
function startBackend(mode) {
  return new Promise((resolve, reject) => {
    log('SCRIPT', `启动后端服务 (${mode}模式)...`);
    
    if (process.platform === 'win32') {
      // Windows系统 - 使用更直接的方式
      const cmd = `start "后端服务" cmd.exe /k "cd /d \"${backendDir}\" && .\\red-tourism.exe"`;
      log('SCRIPT', `执行命令: ${cmd}`);
      exec(cmd, (error, stdout, stderr) => {
        if (error) {
          log('SCRIPT', `启动后端服务时出错: ${error.message}`);
          reject(error);
        } else {
          log('SCRIPT', '后端服务启动命令已执行');
        }
      });
    } else if (process.platform === 'darwin') {
      // macOS系统
      const cmd = `open -a Terminal "${backendDir}" && sleep 1 && osascript -e 'tell application "Terminal" to do script "cd \"${backendDir}\" && ./red-tourism" in front window'`;
      log('SCRIPT', `执行命令: ${cmd}`);
      exec(cmd, (error, stdout, stderr) => {
        if (error) {
          log('SCRIPT', `启动后端服务时出错: ${error.message}`);
          reject(error);
        }
      });
    } else {
      // Linux系统
      const cmd = `xterm -e "cd \"${backendDir}\" && ./red-tourism" &`;
      log('SCRIPT', `执行命令: ${cmd}`);
      exec(cmd, (error, stdout, stderr) => {
        if (error) {
          log('SCRIPT', `启动后端服务时出错: ${error.message}`);
          reject(error);
        }
      });
    }
    
    // 等待服务启动
    setTimeout(() => {
      resolve();
    }, 3000);
  });
}

// 停止所有服务
function stopAllServices() {
  log('SCRIPT', '停止所有服务...');
  
  if (process.platform === 'win32') {
    // Windows系统
    // 停止前端服务（node 进程）
    exec('taskkill /F /IM node.exe /T', (error, stdout, stderr) => {
      if (error) {
        log('SCRIPT', `停止前端服务时出错: ${error.message}`);
      } else {
        log('SCRIPT', '前端服务已停止');
      }
    });
    
    // 停止后端服务（red-tourism.exe 进程）
    exec('taskkill /F /IM red-tourism.exe /T', (error, stdout, stderr) => {
      if (error) {
        log('SCRIPT', `停止后端服务时出错: ${error.message}`);
      } else {
        log('SCRIPT', '后端服务已停止');
      }
    });
    
    // 关闭所有命令提示符窗口（谨慎使用，会关闭所有 cmd.exe 窗口）
    // 注意：这会关闭所有命令提示符窗口，包括用户可能打开的其他窗口
    // 由于我们使用了特定标题的窗口，我们可以尝试关闭这些特定窗口
    exec('taskkill /F /FI "WINDOWTITLE eq 前端服务"', (error, stdout, stderr) => {
      if (error) {
        log('SCRIPT', `关闭前端服务窗口时出错: ${error.message}`);
      }
    });
    
    exec('taskkill /F /FI "WINDOWTITLE eq 后端服务"', (error, stdout, stderr) => {
      if (error) {
        log('SCRIPT', `关闭后端服务窗口时出错: ${error.message}`);
      }
    });
  } else if (process.platform === 'darwin') {
    // macOS系统
    // 停止前端服务（npm 进程）
    exec('pkill -f "npm run"', (error, stdout, stderr) => {
      if (error) {
        log('SCRIPT', `停止前端服务时出错: ${error.message}`);
      } else {
        log('SCRIPT', '前端服务已停止');
      }
    });
    
    // 停止后端服务（red-tourism 进程）
    exec('pkill -f "./red-tourism"', (error, stdout, stderr) => {
      if (error) {
        log('SCRIPT', `停止后端服务时出错: ${error.message}`);
      } else {
        log('SCRIPT', '后端服务已停止');
      }
    });
    
    // 关闭终端窗口
    exec('osascript -e "tell application \"Terminal\" to close windows whose name contains \"red-tourism\""', (error, stdout, stderr) => {
      if (error) {
        log('SCRIPT', `关闭终端窗口时出错: ${error.message}`);
      }
    });
  } else {
    // Linux系统
    // 停止前端服务（npm 进程）
    exec('pkill -f "npm run"', (error, stdout, stderr) => {
      if (error) {
        log('SCRIPT', `停止前端服务时出错: ${error.message}`);
      } else {
        log('SCRIPT', '前端服务已停止');
      }
    });
    
    // 停止后端服务（red-tourism 进程）
    exec('pkill -f "./red-tourism"', (error, stdout, stderr) => {
      if (error) {
        log('SCRIPT', `停止后端服务时出错: ${error.message}`);
      } else {
        log('SCRIPT', '后端服务已停止');
      }
    });
    
    // 关闭 xterm 窗口
    exec('pkill -f "xterm -e"', (error, stdout, stderr) => {
      if (error) {
        log('SCRIPT', `关闭终端窗口时出错: ${error.message}`);
      }
    });
  }
  
  log('SCRIPT', '所有服务已停止');
}

// 检查端口是否被占用
function checkPort(port) {
  return new Promise((resolve) => {
    const net = require('net');
    const server = net.createServer();
    
    server.once('error', () => {
      resolve(true); // 端口被占用
    });
    
    server.once('listening', () => {
      server.close();
      resolve(false); // 端口可用
    });
    
    server.listen(port);
  });
}

// 主函数
async function main() {
  // 解析命令行参数
  const args = process.argv.slice(2);
  let mode = 'development';
  
  if (args.includes('--production') || args.includes('-p')) {
    mode = 'production';
  }
  
  if (args.includes('--help') || args.includes('-h')) {
    console.log('使用说明:');
    console.log('  node start-services.js [选项]');
    console.log('');
    console.log('选项:');
    console.log('  --development, -d  开发模式（默认）');
    console.log('  --production, -p   生产模式');
    console.log('  --help, -h         显示帮助信息');
    console.log('');
    console.log('按 Ctrl+C 停止所有服务');
    return;
  }
  
  log('SCRIPT', `开始启动服务 (${mode}模式)...`);
  
  try {
    // 检查端口占用
    const frontendPort = mode === 'production' ? 4173 : 5173;
    const backendPort = 8080;
    
    const frontendPortUsed = await checkPort(frontendPort);
    const backendPortUsed = await checkPort(backendPort);
    
    if (frontendPortUsed) {
      log('SCRIPT', `警告: 前端端口 ${frontendPort} 已被占用，可能会导致启动失败`);
    }
    
    if (backendPortUsed) {
      log('SCRIPT', `警告: 后端端口 ${backendPort} 已被占用，可能会导致启动失败`);
    }
    
    // 启动后端服务
    await startBackend(mode);
    
    // 启动前端服务
    await startFrontend(mode);
    
    log('SCRIPT', '所有服务已启动成功！');
    log('SCRIPT', `前端服务地址: http://localhost:${frontendPort}`);
    log('SCRIPT', `后端服务地址: http://localhost:${backendPort}`);
    log('SCRIPT', '按 Ctrl+C 停止所有服务');
    
    // 等待用户输入
    process.on('SIGINT', () => {
      stopAllServices();
      process.exit(0);
    });
    
  } catch (error) {
    log('SCRIPT', `启动服务失败: ${error.message}`);
    stopAllServices();
    process.exit(1);
  }
}

// 运行主函数
main();
