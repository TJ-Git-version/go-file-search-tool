package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

//TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>

type FlagParam struct {
	// 要搜索的文件目录
	Dir string
	// 搜索关键词（必填）
	Keyword string
	// 文件扩展名过滤，如 .go, .txt
	Ext string
	// 并发数量
	Concurrency int
}

type Match struct {
	File    string
	LineNum int
	Text    string
}

// 解析命令行参数
func parseParam() (*FlagParam, error) {
	param := new(FlagParam)
	flag.StringVar(&param.Dir, "dir", ".", "要搜索的目录")
	flag.StringVar(&param.Keyword, "keyword", "", "要搜索的关键词（必填）")
	flag.StringVar(&param.Ext, "ext", "", "文件扩展名过滤，如：.go,.txt")
	flag.IntVar(&param.Concurrency, "concurrency", runtime.NumCPU(), "并发数量")
	flag.Parse()
	if param.Keyword == "" {
		return nil, errors.New("请指定 -keyword")
	}
	if param.Concurrency <= 0 {
		param.Concurrency = 1
	}
	if param.Concurrency > runtime.NumCPU() {
		param.Concurrency = runtime.NumCPU()
	}
	return param, nil
}

// 遍历目录，收集待搜索的文件列表
func walkDirs(dir string, ext string) []string {
	var files []string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			fmt.Fprintf(os.Stderr, "警告：无法访问 %s - %v\n", path, err)
			// 跳过该条目，继续遍历
			return nil
		}
		if d.IsDir() {
			return nil // 遍历子目录
		}
		if ext != "" {
			exts := strings.Split(ext, ",")
			matched := false
			for _, ext := range exts {
				if ext != "" {
					// 如果用户输入的扩展名没有以 . 开头，则添加 . 前缀
					if !strings.HasPrefix(ext, ".") {
						ext = "." + ext
					}
					if strings.HasSuffix(path, ext) {
						matched = true
						break
					}
				}
			}
			if !matched {
				return nil
			}
		}
		files = append(files, path)
		return nil
	})
	if err != nil {
		return nil
	}
	return files
}

// 收集结果并打印
func matchResult(param FlagParam, files []string) {
	// 创建工作池
	jobs := make(chan string, len(files))
	results := make(chan Match, 100)
	// 创建多个同步线程组
	var workerWg sync.WaitGroup
	for i := 0; i < param.Concurrency; i++ {
		workerWg.Add(1)
		go worker(jobs, results, param.Keyword, &workerWg)
	}
	// 发送任务
	for _, file := range files {
		jobs <- file
	}
	close(jobs)
	// 等待所有worker完成，然后关闭结果通道
	go func() {
		workerWg.Wait()
		close(results)
	}()

	// 收集并打印
	var resultCount int
	for result := range results {
		resultCount++
		fmt.Printf("%s:%d  %s\n", result.File, result.LineNum, result.Text)
	}
	fmt.Println("共搜索了：", len(files), "个文件")
	fmt.Println("匹配行数：", resultCount)
}

func worker(jobs chan string, results chan Match, keyword string, wg *sync.WaitGroup) {
	defer wg.Done()
	for filePath := range jobs {
		// 注意这里的 wg 是 nil 或者用另一个 WaitGroup
		searchFile(filePath, keyword, results)
	}
}

func searchFile(filePath string, keyword string, results chan Match) {
	file, err := os.Open(filePath)
	if err != nil {
		return
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	lineNum := 0
	for scanner.Scan() {
		if err := scanner.Err(); err != nil {
			fmt.Fprintf(os.Stderr, "读取文件 %s 时出错: %v\\n", filePath, err)
		}
		lineNum++
		line := scanner.Text()
		if strings.Contains(line, keyword) {
			results <- Match{
				File:    filePath,
				LineNum: lineNum,
				Text:    strings.TrimSpace(line),
			}
		}
	}
}

func main() {
	var startTime = time.Now().UnixMilli()
	param, err := parseParam()
	if err != nil {
		fmt.Println(err)
		return
	}
	files := walkDirs(param.Dir, param.Ext)
	if len(files) == 0 {
		fmt.Println("未找到任何可搜索的文件")
		return
	}
	matchResult(*param, files)
	var endTime = time.Now().UnixMilli()
	fmt.Println("搜索耗时：", endTime-startTime, "毫秒")
}
