// Command web 提供单用户本机聊天接口。
package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"gonversatin/internal/chat"
	"gonversatin/internal/dreaming"
	"gonversatin/internal/settings"
	"gonversatin/internal/web"
)

func main() {
	port := flag.Int("port", 8080, "本机监听端口")
	flag.Parse()
	if *port < 1 || *port > 65535 {
		log.Fatal("端口必须在 1 到 65535 之间")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, "127.0.0.1:"+strconv.Itoa(*port)); err != nil {
		log.Fatal(err)
	}
}

// 只有端口绑定成功后才启动后台作业，避免重复启动 Web 时意外调用模型。
func run(ctx context.Context, addr string) error {
	lookup, err := settings.Read(".env", os.LookupEnv)
	if err != nil {
		return err
	}
	app, err := chat.FromSettings(lookup)
	if err != nil {
		return err
	}
	schedule, err := settings.Dreaming(lookup, "all")
	if err != nil {
		return err
	}
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	return serve(ctx, listener, app, schedule)
}

// serve 统一管理 HTTP 和两个常驻作业。监听异常退出也会取消正在执行的请求。
func serve(parent context.Context, listener net.Listener, app *chat.App, schedule dreaming.Schedule) error {
	ctx, stop := context.WithCancel(parent)
	defer stop()
	// 初始化失败时尚未进入 HTTP Serve，监听端口仍由这里负责释放。
	initCtx, cancelInit := context.WithTimeout(ctx, 10*time.Second)
	err := app.Store.EnsureDoll(initCtx)
	cancelInit()
	if err != nil {
		_ = listener.Close()
		return err
	}
	// 仅记录采集降级，不把用户输入、回复或原始记忆写入服务日志。
	if app.Agent.CaptureFailed == nil {
		app.Agent.CaptureFailed = func() { log.Print("记忆采集异常，已跳过本轮记忆") }
	}
	server := &http.Server{
		Handler:           web.New(ctx, app),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second,
		WriteTimeout: 3 * time.Minute, IdleTimeout: time.Minute,
	}
	jobs := app.Dreaming()
	jobs.Logf = log.Printf
	done := make(chan struct{})
	go func() {
		defer close(done)
		jobs.Serve(ctx, schedule, log.Printf)
	}()
	stopped := make(chan error, 1)
	go func() { stopped <- server.Serve(listener) }()
	log.Printf("本地聊天接口 http://%s", listener.Addr())
	var serveErr error
	select {
	case serveErr = <-stopped:
		if errors.Is(serveErr, http.ErrServerClosed) {
			serveErr = nil
		}
	case <-ctx.Done():
	}
	stop()
	// HTTP 处理器和后台作业共用同一份退出时间预算。
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err = server.Shutdown(shutdown)
	select {
	case <-done:
		return errors.Join(serveErr, err)
	case <-shutdown.Done():
		return errors.Join(serveErr, err, errors.New("等待 Dreaming 退出超时"))
	}
}
