# Copilot API 集成指南

## 概述

本项目已集成 [copilot-api](https://github.com/ericc-ch/copilot-api) 工具，可以将 GitHub Copilot API 作为 Claude Code 的替代方案使用。这提供了更快的响应速度和更好的可用性。

## 工作原理

1. **copilot-api**: 将 GitHub Copilot API 暴露为 OpenAI 兼容的 HTTP API
2. **auto-pr**: 直接调用 copilot-api 的 HTTP 接口进行代码分析
3. **Fallback 机制**: 如果 Copilot API 不可用，自动回退到 Claude CLI

## 安装和配置

### 1. 安装 copilot-api

```bash
# 使用 npm/npx 安装
npm install -g copilot-api

# 或使用 npx 直接运行
npx copilot-api@latest start --port 4141
```

### 2. 配置方式

#### 方式一：配置文件

在 `config.json` 中启用 Copilot API：

```json
{
  "claude": {
    "copilot_api": {
      "enabled": true,
      "base_url": "http://localhost:4141",
      "api_key": "dummy",
      "timeout": 300
    }
  }
}
```

#### 方式二：环境变量

```bash
export USE_COPILOT_API=true
export COPILOT_API_URL=http://localhost:4141
export COPILOT_API_KEY=dummy
```

### 3. 启动服务

```bash
# 启动 copilot-api 服务
npx copilot-api@latest start --port 4141

# 在另一个终端启动 auto-pr
./auto-pr.exe -repo https://github.com/owner/repo
```

## 优先级顺序

系统按以下优先级选择分析引擎：

1. **Copilot API** (如果启用且可用)
2. **MCP 协议** (如果可用)
3. **Claude CLI** (fallback)

## 配置参数

### Copilot API 配置

| 参数 | 说明 | 默认值 | 必需 |
|------|------|--------|------|
| `enabled` | 是否启用 Copilot API | `false` | 否 |
| `base_url` | Copilot API 服务地址 | `http://localhost:4141` | 否 |
| `api_key` | API 密钥 (可以是 "dummy") | `"dummy"` | 否 |
| `timeout` | 请求超时时间(秒) | `300` | 否 |

### 环境变量

| 变量名 | 说明 | 示例值 |
|--------|------|--------|
| `USE_COPILOT_API` | 启用 Copilot API | `true` |
| `COPILOT_API_URL` | API 服务地址 | `http://localhost:4141` |
| `COPILOT_API_KEY` | API 密钥 | `dummy` |

## 使用示例

### 基本使用

```bash
# 1. 启动 Copilot API 服务
npx copilot-api@latest start --port 4141

# 2. 运行 auto-pr 分析
./auto-pr.exe -repo https://github.com/foamzou/melody
```

### 高级配置

```bash
# 启动带限流的 Copilot API
npx copilot-api@latest start --port 4141 --rate-limit 30

# 设置环境变量并运行
export USE_COPILOT_API=true
export COPILOT_API_URL=http://localhost:4141
./auto-pr.exe -repo https://github.com/owner/repo -dry-run
```

## 优势

1. **更快响应**: HTTP API 调用比 CLI 启动更快
2. **更好控制**: 可以设置速率限制和请求管理
3. **监控能力**: copilot-api 提供使用监控面板
4. **稳定性**: 不依赖 CLI 进程启动
5. **成本效益**: 使用 GitHub Copilot 的订阅服务

## 故障排除

### 常见问题

1. **连接被拒绝**
   ```
   dial tcp [::1]:4141: connectex: No connection could be made
   ```
   **解决方案**: 确保 copilot-api 服务正在运行

2. **认证失败**
   ```
   401 Unauthorized
   ```
   **解决方案**: 运行 `npx copilot-api@latest auth` 重新认证

3. **速率限制**
   ```
   429 Too Many Requests
   ```
   **解决方案**: 使用 `--rate-limit` 参数或增加等待时间

### 调试技巧

1. **启用详细日志**:
   ```bash
   npx copilot-api@latest start --verbose
   ```

2. **检查使用情况**:
   ```bash
   npx copilot-api@latest check-usage
   ```

3. **查看监控面板**:
   访问 `http://localhost:4141/usage` 查看使用统计

## 注意事项

1. **GitHub 政策**: 遵守 GitHub 的使用政策，避免过度自动化请求
2. **速率限制**: 建议设置合理的速率限制 (30秒间隔)
3. **认证**: 确保 GitHub Copilot 订阅有效
4. **网络**: 需要稳定的网络连接到 GitHub API

## 技术细节

### API 调用流程

1. auto-pr 发送 OpenAI 兼容的请求到 copilot-api
2. copilot-api 将请求转换为 GitHub Copilot API 格式
3. GitHub Copilot API 处理请求并返回结果
4. copilot-api 将结果转换为 OpenAI 格式返回
5. auto-pr 解析结果并生成 PR

### Fallback 机制

如果 Copilot API 不可用，系统会自动：
1. 尝试 MCP 协议连接
2. 回退到 Claude CLI 执行
3. 记录详细的错误日志

这确保了在任何情况下都能正常工作。