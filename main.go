package main

import (
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	_ "net/http/pprof"
	"runtime"
	"sync"
	"time"
)

func main() {
	// 启动 pprof 服务
	go func() {
		log.Println("pprof server started on :6060")
		http.ListenAndServe("localhost:6060", nil)
	}()

	// 启动各种测试场景
	go runCPUBoundTask()
	go runMemoryAllocationTask()
	go runGoroutineLeakTask()
	go runBlockingTask()
	go runChannelOperation()

	// 启动 HTTP 模拟服务
	setupHTTPServer()

	// 保持主程序运行
	select {}
}

// CPU密集型任务 - 计算素数
func runCPUBoundTask() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		go func() {
			findPrimes(100000)
		}()
	}
}

func findPrimes(n int) []int {
	primes := []int{}
	for i := 2; i <= n; i++ {
		if isPrime(i) {
			primes = append(primes, i)
		}
	}
	return primes
}

func isPrime(n int) bool {
	if n < 2 {
		return false
	}
	for i := 2; i <= int(math.Sqrt(float64(n))); i++ {
		if n%i == 0 {
			return false
		}
	}
	return true
}

// 内存分配任务 - 模拟大量内存分配和释放
func runMemoryAllocationTask() {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		go allocateMemory()
	}
}

func allocateMemory() {
	// 分配大量内存
	data := make([][]byte, 0, 1000)
	for i := 0; i < 1000; i++ {
		// 每个 10KB
		chunk := make([]byte, 10*1024)
		// 填充一些数据
		for j := range chunk {
			chunk[j] = byte(j % 256)
		}
		data = append(data, chunk)
	}

	// 模拟使用这些数据
	sum := 0
	for _, chunk := range data {
		sum += int(chunk[0])
	}
	_ = sum

	// 保留一些引用，不释放所有内存
	if len(data) > 100 {
		data = data[:100]
	}
	runtime.GC() // 手动触发 GC
}

// Goroutine 泄漏任务 - 模拟 goroutine 泄漏
func runGoroutineLeakTask() {
	counter := 0
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		counter++
		if counter <= 20 { // 限制泄漏数量
			go leakingGoroutine(counter)
		}
	}
}

func leakingGoroutine(id int) {
	// 模拟一个永不退出的 goroutine
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		// 持续运行，永不退出
		time.Sleep(100 * time.Millisecond)
	}
	fmt.Printf("Goroutine %d is running\n", id)
}

// 阻塞任务 - 模拟锁竞争和阻塞
func runBlockingTask() {
	var mu sync.Mutex
	var wg sync.WaitGroup

	ticker := time.NewTicker(4 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		// 启动多个 goroutine 竞争同一个锁
		for i := 0; i < 10; i++ {
			wg.Add(1)
			go func(id int) {
				defer wg.Done()

				mu.Lock()
				// 持有锁一段时间
				time.Sleep(500 * time.Millisecond)
				mu.Unlock()

				// 模拟一些计算
				sum := 0
				for j := 0; j < 1000; j++ {
					sum += j
				}
				_ = sum
			}(i)
		}
		wg.Wait()
	}
}

// Channel 操作 - 模拟 channel 阻塞
func runChannelOperation() {
	ticker := time.NewTicker(6 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		go channelProducer()
		go channelConsumer()
	}
}

func channelProducer() {
	ch := make(chan int, 10)
	defer close(ch)

	// 生产者
	go func() {
		for i := 0; i < 100; i++ {
			ch <- i
			time.Sleep(10 * time.Millisecond)
		}
	}()

	// 消费者
	for i := range ch {
		_ = i
	}
}

func channelConsumer() {
	ch := make(chan string, 5)
	defer close(ch)

	// 模拟多个消费者
	for i := 0; i < 3; i++ {
		go func(id int) {
			for msg := range ch {
				fmt.Printf("Consumer %d received: %s\n", id, msg)
				time.Sleep(100 * time.Millisecond)
			}
		}(i)
	}

	// 发送一些消息
	for i := 0; i < 20; i++ {
		ch <- fmt.Sprintf("Message %d", i)
	}
}

// 设置 HTTP 模拟服务
func setupHTTPServer() {
	http.HandleFunc("/api/calculate", calculateHandler)
	http.HandleFunc("/api/process", processHandler)
	http.HandleFunc("/api/data", dataHandler)
	http.HandleFunc("/health", healthHandler)

	go func() {
		log.Println("HTTP server started on :8080")
		if err := http.ListenAndServe(":8080", nil); err != nil {
			log.Fatal(err)
		}
	}()
}

// 计算密集型 handler
func calculateHandler(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	result := 0

	// 模拟复杂计算
	for i := 0; i < 1000000; i++ {
		result += i * i
	}

	duration := time.Since(start)
	fmt.Fprintf(w, `{"result": %d, "duration_ms": %d}`, result, duration.Milliseconds())
}

// 处理型 handler - 模拟内存分配
func processHandler(w http.ResponseWriter, r *http.Request) {
	// 模拟处理数据时的内存分配
	data := make([]byte, 1024*1024) // 1MB
	for i := range data {
		data[i] = byte(i % 256)
	}

	// 模拟一些处理
	processed := 0
	for _, b := range data {
		processed += int(b)
	}

	// 返回结果
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"processed_bytes": %d, "checksum": %d}`, len(data), processed%10000)
}

// 数据 handler - 模拟慢查询
func dataHandler(w http.ResponseWriter, r *http.Request) {
	// 模拟数据库查询延迟
	time.Sleep(500 * time.Millisecond)

	// 返回模拟数据
	w.Header().Set("Content-Type", "application/json")
	io.WriteString(w, `{"status": "success", "data": [1,2,3,4,5]}`)
}

// 健康检查 handler
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	io.WriteString(w, `{"status": "healthy"}`)
}
