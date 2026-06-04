# DS-Craft

> DeepSeek 优化的 AI 编程助手 | DeepSeek-optimized AI coding agent

**[English](#english)** | **[中文](#中文)**

[![Go Version](https://img.shields.io/badge/go-1.26+-blue.svg)](https://golang.org)
[![License](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)
[![Release](https://img.shields.io/github/v/release/zhangli/ds-craft)](https://github.com/zhangli/ds-craft/releases)

---

<a id="中文"></a>

## 中文

DS-Craft 是专为 DeepSeek 模型打造的终端 AI 编程助手，拥有丰富的 TUI 界面、多模式工作流、并行工具执行和智能上下文管理。

### 特性

- **丰富 TUI** — Bubble Tea 界面，支持语法高亮、流式输出、快捷键
- **5 种模式** — ask / plan / craft / yolo / sandbox，适配不同信任级别
- **并行执行** — Worker 池并发调用工具
- **反偷懒检测** — 自动捕获并重试不完整响应（TODO、空函数、占位符）
- **路径保护** — 四级守卫系统，防止访问系统文件
- **三层记忆** — 会话压缩、项目记忆、用户偏好
- **Skill 系统** — YAML 定义可复用工作流，触发匹配
- **Token 优化** — 智能截断、历史精简、用量追踪
- **Benchmark** — 测试套件 + Markdown 报告
- **跨平台** — Linux / macOS / Windows（amd64/arm64）

### 安装

**二进制下载：** [Releases](https://github.com/zhangli/ds-craft/releases)

```bash
# Linux
curl -L https://github.com/zhangli/ds-craft/releases/latest/download/ds-craft-linux-amd64 -o ds-craft
chmod +x ds-craft

# macOS (Apple Silicon)
curl -L https://github.com/zhangli/ds-craft/releases/latest/download/ds-craft-darwin-arm64 -o ds-craft
chmod +x ds-craft

# Windows (PowerShell)
Invoke-WebRequest -Uri "https://github.com/zhangli/ds-craft/releases/latest/download/ds-craft-windows-amd64.exe" -OutFile "ds-craft.exe"
```

**源码编译：**

```bash
git clone https://github.com/zhangli/ds-craft.git
cd ds-craft
make build
```

**Go Install：**

```bash
go install github.com/zhangli/ds-craft/cmd/ds-craft@latest
```

### 快速开始

```bash
# 首次运行 — 交互式配置向导
ds-craft

# 或直接设置 API Key
export DEEPSEEK_API_KEY=sk-xxx
ds-craft

# 带参数启动
ds-craft --api-key sk-xxx --model deepseek-v4-pro --mode craft
```

首次运行会引导你完成：语言选择 → API Key → Base URL → 模型选择

### 命令

| 命令 | 说明 |
|------|------|
| `/help` | 显示可用命令 |
| `/mode <名称>` | 切换模式 |
| `/model <名称>` | 切换模型 |
| `/lang zh\|en` | 设置 AI 回复语言 |
| `/theme auto\|light\|dark` | 设置主题 |
| `/sandbox commit\|discard` | 提交或丢弃沙盒更改 |

### 快捷键

| 按键 | 功能 |
|------|------|
| `Enter` | 发送消息 |
| `Shift+Tab` | 循环切换模式 |
| `Ctrl+L` | 清屏 |
| `Ctrl+C` | 取消/退出 |

### 模式

| 模式 | 工具 | 确认 | 适用场景 |
|------|------|------|----------|
| `ask` | 只读 | 无 | 提问、解释代码 |
| `plan` | 只读 | 无 | 架构设计、方案规划 |
| `craft` | 全部 | 逐个确认 | 日常开发（默认） |
| `yolo` | 全部 | 无 | 可信自动化 |
| `sandbox` | 全部 | 虚拟文件系统 | 安全实验 |

### 配置

三层配置优先级：CLI 参数 > 用户配置 > 内置默认

```yaml
# ~/.ds-craft/config.yaml
api:
  base_url: "https://api.deepseek.com"
  timeout_sec: 120

models:
  foreman: "deepseek-v4-pro"    # 推理模型
  worker: "deepseek-v4-flash"   # 工具调用快速模型

modes:
  default: "craft"

context:
  max_tokens: 1048576           # 1M 上下文窗口
  compress_threshold: 0.85

parallel:
  max_workers: 8

antilazy:
  enabled: true
  max_retries: 3

tui:
  theme: "auto"
  show_splash: true
```

### 架构

```
┌─────────────────────────────────────────────────┐
│                   TUI (Bubble Tea)              │
│  ┌─────────┐  ┌──────────┐  ┌───────────────┐  │
│  │ Splash  │  │   Chat   │  │  Status Bar   │  │
│  └─────────┘  └──────────┘  └───────────────┘  │
├─────────────────────────────────────────────────┤
│                  Agent Loop                     │
│  ┌──────────┐  ┌──────────┐  ┌──────────────┐  │
│  │  Mode    │  │ AntiLazy │  │   Memory     │  │
│  │ Registry │  │ Enforcer │  │  Compressor  │  │
│  └──────────┘  └──────────┘  └──────────────┘  │
├─────────────────────────────────────────────────┤
│              Tool Execution Layer               │
│  ┌──────────┐  ┌──────────┐  ┌──────────────┐  │
│  │  Guard   │  │  Worker  │  │    Skill     │  │
│  │ (4-level)│  │   Pool   │  │   Manager    │  │
│  └──────────┘  └──────────┘  └──────────────┘  │
├─────────────────────────────────────────────────┤
│               DeepSeek API (SSE)                │
└─────────────────────────────────────────────────┘
```

### 核心包

| 包 | 功能 |
|----|------|
| `internal/agent` | 核心循环、工具编排 |
| `internal/api` | DeepSeek API 客户端（OpenAI 兼容） |
| `internal/tui` | Bubble Tea 界面 |
| `internal/tools` | 文件操作、Shell 执行、路径守卫 |
| `internal/mode` | 模式配置 |
| `internal/antilazy` | 偷懒检测 + 重试 |
| `internal/memory` | 会话/项目/用户记忆 |
| `internal/skill` | YAML 工作流系统 |
| `internal/token` | 计数器、截断器、精简器 |
| `internal/benchmark` | 测试套件执行器 |
| `internal/version` | 构建版本信息 |

### Benchmark

```bash
# 运行默认测试
ds-craft --benchmark

# 自定义测试套件
ds-craft --bench-suite ./my-tests.yaml

# 按标签过滤
ds-craft --bench-tags coding,tool-use
```

测试套件格式：

```yaml
name: my-tests
description: 自定义测试套件
tests:
  - name: read-file
    description: 读取文件
    input: "读取 go.mod 告诉我 Go 版本"
    expected_tools: ["read_file"]
    tags: ["tool-use"]
```

### 构建

```bash
make build              # 标准构建
make build VERSION=1.0  # 注入版本号
make cross              # 交叉编译（5 平台）
make test               # 运行测试
make lint               # 代码检查
```

### CLI 参数

```
ds-craft [flags]

  --api-key string       DeepSeek API Key（或 DEEPSEEK_API_KEY 环境变量）
  --base-url string      API 地址
  --model string         模型名称
  --mode string          模式：ask|plan|craft|yolo|sandbox
  --lang string          语言：zh|en
  --fast                 跳过启动动画
  --version              显示版本
  --benchmark            运行 Benchmark
  --bench-suite string   测试套件文件
  --bench-tags string    按标签过滤
```

### 许可证

MIT License，详见 [LICENSE](LICENSE)

---

<a id="english"></a>

## English

DS-Craft is a terminal-based AI coding agent built specifically for DeepSeek models. It features a rich TUI interface, multi-mode workflows, parallel tool execution, and intelligent context management.

### Features

- **Rich TUI** — Bubble Tea interface with syntax highlighting, streaming output, and keyboard shortcuts
- **5 Agent Modes** — ask, plan, craft, yolo, sandbox for different trust levels
- **Parallel Execution** — Worker pool for concurrent tool calls
- **Anti-Lazy Detection** — Catches and retries incomplete AI responses (TODO, empty functions, placeholders)
- **Path Protection** — Four-level guard system preventing access to system files
- **Three-Layer Memory** — Session compression, project memory, user preferences
- **Skill System** — YAML-defined reusable workflows with trigger matching
- **Token Optimization** — Smart truncation, history pruning, usage tracking
- **Benchmark Framework** — Test suite runner with Markdown reports
- **Cross-Platform** — Linux, macOS, Windows (amd64/arm64)

### Installation

**Binary download:** [Releases](https://github.com/zhangli/ds-craft/releases)

```bash
# Linux
curl -L https://github.com/zhangli/ds-craft/releases/latest/download/ds-craft-linux-amd64 -o ds-craft
chmod +x ds-craft

# macOS (Apple Silicon)
curl -L https://github.com/zhangli/ds-craft/releases/latest/download/ds-craft-darwin-arm64 -o ds-craft
chmod +x ds-craft

# Windows (PowerShell)
Invoke-WebRequest -Uri "https://github.com/zhangli/ds-craft/releases/latest/download/ds-craft-windows-amd64.exe" -OutFile "ds-craft.exe"
```

**Build from source:**

```bash
git clone https://github.com/zhangli/ds-craft.git
cd ds-craft
make build
```

**Go Install:**

```bash
go install github.com/zhangli/ds-craft/cmd/ds-craft@latest
```

### Quick Start

```bash
# First run — interactive setup wizard
ds-craft

# Or set API key directly
export DEEPSEEK_API_KEY=sk-xxx
ds-craft

# With flags
ds-craft --api-key sk-xxx --model deepseek-v4-pro --mode craft
```

On first run, DS-Craft guides you through: Language → API Key → Base URL → Model

### Commands

| Command | Description |
|---------|-------------|
| `/help` | Show available commands |
| `/mode <name>` | Switch agent mode |
| `/model <name>` | Switch model |
| `/lang zh\|en` | Set AI response language |
| `/theme auto\|light\|dark` | Set TUI theme |
| `/sandbox commit\|discard` | Apply or discard sandbox changes |

### Keyboard Shortcuts

| Key | Action |
|-----|--------|
| `Enter` | Send message |
| `Shift+Tab` | Cycle agent mode |
| `Ctrl+L` | Clear screen |
| `Ctrl+C` | Cancel / exit |

### Agent Modes

| Mode | Tools | Confirmation | Use Case |
|------|-------|-------------|----------|
| `ask` | Read-only | None | Questions, explanations |
| `plan` | Read-only | None | Architecture, planning |
| `craft` | All | Per-tool | Daily coding (default) |
| `yolo` | All | None | Trusted automation |
| `sandbox` | All | Virtual FS | Safe experimentation |

### Configuration

Layered priority: CLI flags > User config > Embedded defaults

```yaml
# ~/.ds-craft/config.yaml
api:
  base_url: "https://api.deepseek.com"
  timeout_sec: 120

models:
  foreman: "deepseek-v4-pro"    # Reasoning model
  worker: "deepseek-v4-flash"   # Fast model for tools

modes:
  default: "craft"

context:
  max_tokens: 1048576           # 1M context window
  compress_threshold: 0.85

parallel:
  max_workers: 8

antilazy:
  enabled: true
  max_retries: 3

tui:
  theme: "auto"
  show_splash: true
```

### Architecture

```
┌─────────────────────────────────────────────────┐
│                   TUI (Bubble Tea)              │
│  ┌─────────┐  ┌──────────┐  ┌───────────────┐  │
│  │ Splash  │  │   Chat   │  │  Status Bar   │  │
│  └─────────┘  └──────────┘  └───────────────┘  │
├─────────────────────────────────────────────────┤
│                  Agent Loop                     │
│  ┌──────────┐  ┌──────────┐  ┌──────────────┐  │
│  │  Mode    │  │ AntiLazy │  │   Memory     │  │
│  │ Registry │  │ Enforcer │  │  Compressor  │  │
│  └──────────┘  └──────────┘  └──────────────┘  │
├─────────────────────────────────────────────────┤
│              Tool Execution Layer               │
│  ┌──────────┐  ┌──────────┐  ┌──────────────┐  │
│  │  Guard   │  │  Worker  │  │    Skill     │  │
│  │ (4-level)│  │   Pool   │  │   Manager    │  │
│  └──────────┘  └──────────┘  └──────────────┘  │
├─────────────────────────────────────────────────┤
│               DeepSeek API (SSE)                │
└─────────────────────────────────────────────────┘
```

### Key Packages

| Package | Purpose |
|---------|---------|
| `internal/agent` | Core loop, tool orchestration |
| `internal/api` | DeepSeek API client (OpenAI-compatible) |
| `internal/tui` | Bubble Tea interface |
| `internal/tools` | File ops, shell exec, path guard |
| `internal/mode` | Agent mode configurations |
| `internal/antilazy` | Lazy response detection + retry |
| `internal/memory` | Session/project/user memory |
| `internal/skill` | YAML workflow system |
| `internal/token` | Counter, truncator, pruner |
| `internal/benchmark` | Test suite runner |
| `internal/version` | Build version info |

### Benchmark

```bash
# Run default suite
ds-craft --benchmark

# Custom suite
ds-craft --bench-suite ./my-tests.yaml

# Filter by tag
ds-craft --bench-tags coding,tool-use
```

Test suite format:

```yaml
name: my-tests
description: Custom benchmark suite
tests:
  - name: read-file
    description: Read a file
    input: "Read go.mod and tell me the Go version"
    expected_tools: ["read_file"]
    tags: ["tool-use"]
```

### Build

```bash
make build              # Standard build
make build VERSION=1.0  # Inject version
make cross              # Cross-compile (5 platforms)
make test               # Run tests
make lint               # Lint code
```

### CLI Flags

```
ds-craft [flags]

  --api-key string       DeepSeek API key (or DEEPSEEK_API_KEY env)
  --base-url string      API base URL
  --model string         Model to use
  --mode string          Agent mode: ask|plan|craft|yolo|sandbox
  --lang string          Language: zh|en
  --fast                 Skip splash screen
  --version              Print version and exit
  --benchmark            Run benchmark tests
  --bench-suite string   Benchmark suite file
  --bench-tags string    Filter benchmark by tags
```

### License

MIT License. See [LICENSE](LICENSE) for details.

### Acknowledgments

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) — TUI framework
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) — Terminal styling
- [DeepSeek](https://deepseek.com) — AI model provider
