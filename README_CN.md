# Auto-PR

使用 Claude Code 分析的自动化拉取请求创建工具。该工具自动分析 GitHub 仓库的潜在优化、错误、安全漏洞和代码改进，然后创建包含建议修复的草稿拉取请求。

## 功能特性

- **全面分析**：检测性能问题、安全漏洞、代码样式改进、依赖项更新等
- **多语言支持**：分析任何编程语言编写的仓库
- **自动化 PR 创建**：创建带有详细描述和代码更改的草稿拉取请求
- **可配置范围**：专注于特定类型的问题（安全、性能、代码质量等）
- **GitHub 集成**：与 GitHub 仓库和 API 无缝协作
- **Claude Code 集成**：利用 Claude Code 强大的分析能力
- **试运行模式**：预览将要创建的 PR，而无需实际创建它们

## 安装

### 先决条件

1. **Go**：Go 1.19 或更高版本
2. **Claude Code**：已安装并配置 Claude Code CLI 工具
3. **Git**：Git 命令行工具
4. **GitHub 令牌**：具有仓库访问权限的个人访问令牌

### 安装 Claude Code

遵循官方 Claude Code 安装指南：https://docs.claude.com/claude-code/installation

### 构建 Auto-PR

```bash
git clone https://github.com/yourusername/auto-pr.git
cd auto-pr
go mod tidy
go build -o auto-pr main.go
```

## 配置

### 环境变量

| 变量 | 描述 | 必需 |
|------|------|------|
| `GITHUB_TOKEN` | GitHub 个人访问令牌 | 是 |
| `AUTO_PR_LOG_LEVEL` | 日志级别（debug、info、warn、error） | 否 |
| `AUTO_PR_TEMP_DIR` | 克隆的临时目录 | 否 |

### 配置文件

创建配置文件（可选）：

```json
{
  "github": {
    "token": "your-github-token",
    "base_url": "https://api.github.com",
    "timeout": 30000
  },
  "claude": {
    "analysis_prompt": "请分析此仓库的潜在优化...",
    "output_format": "json",
    "timeout": 60000
  },
  "analysis": {
    "scope": "comprehensive",
    "max_files": 100,
    "exclude_patterns": [
      "*.log",
      "*.tmp",
      "node_modules/*",
      ".git/*",
      "vendor/*"
    ]
  },
  "pr": {
    "create_drafts": true,
    "branch_prefix": "auto-pr/",
    "pr_title_template": "Auto-PR: {{.Category}} - {{.Title}}",
    "pr_body_template": "## 摘要\n\n{{.Description}}..."
  },
  "general": {
    "log_level": "info",
    "temp_dir": "/tmp/auto-pr",
    "cleanup_temp": true
  }
}
```

## 使用方法

### 基本使用

```bash
# 分析仓库并创建草稿 PR
./auto-pr -repo https://github.com/owner/repo

# 使用 owner/repo 格式
./auto-pr -repo owner/repo
```

### 分析范围

```bash
# 全面分析（默认）
./auto-pr -repo owner/repo -scope comprehensive

# 专注于安全分析
./auto-pr -repo owner/repo -scope security

# 专注于性能分析
./auto-pr -repo owner/repo -scope performance

# 代码质量分析
./auto-pr -repo owner/repo -scope code_quality

# 依赖项分析
./auto-pr -repo owner/repo -scope dependencies
```

### 试运行模式

预览将要创建的 PR，而无需实际创建它们：

```bash
./auto-pr -repo owner/repo -dry-run
```

### 其他选项

```bash
# 创建常规（非草稿）PR
./auto-pr -repo owner/repo -draft=false

# 使用自定义配置文件
./auto-pr -repo owner/repo -config ./my-config.json

# 启用详细日志记录
./auto-pr -repo owner/repo -verbose

# 显示版本
./auto-pr -version
```

## 命令行选项

