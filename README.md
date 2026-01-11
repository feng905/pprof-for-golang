# Go pprof 测试程序

这是一个用于测试和学习 Go pprof 性能分析工具的示例程序。程序包含多种性能测试场景，可以用来演示 pprof 的各种功能。

## 测试场景

### 1. CPU 密集型任务

- 每 5 秒计算 100000 以内的素数
- 用于测试 CPU profiling

### 2. 内存分配任务

- 每 3 秒分配约 10MB 内存
- 用于测试 heap profiling 和内存泄漏

### 3. Goroutine 泄漏

- 创建 20 个永不退出的 goroutine
- 用于测试 goroutine profiling

### 4. 锁竞争/阻塞

- 多个 goroutine 竞争同一个锁
- 用于测试 mutex contention 和 blocking profiling

### 5. Channel 操作

- 生产者-消费者模式
- 用于测试 channel 相关的性能问题

### 6. HTTP 模拟服务 (端口 8080)

- `/api/calculate` - CPU 密集型接口
- `/api/process` - 内存分配接口
- `/api/data` - 慢查询接口 (500ms 延迟)
- `/health` - 健康检查

## 启动程序

```bash
go run main.go
```

启动后会看到：

```
2025/01/10 10:00:00 pprof server started on :6060
2025/01/10 10:00:00 HTTP server started on :8080
```

## Web 界面访问

直接在浏览器中访问 pprof 的 Web UI：

```bash
# 查看 pprof 首页
open http://localhost:6060/debug/pprof/

# 查看 goroutine 信息
open http://localhost:6060/debug/pprof/goroutine?debug=2

# 查看内存堆信息
open http://localhost:6060/debug/pprof/heap?debug=2

# 查看线程创建信息
open http://localhost:6060/debug/pprof/threadcreate?debug=2
```

## 命令行分析

### 1. CPU 性能分析

采集 30 秒的 CPU 数据：

```bash
go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30
```

在 pprof 交互界面中常用命令：

```bash
# 查看top消耗
(pprof) top

# 按函数名查看
(pprof) top -lineno

# 查看函数调用图
(pprof) list findPrimes

# 生成图形报告（需要安装graphviz）
(pprof) web

# 生成PDF报告
(pprof) pdf

# 退出
(pprof) quit
```

### 2. 内存分析

```bash
# 当前内存堆
go tool pprof http://localhost:6060/debug/pprof/heap

# 查看内存分配情况
go tool pprof http://localhost:6060/debug/pprof/heap?debug=1

# 交互界面中
(pprof) top
(pprof) list allocateMemory
```

### 3. Goroutine 分析

```bash
go tool pprof http://localhost:6060/debug/pprof/goroutine

# 交互界面中
(pprof) top
(pprof) traces          # 查看所有goroutine的堆栈跟踪
```

### 4. 锁竞争分析

```bash
go tool pprof http://localhost:6060/debug/pprof/mutex

# 交互界面中
(pprof) top
(pprof) list runBlockingTask
```

### 5. 阻塞分析

```bash
go tool pprof http://localhost:6060/debug/pprof/block

# 交互界面中
(pprof) top
```

## 发送 HTTP 请求测试

```bash
# 触发CPU密集计算
curl http://localhost:8080/api/calculate

# 触发内存分配
curl http://localhost:8080/api/process

# 触发慢查询
curl http://localhost:8080/api/data

# 健康检查
curl http://localhost:8080/health
```

## 常用 pprof 命令

### 基础命令

```bash
# 查看帮助
(pprof) help

# 查看top消耗（默认显示前10行）
(pprof) top
(pprof) top20     # 显示前20行
(pprof) top -cum  # 按累积值排序

# 查看函数详情
(pprof) list 函数名
(pprof) list findPrimes

# 查看调用关系
(pprof) web           # 生成调用图（SVG）
(pprof) web list      # 查看包含源码的调用图
(pprof) pdf           # 生成PDF
(pprof) png           # 生成PNG图片

# 查找函数
(pprof) less 函数名
(pprof) less findPrimes

# 查看所有样本
(pprof) sample_index

# 比较两个profile
(pprof) baseline
(pprof) diff <baseline_profile>
```

## pprof 端点说明

| 端点                        | 说明                               |
| --------------------------- | ---------------------------------- |
| `/debug/pprof/`             | pprof 首页，列出所有可用端点       |
| `/debug/pprof/profile`      | CPU profile，需要指定 seconds 参数 |
| `/debug/pprof/heap`         | 内存堆 profile                     |
| `/debug/pprof/goroutine`    | goroutine profile                  |
| `/debug/pprof/block`        | 阻塞 profile                       |
| `/debug/pprof/mutex`        | 锁竞争 profile                     |
| `/debug/pprof/threadcreate` | 线程创建 profile                   |
| `/debug/pprof/allocs`       | 内存分配 profile                   |
| `/debug/pprof/trace`        | 执行跟踪，可用于生成 trace.html    |

## 可视化工具

### 安装 graphviz（用于生成图形）

```bash
# macOS
brew install graphviz

# Ubuntu/Debian
apt-get install graphviz

# CentOS/RHEL
yum install graphviz
```

### 使用 go tool pprof 的可视化功能

```bash
# 在浏览器中直接查看
go tool pprof -http=:8081 http://localhost:6060/debug/pprof/profile?seconds=30
```

然后在浏览器访问 `http://localhost:8081`

## 性能优化建议

通过本程序学习后，你可以：

1. **识别热点函数**：使用 `top` 命令找到消耗 CPU 最多的函数
2. **发现内存泄漏**：使用 `heap` profile 查看内存分配情况
3. **检测 goroutine 泄漏**：使用 `goroutine` profile 查看 goroutine 数量和堆栈
4. **分析锁竞争**：使用 `mutex` profile 找出竞争激烈的锁
5. **优化阻塞操作**：使用 `block` profile 识别阻塞点

## 注意事项

1. 程序会持续运行，按 `Ctrl+C` 停止
2. goroutine 泄漏任务会创建约 20 个永不退出的 goroutine
3. 内存分配任务会保留部分内存不释放
4. 建议在测试环境运行，避免在生产环境使用
5. 生成图形需要安装 graphviz

## 参考资源

- [Go pprof 官方文档](https://golang.org/pkg/net/http/pprof/)
- [Profiling Go Programs](https://go.dev/blog/pprof)
- [Go Tool Pprof Guide](https://github.com/google/pprof/blob/main/doc/README.md)
