package cHttp

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/buexplain/zcexample/app/dao"
	"github.com/buexplain/zcexample/app/ws"
	"github.com/buexplain/zcexample/routes"
	"github.com/buexplain/zckg/zcconfig"
	"github.com/buexplain/zckg/zchttp"
	"github.com/buexplain/zckg/zcquit"
	"github.com/urfave/cli/v3"
)

var Server = &cli.Command{
	Name:  "http",
	Usage: "启动HTTP服务",
	Action: func(ctx context.Context, cmd *cli.Command) error {
		// 初始化数据库并为演示准备数据
		if err := dao.Init(ctx); err != nil {
			return err
		}
		if err := dao.InitDemoData(ctx); err != nil {
			return err
		}
		defer dao.CloseAll()

		engine := zchttp.NewEngine()
		routes.Api(engine.Router)

		// 广播器：每 10s 向所有 WebSocket 客户端推送服务器时间，进程退出时随全局 ctx 停止
		go ws.Default.StartBroadcast(zcquit.GetCtx())

		baseContext := func(listener net.Listener) context.Context {
			return zcquit.GetCtx()
		}
		servers := []*http.Server{
			{
				Addr:        zcconfig.Config("app.addr", "127.0.0.1:8080"),
				BaseContext: baseContext,
			},
		}

		// TLS 监听（HTTP/2）：配置了地址才启用，证书不存在时自动生成自签证书
		var tlsCertFile, tlsKeyFile string
		if tlsAddr := zcconfig.Config("app.tlsAddr", ""); tlsAddr != "" {
			tlsCertFile = zcconfig.Config("app.tlsCert", "certs/server.crt")
			tlsKeyFile = zcconfig.Config("app.tlsKey", "certs/server.key")
			if err := ensureCert(tlsCertFile, tlsKeyFile); err != nil {
				return err
			}
			tlsConfig, err := loadTLSConfig(tlsCertFile, tlsKeyFile)
			if err != nil {
				return err
			}
			servers = append(servers, &http.Server{
				Addr:        tlsAddr,
				TLSConfig:   tlsConfig,
				BaseContext: baseContext,
			})
		}

		// 优雅退出：低级别 handler 在信号到达后按序执行，先停 HTTP 再收 WebSocket
		zcquit.AddSigHandler(10, func(sig os.Signal) {
			slog.Info("http server shutdown start")
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			for _, server := range servers {
				_ = server.Shutdown(shutdownCtx)
			}
			ws.Default.CloseAll()
			slog.Info("http server shutdown done")
		})

		// 启动全部监听器；任意监听器异常退出（如端口被占用）则记录错误并主动触发退出
		var (
			firstErrMu sync.Mutex
			firstErr   error
		)
		errCh := make(chan error, len(servers))
		for _, server := range servers {
			go func(server *http.Server) {
				slog.Info("http server listening", "addr", server.Addr, "tls", server.TLSConfig != nil)
				// TLS 监听必须走 ListenAndServeTLS（Go 的 Serve 不会自动包装 TLS 连接）
				errCh <- runServer(engine, server, tlsCertFile, tlsKeyFile)
			}(server)
		}
		go func() {
			for range servers {
				err := <-errCh
				if err == nil || errors.Is(err, http.ErrServerClosed) {
					continue
				}
				firstErrMu.Lock()
				if firstErr == nil {
					firstErr = err
					slog.Error("http server stopped unexpectedly", "error", err)
					zcquit.Shutdown()
				}
				firstErrMu.Unlock()
			}
		}()

		// 阻塞等待退出信号（SIGINT/SIGTERM），随后清理 handler 完成、返回
		zcquit.Listen()
		firstErrMu.Lock()
		defer firstErrMu.Unlock()
		return firstErr
	},
}

// runServer 把引擎设为 Handler 后启动监听：TLS 配置非空时走 ListenAndServeTLS
// （自动启用 HTTP/2），否则走 ListenAndServe。
func runServer(engine *zchttp.HttpEngine, server *http.Server, certFile, keyFile string) error {
	server.Handler = engine
	if server.TLSConfig != nil {
		return server.ListenAndServeTLS(certFile, keyFile)
	}
	return server.ListenAndServe()
}
