# Go File Search Tool

一个使用 Go 语言编写的命令行文件内容搜索工具，支持并发快速检索目录中的文件内容。

## 功能特性

- **关键字搜索**: 在指定目录中搜索包含关键词的文件行
- **文件扩展名过滤**: 支持多扩展名逗号分隔过滤（如 `.go,.txt`）
- **并发搜索**: 基于 worker pool 模式，支持高并发文件检索
- **结果统计**: 显示匹配行数、搜索耗时等信息

## 使用方法

```bash
go run main.go -dir <目录路径> -keyword <关键词> [-ext <扩展名>] [-concurrency <并发数>]
```

### 参数说明

| 参数 | 必填 | 默认值 | 说明 |
|------|------|--------|------|
| `-dir` | 否 | `.` | 要搜索的目录路径 |
| `-keyword` | 是 | - | 要搜索的关键词 |
| `-ext` | 否 | 空 | 文件扩展名过滤，多个用逗号分隔，如 `.go,.txt` |
| `-concurrency` | 否 | CPU 核数 | 并发 worker 数量 |

### 示例

```bash
# 搜索当前目录下所有 .go 文件中的 "func" 关键字
go run main.go -dir . -keyword "func" -ext ".go"

# 搜索 src 目录下所有 .go 和 .md 文件
go run main.go -dir ./src -keyword "TODO" -ext ".go,.md"

# 指定并发数为 4
go run main.go -dir /path/to/project -keyword "error" -concurrency 4
```

## 输出示例

```
/path/to/file.go:10  func main() {
/path/to/file.go:25  func init() {
共搜索了： 15 个文件
匹配行数： 2
搜索耗时： 125 毫秒
```

## 技术实现

- **并发模型**: Worker Pool 模式，使用 `sync.WaitGroup` 管理 goroutine
- **任务调度**: 带缓冲的 channel 实现任务分发与结果收集
- **目录遍历**: 使用 `filepath.WalkDir` 递归遍历目录
- **文件读取**: 使用 `bufio.Scanner` 按行读取并匹配

## 项目结构

```
go-file-search-tool/
├── main.go          # 主程序入口
├── go.mod           # Go 模块定义
└── README.md        # 项目文档
```

## 构建

```bash
go build -o file-search main.go
```

构建后可执行文件直接运行，无需 Go 环境。

## 性能

- 默认并发数等于 CPU 核数
- 每个 worker 从 jobs channel 消费任务
- 结果通过带缓冲的 channel 收集，避免阻塞