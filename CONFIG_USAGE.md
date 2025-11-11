# 配置文件使用指南

## 配置文件列表

| 配置文件 | 用途 | 特点 | 超时时间 |
|---------|------|------|----------|
| `config-copilot.json` | 完整功能分析 | 详细提示，完整PR模板 | 180秒 |
| `config-daily.json` | 日常使用 | 快速分析，简洁模板 | 120秒 |
| `config-security.json` | 安全检查 | 专注安全漏洞，草稿PR | 300秒 |

## 使用方法

### 1. 完整功能分析
```bash
./auto-pr.exe -config config-copilot.json -repo https://github.com/owner/repo
```
- ✅ 最详细的分析
- ✅ 包含完整的代码修改
- ✅ 适合深度代码审查

### 2. 快速日常使用
```bash
./auto-pr.exe -config config-daily.json -repo https://github.com/owner/repo
```
- ⚡ 速度快 (120秒超时)
- 📋 专注主要问题
- 🎯 适合日常检查

### 3. 安全漏洞检查
```bash
./auto-pr.exe -config config-security.json -repo https://github.com/owner/repo
```
- 🔒 只关注安全问题
- 🚨 严重问题创建草稿PR
- ⚡ 适合安全审计

## 环境变量快捷方式

如果不使用配置文件，可以通过环境变量启用 Copilot API：

```bash
# Windows
set USE_COPILOT_API=true
set COPILOT_API_URL=http://localhost:4141
./auto-pr.exe -repo https://github.com/owner/repo

# Linux/macOS
export USE_COPILOT_API=true
export COPILOT_API_URL=http://localhost:4141
./auto-pr.exe -repo https://github.com/owner/repo
```

## 配置文件参数说明

### GitHub 配置
```json
"github": {
  "token": "your_github_token_here",  // GitHub token (可留空，会从.github_token读取)
  "base_url": "https://api.github.com", // GitHub API URL
  "timeout": 30000                       // 超时时间(毫秒)
}
```

### Claude/Copilot 配置
```json
"claude": {
  "analysis_prompt": "...", // 分析提示词
  "output_format": "json",    // 输出格式
  "timeout": 180,             // 分析超时(秒)
  "copilot_api": {
    "enabled": true,                    // 启用 Copilot API
    "base_url": "http://localhost:4141", // API 地址
    "api_key": "dummy",                  // API 密钥
    "timeout": 180                       // API 超时(秒)
  }
}
```

### 分析配置
```json
"analysis": {
  "scope": "comprehensive",           // 分析范围
  "max_files": 100,                     // 最大文件数
  "exclude_patterns": [                 // 排除模式
    "*.log",
    "node_modules/*",
    ".git/*"
  ]
}
```

### PR 配置
```json
"pr": {
  "create_drafts": false,               // 是否创建草稿PR
  "branch_prefix": "auto-pr/",         // 分支前缀
  "pr_title_template": "...",           // PR 标题模板
  "pr_body_template": "..."              // PR 内容模板
}
```

## 启动流程

1. **启动 Copilot API 服务**:
   ```bash
   npx copilot-api@latest start --port 4141 --rate-limit 30
   ```

2. **选择配置文件运行**:
   ```bash
   # 完整分析
   ./auto-pr.exe -config config-copilot.json -repo https://github.com/owner/repo

   # 快速检查
   ./auto-pr.exe -config config-daily.json -repo https://github.com/owner/repo -dry-run

   # 安全审计
   ./auto-pr.exe -config config-security.json -repo https://github.com/owner/repo
   ```

## 优先级说明

系统按以下顺序选择分析引擎：
1. **Copilot API** (如果启用且可用)
2. **MCP 协议** (如果可用)
3. **Claude CLI** (fallback)

这确保了在任何情况下都能正常工作。

## 故障排除

### 常见问题

1. **Copilot API 连接失败**
   ```bash
   # 检查服务是否运行
   curl http://localhost:4141/usage

   # 重启服务
   npx copilot-api@latest start --port 4141
   ```

2. **分析超时**
   ```bash
   # 增加超时时间
   # 编辑配置文件中的 timeout 值
   ```

3. **没有创建 PR**
   ```bash
   # 检查是否有可修复的问题
   # 使用 -dry-run 查看分析结果
   ./auto-pr.exe -config config-daily.json -repo https://github.com/owner/repo -dry-run
   ```

### 调试模式

```bash
# 启用详细日志
export AUTO_PR_LOG_LEVEL=debug
./auto-pr.exe -config config-daily.json -repo https://github.com/owner/repo
```

## 推荐使用流程

### 日常开发
```bash
# 1. 快速检查
./auto-pr.exe -config config-daily.json -repo https://github.com/owner/repo -dry-run

# 2. 如果发现问题，创建PR
./auto-pr.exe -config config-daily.json -repo https://github.com/owner/repo
```

### 安全审计
```bash
# 专门的安全检查
./auto-pr.exe -config config-security.json -repo https://github.com/owner/repo
```

### 代码重构
```bash
# 深度分析和重构建议
./auto-pr.exe -config config-copilot.json -repo https://github.com/owner/repo
```

这样你可以根据不同的使用场景选择最适合的配置文件！