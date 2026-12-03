package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"todo-migrate/internal/auth"
	"todo-migrate/internal/graph"
	"todo-migrate/internal/server"
)

func main() {
	if len(os.Args) > 1 {
		os.Args = append([]string{os.Args[0]}, filterLaunchArgs(os.Args[1:])...)
	}

	port := flag.Int("port", 8765, "本地 Web 服务监听端口")
	noOpen := flag.Bool("no-open", false, "启动时不自动打开浏览器")
	autoExit := flag.Bool("auto-exit", true, "关闭所有浏览器页面后自动退出程序")
	flag.Parse()

	if *port <= 0 || *port > 65535 {
		log.Fatalf("无效端口号: %d（必须在 1-65535 之间）", *port)
	}

	portExplicit := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "port" {
			portExplicit = true
		}
	})

	store := auth.NewStore(auth.DefaultSessionPath())
	if err := store.Load(); err != nil {
		log.Printf("提示：恢复本地会话失败（将忽略并重新登录）: %v", err)
	}

	graphClient := graph.NewClient(store)
	srv := server.New(store, graphClient)

	ln4, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", *port))
	if err != nil {
		if !portExplicit {
			if isExistingTodoServer(*port) {
				if !*noOpen {
					_ = openBrowser(fmt.Sprintf("http://localhost:%d", *port))
				}
				return
			}
			ln4, err = net.Listen("tcp4", "127.0.0.1:0")
		}
		if err != nil {
			log.Fatalf("监听本地端口失败: %v", err)
		}
	}

	actualPort := ln4.Addr().(*net.TCPAddr).Port
	listeners := []net.Listener{ln4}
	if ln6, err6 := net.Listen("tcp6", fmt.Sprintf("[::1]:%d", actualPort)); err6 == nil {
		listeners = append(listeners, ln6)
	}

	autoExitCh := make(chan struct{}, 1)
	signalAutoExit := func() {
		select {
		case autoExitCh <- struct{}{}:
		default:
		}
	}
	if *autoExit {
		srv.SetAutoExit(4*time.Second, signalAutoExit)
		if !*noOpen {
			watchdog := time.AfterFunc(90*time.Second, func() {
				if !srv.HasSeenTab() {
					signalAutoExit()
				}
			})
			defer watchdog.Stop()
		}
	}

	httpServer := &http.Server{
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	appURL := fmt.Sprintf("http://localhost:%d", actualPort)
	fmt.Println("==========================================")
	fmt.Println("  Microsoft To Do 本地导出工具已启动")
	fmt.Printf("  访问地址: %s\n", appURL)
	fmt.Println("==========================================")

	var wg sync.WaitGroup
	errCh := make(chan error, len(listeners))
	for _, ln := range listeners {
		wg.Add(1)
		go func(l net.Listener) {
			defer wg.Done()
			if serveErr := httpServer.Serve(l); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
				errCh <- serveErr
			}
		}(ln)
	}

	if !*noOpen {
		go func() {
			time.Sleep(200 * time.Millisecond)
			if openErr := openBrowser(appURL); openErr != nil {
				log.Printf("无法自动打开浏览器，请手动访问 %s: %v", appURL, openErr)
			}
		}()
	}

	sigCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	select {
	case <-sigCtx.Done():
	case <-autoExitCh:
	case serveErr := <-errCh:
		log.Printf("HTTP 服务异常退出: %v", serveErr)
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Printf("优雅关闭超时: %v", err)
	}
	wg.Wait()
}

func isExistingTodoServer(port int) bool {
	client := &http.Client{Timeout: 500 * time.Millisecond}
	resp, err := client.Get(fmt.Sprintf("http://127.0.0.1:%d/api/auth/status", port))
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8192))
	if err != nil {
		return false
	}
	return strings.Contains(string(body), `"timezone"`)
}

func filterLaunchArgs(args []string) []string {
	filtered := make([]string, 0, len(args))
	for _, arg := range args {
		if strings.HasPrefix(arg, "-psn_") {
			continue
		}
		filtered = append(filtered, arg)
	}
	return filtered
}
