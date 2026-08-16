package config

import (
	_ "github.com/buexplain/zcexample/config/loadEnv"
	"github.com/buexplain/zckg/zcconfig"
)

func init() {
	zcconfig.Register("app", func() map[string]any {
		return map[string]any{
			"name": zcconfig.Env("APP_NAME", "example"),
			"env":  zcconfig.Env("APP_ENV", "prod"),
			// 明文监听地址（HTTP/1.1）
			"addr": zcconfig.Env("APP_ADDR", "127.0.0.1:8080"),
			// TLS 监听地址（HTTP/2），留空则关闭 TLS 监听
			"tlsAddr": zcconfig.Env("APP_TLS_ADDR", "127.0.0.1:8443"),
			// TLS 证书与私钥路径，文件不存在时启动自动生成自签证书
			"tlsCert": zcconfig.Env("APP_TLS_CERT", "certs/server.crt"),
			"tlsKey":  zcconfig.Env("APP_TLS_KEY", "certs/server.key"),
		}
	})
}
