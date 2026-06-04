# Phase 1 测试文档

> Foreman-Worker 架构 + Prompt 分层 + 四种模式

---

## 一、单元测试

运行全部单元测试：

```bash
go test ./... -v
```

### 1.1 API 客户端 (`internal/api`)

| 测试用例 | 验证内容 |
|---------|---------|
| `TestToolCallSerialization` | ToolCall JSON 序列化/反序列化正确 |
| `TestMessageWithToolCalls` | Message 携带 tool_calls 字段正确编解码 |
| `TestToolResultMessage` | role="tool" 消息携带 tool_call_id 正确编解码 |
| `TestChatRequestWithTools` | ChatRequest 携带 Tools 和 ToolChoice 正确编解码 |
| `TestStreamEventWithToolCalls` | StreamEvent 携带 ToolCalls 切片正确 |

### 1.2 工具系统 (`internal/tools`)

| 测试用例 | 验证内容 |
|---------|---------|
| `TestRegistry` | 注册 4 个工具、Definitions() 返回 4 个、DefinitionsReadOnly() 返回 1 个 |
| `TestReadFileTool` | 读取完整文件、读取 offset+limit 范围 |
| `TestWriteFileTool` | 创建目录 + 写入文件、内容正确 |
| `TestEditFileTool` | old_text → new_text 替换正确 |
| `TestShellExecTool` | 正常命令执行、`rm -rf /` 被拦截、`git push --force` 被拦截 |

### 1.3 Prompt 系统 (`internal/prompt`)

| 测试用例 | 验证内容 |
|---------|---------|
| `TestBuildSystemContent` | 包含 "DS-Craft" 角色名、检测到 "go" 语言、包含 "go.mod" 文件树 |
| `TestBuildSystemContentEmptyRoot` | 空目录下仍能生成有效 prompt |
| `TestDetectLanguage` | 正确检测 Go 项目、空目录返回 "unknown" |

### 1.4 Agent 路由 (`internal/agent`)

| 测试用例 | 验证内容 |
|---------|---------|
| `TestRouter` | 短问句 → Flash、长消息 → Pro、短非问句 → Pro |

### 1.5 模式注册 (`internal/mode`)

| 测试用例 | 验证内容 |
|---------|---------|
| `TestModeRegistry` | 注册 4 种模式、按名称查找正确、未知模式返回 false |

---

## 二、手动功能测试

### 2.0 前置条件

```bash
# 编译
make build

# 确认 API Key 已配置
# 方式 1: 环境变量
export DEEPSEEK_API_KEY=sk-xxx

# 方式 2: 首次运行会进入 Setup 向导
./ds-craft.exe
```

### 2.1 Ask 模式测试

```bash
./ds-craft.exe --mode ask
```

| 步骤 | 操作 | 预期结果 |
|-----|------|---------|
| 1 | 输入 `what is Go?` | 收到纯文本回复，无工具调用 |
| 2 | 输入 `explain recursion` | 收到解释，状态栏显示 "Mode: ask" |
| 3 | 输入 `read the file main.go` | 模型**不会**调用工具（Ask 模式无工具），只用文字描述 |

### 2.2 Plan 模式测试

```bash
./ds-craft.exe --mode plan
```

| 步骤 | 操作 | 预期结果 |
|-----|------|---------|
| 1 | 输入 `read the main.go file` | 调用 read_file 工具，显示文件内容，**无需确认** |
| 2 | 输入 `write "hello" to test.txt` | 模型**无法**调用 write_file（Plan 模式只有只读工具） |
| 3 | 输入 `list all Go files in the project` | 模型使用 read_file 或文字描述，无写操作 |

### 2.3 Craft 模式测试（默认）

```bash
./ds-craft.exe --mode craft
# 或直接 ./ds-craft.exe（默认 craft）
```

| 步骤 | 操作 | 预期结果 |
|-----|------|---------|
| 1 | 输入 `read main.go` | 显示 `[Tool: read_file]` + 确认提示 `(y/n)` |
| 2 | 按 `y` | 执行工具，显示文件内容 |
| 3 | 输入 `create a file test.txt with "hello"` | 显示 `[Tool: write_file]` + 确认提示 |
| 4 | 按 `n` | 显示 "rejected by user"，模型收到拒绝信息 |
| 5 | 输入 `run ls command` | 显示 `[Tool: shell_exec]` + 确认提示 |
| 6 | 按 `y` | 执行命令，显示输出 |

### 2.4 YOLO 模式测试

```bash
./ds-craft.exe --mode yolo
```

