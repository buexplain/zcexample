// Package cPushClient 提供一个帧级 HTTP/2 客户端，用于验证服务端推送：
// 连接 https 服务，发送 SETTINGS_ENABLE_PUSH=1，请求首页，打印服务器
// 发来的每一条 PUSH_PROMISE 帧（含被推送资源的 :path）。
//
// 说明：现代 golang.org/x/net 的 http2.Transport 客户端会主动发送
// SETTINGS_ENABLE_PUSH=0（不再支持接收推送），因此这里用 http2.Framer
// 在帧层面直接观察服务端推送行为。
package cPushClient

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/urfave/cli/v3"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/hpack"
)

const clientPreface = "PRI * HTTP/2.0\r\n\r\nSM\r\n\r\n"

var Client = &cli.Command{
	Name:  "push:client",
	Usage: "帧级 HTTP/2 客户端：请求首页并打印服务器推送（PUSH_PROMISE）的资源",
	Flags: []cli.Flag{
		&cli.StringFlag{
			Name:  "url",
			Usage: "目标地址（必须是 https://，通过 ALPN 协商 h2）",
			Value: "https://127.0.0.1:8443/",
		},
	},
	Action: func(ctx context.Context, cmd *cli.Command) error {
		return run(ctx, cmd.String("url"))
	},
}

func run(_ context.Context, rawURL string) error {
	target, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("解析目标地址失败: %w", err)
	}
	if target.Scheme != "https" {
		return fmt.Errorf("目标地址必须是 https://，当前为 %q", target.Scheme)
	}
	host := target.Host
	path := target.Path
	if path == "" {
		path = "/"
	}

	// 1. TLS 连接并通过 ALPN 协商 h2
	conn, err := tls.DialWithDialer(&net.Dialer{Timeout: 5 * time.Second}, "tcp", host, &tls.Config{
		InsecureSkipVerify: true, // 演示用自签证书
		NextProtos:         []string{"h2"},
	})
	if err != nil {
		return fmt.Errorf("TLS 连接失败: %w", err)
	}
	defer func(conn *tls.Conn) {
		_ = conn.Close()
	}(conn)
	if proto := conn.ConnectionState().NegotiatedProtocol; proto != "h2" {
		return fmt.Errorf("ALPN 未协商到 h2（实际 %q），确认服务端 TLS 配置开启了 HTTP/2", proto)
	}
	fmt.Printf("已连接 %s，协商协议 %s\n", host, conn.ConnectionState().NegotiatedProtocol)

	// 2. 客户端连接前奏 + 开启推送的 SETTINGS
	if _, err := conn.Write([]byte(clientPreface)); err != nil {
		return fmt.Errorf("写入连接前奏失败: %w", err)
	}
	fr := http2.NewFramer(conn, conn)
	if err := fr.WriteSettings(http2.Setting{ID: http2.SettingEnablePush, Val: 1}); err != nil {
		return fmt.Errorf("写入 SETTINGS 失败: %w", err)
	}

	// 3. HPACK 编码请求头（仅静态表），发起 GET
	var headerBuf bytes.Buffer
	encoder := hpack.NewEncoder(&headerBuf)
	for _, field := range []hpack.HeaderField{
		{Name: ":method", Value: "GET"},
		{Name: ":scheme", Value: "https"},
		{Name: ":authority", Value: host},
		{Name: ":path", Value: path},
	} {
		if err := encoder.WriteField(field); err != nil {
			return fmt.Errorf("编码请求头失败: %w", err)
		}
	}
	if err := fr.WriteHeaders(http2.HeadersFrameParam{
		StreamID:      1,
		BlockFragment: headerBuf.Bytes(),
		EndStream:     true,
		EndHeaders:    true,
	}); err != nil {
		return fmt.Errorf("写入请求 HEADERS 失败: %w", err)
	}

	// 4. 读取帧：解码 PUSH_PROMISE 并跟踪各流结束状态
	decoder := hpack.NewDecoder(4096, nil)
	promises := map[uint32]bool{} // 已承诺但未结束的推送流
	var pushed []string
	var status string
	mainEnded := false

	readDeadline := func() {
		_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	}
	readDeadline()
	for {
		frame, err := fr.ReadFrame()
		if err != nil {
			var netErr net.Error
			if errors.As(err, &netErr) && netErr.Timeout() {
				// 空闲超时：无后续帧，视为结束
				break
			}
			return fmt.Errorf("读取帧失败: %w", err)
		}
		readDeadline()

		switch f := frame.(type) {
		case *http2.SettingsFrame:
			if f.IsAck() {
				continue
			}
			if err := fr.WriteSettingsAck(); err != nil {
				return fmt.Errorf("应答 SETTINGS 失败: %w", err)
			}
			if v, ok := f.Value(http2.SettingHeaderTableSize); ok {
				decoder.SetMaxDynamicTableSize(v)
			}
		case *http2.PingFrame:
			if !f.IsAck() {
				_ = fr.WritePing(true, f.Data)
			}
		case *http2.PushPromiseFrame:
			promises[f.PromiseID] = true
			path := decodePath(decoder, f.HeaderBlockFragment())
			pushed = append(pushed, path)
			fmt.Printf("收到 PUSH_PROMISE：关联流 %d，承诺流 %d，:path = %s\n", f.StreamID, f.PromiseID, path)
		case *http2.HeadersFrame:
			fields := decodeHeaders(decoder, f.HeaderBlockFragment())
			if f.StreamID == 1 {
				if s := headerValue(fields, ":status"); s != "" {
					status = s
				}
				if f.StreamEnded() {
					mainEnded = true
				}
			}
			if _, ok := promises[f.StreamID]; ok && f.StreamEnded() {
				delete(promises, f.StreamID)
			}
		case *http2.DataFrame:
			if f.StreamID == 1 && f.StreamEnded() {
				mainEnded = true
			}
			if _, ok := promises[f.StreamID]; ok && f.StreamEnded() {
				delete(promises, f.StreamID)
			}
		case *http2.RSTStreamFrame:
			if f.StreamID == 1 {
				mainEnded = true
			}
			delete(promises, f.StreamID)
		case *http2.GoAwayFrame:
			mainEnded = true
		}

		// 主响应结束且所有承诺流均已完成（或从未出现推送）时收尾
		if mainEnded && len(promises) == 0 {
			break
		}
	}

	// 5. 汇总
	sort.Strings(pushed)
	fmt.Printf("\n主请求响应状态：%s\n", status)
	fmt.Printf("服务器推送资源共 %d 个：\n", len(pushed))
	for _, p := range pushed {
		fmt.Printf("  - %s\n", p)
	}
	if len(pushed) == 0 {
		fmt.Println("提示：未收到推送。请确认通过 https://（8443）访问且请求路径为 /，并检查服务端日志中的 http2 pushed 记录")
	}
	return nil
}

// decodeHeaders 解码头部块，返回全部首部字段。
func decodeHeaders(decoder *hpack.Decoder, block []byte) []hpack.HeaderField {
	fields, err := decoder.DecodeFull(block)
	if err != nil {
		return nil
	}
	return fields
}

// decodePath 解码 PUSH_PROMISE 头部块并提取 :path。
func decodePath(decoder *hpack.Decoder, block []byte) string {
	for _, f := range decodeHeaders(decoder, block) {
		if f.Name == ":path" {
			return f.Value
		}
	}
	return "(未包含 :path)"
}

// headerValue 从解码后的首部字段中按名取值。
func headerValue(fields []hpack.HeaderField, name string) string {
	for _, f := range fields {
		if strings.EqualFold(f.Name, name) {
			return f.Value
		}
	}
	return ""
}
