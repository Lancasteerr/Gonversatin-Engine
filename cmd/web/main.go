// Command web 提供单用户本机聊天接口。
package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"time"

	"gonversatin/internal/chat"
	"gonversatin/internal/web"
)

func main() {
	port := flag.Int("port", 8080, "本机监听端口")
	flag.Parse()
	if *port < 1 || *port > 65535 {
		log.Fatal("端口必须在 1 到 65535 之间")
	}
	app, err := chat.New(".env", os.LookupEnv)
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	server := &http.Server{
		Addr: "127.0.0.1:" + strconv.Itoa(*port), Handler: web.New(ctx, app),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second,
		WriteTimeout: 3 * time.Minute, IdleTimeout: time.Minute,
	}
	// 退出时主协程等待处理器释放连接，避免 ListenAndServe 先返回导致进程提前退出。
	stopped := make(chan error, 1)
	go func() { stopped <- server.ListenAndServe() }()
	log.Printf("本地聊天接口 http://%s", server.Addr)
	select {
	case err := <-stopped:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			log.Print(err)
		}
	}
}