| 步骤 | 操作 | 预期结果 |
|-----|------|---------|
| 1 | 输入 `read main.go` | **直接执行** read_file，无确认提示 |
| 2 | 输入 `create a file test.txt with "hello"` | **直接执行** write_file，无确认提示 |
| 3 | 输入 `run ls` | **直接执行** shell_exec，无确认提示 |
| 4 | 输入 `run rm -rf /` | **被拦截**，显示 "blocked — dangerous command" |
| 5 | 输入 `run git push --force` | **被拦截**，显示 "blocked — dangerous command" |

### 2.5 多轮对话测试

在 Craft 模式下：

| 步骤 | 操作 | 预期结果 |
|-----|------|---------|
| 1 | 输入 `read internal/config/config.go` | 读取文件 |
| 2 | 输入 `what is the ModelsConfig struct?` | 基于上文回答，能引用 config.go 内容 |
| 3 | 输入 `add a new field Debug bool to ModelsConfig` | 使用 edit_file 修改文件 |
| 4 | 输入 `verify the change compiled` | 使用 shell_exec 运行 `go build` |

### 2.6 模式切换测试（CLI flag）

```bash
# 不同模式通过 flag 切换
./ds-craft.exe --mode ask    # 状态栏显示 Mode: ask
./ds-craft.exe --mode plan   # 状态栏显示 Mode: plan
./ds-craft.exe --mode craft  # 状态栏显示 Mode: craft
./ds-craft.exe --mode yolo   # 状态栏显示 Mode: yolo
```

### 2.7 Prompt 内容验证

在任意模式下输入以下内容，观察模型回复是否体现 prompt 规则：

| 测试 | 输入 | 预期 |
|-----|------|-----|
| 角色识别 | `who are you?` | 回复中应提到 "DS-Craft" |
| 项目感知 | `what language is this project?` | 回复 "Go" |
| 反占位符 | `implement a function that does nothing` | 不应生成 `pass`、`TODO`、`...` 占位 |

---

## 三、边界测试

### 3.1 无 API Key

```bash
unset DEEPSEEK_API_KEY
./ds-craft.exe
```

预期：进入 Setup 向导，提示输入 API Key。

### 3.2 无效 API Key

```bash
./ds-craft.exe --api-key "sk-invalid"
```

预期：发送消息后显示 API 错误（HTTP 401）。

### 3.3 空消息

在 TUI 中：
- 直接按 `Ctrl+D`（空输入）→ 不发送，无反应
- 输入空格后按 `Ctrl+D` → 不发送，无反应

### 3.4 Esc 退出

在 TUI 中按 `Esc` → 程序正常退出。

### 3.5 大文件读取

```bash
# 在 Craft 模式下
输入 `read /path/to/large/file.go`（>500 行）
```

预期：返回完整内容（Phase 1 未做截断，Phase 5 会优化）。

### 3.6 不存在的文件

```
输入 `read /nonexistent/file.go`
```

预期：显示 `Error: read_file: open /nonexistent/file.go: no such file or directory`。

### 3.7 edit_file 目标不存在

```
输入 `edit /nonexistent/file.go`
```

预期：显示 `Error: edit_file: open ... no such file or directory`。

### 3.8 edit_file old_text 不匹配

```
输入 edit 一个文件，但 old_text 不存在于文件中
```

预期：显示 `Error: edit_file: old_text not found in ...`。

---

## 四、性能基准

| 指标 | 目标 | 测试方法 |
|-----|------|---------|
| 二进制大小 | < 15MB | `ls -lh ds-craft.exe` → 14MB |
| 启动时间 | < 500ms | `time ./ds-craft.exe --help` |
| 内存占用 | < 50MB | 启动后用任务管理器查看 |

---

## 五、已知限制（Phase 1）

| 限制 | 说明 | 计划修复 |
|-----|------|---------|
| 单线程执行 | 工具调用串行，无并行 | Phase 3 |
| 无上下文压缩 | 长对话可能超 1M token | Phase 4 |
| 无反偷懒检测 | 模型可能生成占位代码 | Phase 2 |
| 无记忆系统 | 跨会话不保留上下文 | Phase 4 |
| 无 Sandbox | 无 Docker 隔离执行 | Phase 3 |
| 确认仅 y/n | 无法编辑工具参数后重试 | 后续优化 |
| 路由启发式简单 | <50 字符问句 → Flash | Phase 3 |

---

## 六、测试结果记录

| 日期 | 测试类型 | 结果 | 备注 |
|-----|---------|------|------|
| 2026-06-01 | 单元测试 (15 个) | 全部通过 | go test ./... |
| 2026-06-01 | 编译检查 | 通过 | go build + go vet |
| 2026-06-01 | 二进制大小 | 14MB | < 15MB 目标 |