| 选项 | 描述 | 默认值 |
|------|------|--------|
| `-repo` | GitHub 仓库 URL 或 owner/repo | 必需 |
| `-config` | 配置文件路径 | |
| `-scope` | 分析范围 | `comprehensive` |
| `-dry-run` | 运行分析而不创建 PR | `false` |
| `-draft` | 创建草稿 PR | `true` |
| `-verbose` | 启用详细日志记录 | `false` |
| `-version` | 显示版本信息 | |

## 分析类别

该工具可以检测并为以下类型的问题创建 PR：

### 安全
- 安全漏洞
- 不安全的编码实践
- 依赖项安全问题
- 身份验证/授权问题

### 性能
- 性能瓶颈
- 低效算法
- 内存泄漏
- 数据库优化机会

### 代码质量
- 代码样式违规
- 最佳实践偏差
- 代码重复
- 可维护性问题

### 依赖项
- 过时的依赖项
- 安全更新
- 版本冲突
- 未使用的依赖项

### 文档
- 缺失或过时的文档
- API 文档问题
- README 改进

### 架构
- 设计模式违规
- 架构改进
- 代码组织问题

## 输出示例

### 分析摘要
```
============================================================
分析摘要
============================================================
仓库：owner/repo
持续时间：2分45秒

发现的问题：
  总计：15
  严重：2
  高优先级：5
  中优先级：6
  低优先级：2

受影响文件：8
推荐的 PR：4

类别：
  安全：2
  性能：3
  代码质量：7
  文档：3

详细结果：
  1. 安全 - SQL 注入漏洞（优先级：严重，问题：2，文件：1）
  2. 性能 - 低效数据库查询（优先级：高，问题：1，文件：1）
  3. 代码质量 - 函数过于复杂（优先级：中，问题：4，文件：3）
  4. 文档 - 缺失 API 文档（优先级：低，问题：1，文件：2）
```

### 最终摘要
```
============================================================
最终摘要
============================================================
仓库：owner/repo
总持续时间：3分15秒（分析：2分45秒，PR 创建：30秒）

PR 创建结果：
  总尝试次数：4
  成功：3
  失败：1
  跳过：0

创建的 PR：
  • https://github.com/owner/repo/pull/123
    Auto-PR: 安全 - SQL 注入漏洞
  • https://github.com/owner/repo/pull/124
    Auto-PR: 性能 - 低效数据库查询
  • https://github.com/owner/repo/pull/125
    Auto-PR: 代码质量 - 函数过于复杂

失败的 PR：
  • 文档 - 缺失 API 文档：创建拉取请求失败：验证失败
```

## 工作原理

1. **仓库克隆**：工具将目标仓库克隆到临时目录
2. **Claude Code 分析**：使用 Claude Code 分析代码库的问题和改进
3. **结果处理**：根据配置处理 Claude 的分析结果并进行过滤
4. **PR 创建**：创建带有详细描述和代码更改的草稿拉取请求
5. **清理**：删除临时文件和克隆的仓库

## GitHub 令牌设置

1. 转到 GitHub 设置 → 开发者设置 → 个人访问令牌
2. 生成具有以下范围的新令牌：
   - `repo`（完全控制私有仓库）
   - `workflow`（更新 GitHub Action 工作流）
3. 将令牌设置为环境变量：
   ```bash
   export GITHUB_TOKEN=your_token_here
   ```

## 限制

- 需要安装并配置 Claude Code CLI
- 分析质量取决于 Claude Code 的能力
- 大型仓库可能需要更长时间分析
- 一些复杂的重构可能需要人工审查
- 大量 API 调用可能会出现速率限制

## 贡献

1. Fork 仓库
2. 创建功能分支
3. 进行更改
4. 如果适用，添加测试
5. 提交拉取请求

## 许可证

本项目根据 MIT 许可证授权 - 详情请参阅 LICENSE 文件。

## 支持

- 为错误报告或功能请求创建 issue
- 查看文档了解常见问题
- 查看日志以获取故障排除信息

## 更新日志

### v1.0.0
- 初始发布
- 基本仓库分析和 PR 创建
- 支持多种分析范围
- 配置文件支持
- 试运行模式
- 全面的日志记录