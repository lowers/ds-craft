# Bubble Tea textarea 无法输入问题排查记录

## 现象

程序启动后 TUI 界面正常显示，但键盘输入无任何反应，无法在输入框中打字。

## 排查思路（由表及里）

### 第一轮：怀疑回调闭包问题

最初怀疑 `OnSend` 闭包中引用的 `p` 变量为 nil（定义闭包时 `p` 尚未赋值）。

**验证方式：** 检查变量赋值顺序，确认 `tea.NewProgram` 在 `m.OnSend` 之前调用。

**结果：** 修复了赋值顺序，但问题依旧。说明根本原因不在回调层。

### 第二轮：怀疑事件传递问题

检查 `Update` 方法中的键盘事件分发逻辑：

```go
case tea.KeyMsg:
    switch msg.String() {
    case "esc":      // 拦截
        return m, tea.Quit
    case "ctrl+d":   // 拦截
        return m, nil
    }
    // 其余按键 → 传递给 textarea
    m.input, cmd = m.input.Update(msg)
```

逻辑正确，普通按键确实会传递到 textarea。

### 第三轮：找到根因

用 `go doc` 查看 textarea 源码：

```bash
go doc github.com/charmbracelet/bubbles/textarea New
go doc github.com/charmbracelet/bubbles/textarea Model.Focus
```

查看 `New()` 函数源码：

```go
// bubbles/textarea/textarea.go
func New() Model {
    // ...
    m := Model{
        style: &blurredStyle,  // ← 默认使用 blurredStyle
        focus: false,           // ← 默认未聚焦！
        // ...
    }
    return m
}
```

**根因：** `textarea.New()` 默认创建的是**未聚焦**状态（`focus: false`），未聚焦的 textarea 不接受任何键盘输入。必须调用 `Focus()` 方法启用。

## 修复

```go
ta := textarea.New()
ta.Focus()  // ← 加这一行
```

## 经验总结

| 步骤 | 方法 | 工具 |
|------|------|------|
| 1. 先确认现象 | "无法输入"是不响应按键，还是输入了但看不到 | 用户反馈 |
| 2. 检查事件链 | 键盘事件是否被拦截、是否传递到了目标组件 | 代码走读 |
| 3. 查组件默认状态 | 第三方组件的 `New()` 是否需要额外初始化 | `go doc` + 源码 |
| 4. 最小复现 | 剥离业务逻辑，用最简代码验证组件行为 | 独立 main.go |

**关键教训：** 第三方 UI 组件的 `New()` 不一定是"开箱即用"的。对于有状态的组件（如 textarea 的焦点状态），要查阅文档确认是否需要额外初始化。`go doc` 和直接阅读 `$GOMODCACHE` 下的源码是最有效的排查手段。

---

## 附录：strings.Builder 值拷贝 panic

### 现象

修复 textarea focus 后，程序能输入了，但发送消息时 panic：

```
strings: illegal use of non-zero Builder copied by value
```

### 根因

`Model` 结构体包含 `strings.Builder` 字段。Bubble Tea 的 `Update` 方法如果用**值接收器** `(m Model)`，Go 会拷贝整个 Model。`strings.Builder` 内部维护了指向字节切片的指针和脏标记，**一旦写入过数据就不能被值拷贝**（`copyCheck` 会主动 panic）。

### 修复

将 `Init`/`Update`/`View` 全部改为**指针接收器** `(m *Model)`。

### 经验

| 要点 | 说明 |
|------|------|
| `strings.Builder` 不可值拷贝 | 包含内部指针状态，Go 的 `copyCheck` 机制会主动 panic |
| Bubble Tea 需要指针接收器 | 当 Model 含有 Builder/Buffer 等不可拷贝字段时，必须用 `*Model` |
| 检测方式 | `go vet` 和 `-race` 不一定能捕获，需要运行时触发（发送消息时） |
