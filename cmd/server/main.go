package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	rainPoetry "github.com/rainbrookx/rain-poetry"
	"github.com/rainbrookx/rain-poetry/internal/handler"
	"github.com/rainbrookx/rain-poetry/internal/infrastructure/database"
)

func main() {
	// 加载配置
	var err error

	cfg, err := loadConfig("config/config.json")
	if err != nil {
		log.Fatal("配置文件加载失败", err.Error())
		return
	}

	subFS, err := fs.Sub(rainPoetry.WebFS, "dist")
	if err != nil {
		log.Fatal("静态资源加载失败", err.Error())
		return
	}

	// 添加静态文件
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServerFS(subFS))

	// 启动数据库
	db, err := database.New(cfg.App.Data)
	if err != nil {
		log.Fatal("数据库初始化失败:", err)
		return
	}

	// 数据库关闭：放在 main 最外层，保证正常退出时执行
	defer func() {
		if err = db.Close(); err != nil {
			log.Printf("关闭数据库失败: %v", err)
		} else {
			log.Println("数据库已关闭")
		}
	}()

	mux.HandleFunc("/api/poetry", handler.HandleSearchPoetry(db.DB))
	mux.HandleFunc("/api/gen-by-selected", handler.HandleGenBySelected(db.DB))
	mux.HandleFunc("/api/gen-quick", handler.HandleGenQuick(db.DB))
	mux.HandleFunc("/api/gen-quick-preview", handler.HandleGenQuickPreview(db.DB))

	muxCORS := corsMiddleware(mux)

	srv := &http.Server{
		Addr:         cfg.App.Addr,
		Handler:      muxCORS,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// 启动 HTTP 服务
	go func() {
		log.Printf("浏览器打开：http://%s", cfg.App.Addr)
		log.Println("Ctrl + C：关闭服务")
		if err = srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("HTTP 服务启动失败: %v", err)
		}
	}()

	// 监听退出信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("收到退出信号，开始优雅关闭服务...")

	// Windows 控制台关闭后系统只给约 5 秒，超时设短一点更安全
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("HTTP 服务关闭异常: %v", err)
	} else {
		log.Println("HTTP 服务已停止")
	}

	// 数据库关闭由 defer 执行
	log.Println("程序退出")

	fmt.Print("\n按回车键退出...")
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
}

// corsMiddleware CORS 中间件
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 允许所有来源（生产环境建议改为具体域名）
		w.Header().Set("Access-Control-Allow-Origin", "*")
		// 允许的方法
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		// 允许的请求头
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")
		// 预检请求缓存时间
		w.Header().Set("Access-Control-Max-Age", "86400")

		// 处理预检请求 (OPTIONS)
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

type config struct {
	App struct {
		Addr string `json:"addr"`
		Data string `json:"data"`
	} `json:"app"`
}

func loadConfig(path string) (*config, error) {
	var err error
	file, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg config
	if err = json.Unmarshal(file, &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
