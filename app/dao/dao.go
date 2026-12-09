package dao

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sync"

	"github.com/buexplain/zckg/zcconfig"
	"github.com/buexplain/zckg/zcdb"

	// 注册各数据库驱动
	_ "github.com/go-sql-driver/mysql" // MySQL 驱动
	_ "github.com/lib/pq"              // PostgreSQL 驱动
	_ "modernc.org/sqlite"             // SQLite 驱动（纯 Go，开箱即用）
)

var (
	mu   sync.RWMutex
	daos = map[string]*zcdb.DBDao{}
)

// Init 根据 database 配置初始化所有连接池，key 为连接池名称。
func Init(ctx context.Context) error {
	config := zcconfig.Config("database", map[string]any{})
	if len(config) == 0 {
		return fmt.Errorf("未配置任何数据库连接，请先在 config/database.go 中注册")
	}
	for name, raw := range config {
		dbConfig, ok := raw.(zcconfig.DBConfig)
		if !ok {
			return fmt.Errorf("数据库连接池 %q 的配置类型错误", name)
		}
		if dbConfig.Driver == "" {
			return fmt.Errorf("数据库连接池 %q 的配置为空", name)
		}
		// sqlite 的连接串是文件路径，先确保父目录存在
		if dbConfig.Driver == "sqlite" || dbConfig.Driver == "sqlite3" {
			dir := filepath.Dir(dbConfig.Database)
			if dir != "" && dir != "." {
				if err := os.MkdirAll(dir, 0o755); err != nil {
					return fmt.Errorf("创建 sqlite 数据目录 %q 失败: %w", dir, err)
				}
			}
		}
		pool, err := zcdb.NewPool(ctx, zcdb.PoolConfig{
			DriverName: dbConfig.Driver,
			DSN:        dbConfig.GetMasterDSN(),
			SlaveDSNs:  dbConfig.GetSlaveDSN(),
		})
		if err != nil {
			return fmt.Errorf("构建数据库连接池 %q 失败: %w", name, err)
		}
		d, err := zcdb.NewDBDao(pool, dbConfig.Dialect, nil, "db", "")
		if err != nil {
			_ = pool.Close()
			return fmt.Errorf("构建数据库访问对象 %q 失败: %w", name, err)
		}
		mu.Lock()
		daos[name] = d
		mu.Unlock()
		slog.Info("database pool initialized", "pool", name, "driver", dbConfig.Driver)
	}
	return nil
}

// Default 获取默认连接池
func Default() *zcdb.DBDao {
	mu.RLock()
	defer mu.RUnlock()
	return daos["default_db"]
}

// CloseAll 关闭全部连接池。
func CloseAll() {
	mu.Lock()
	defer mu.Unlock()
	for name, d := range daos {
		_ = d.Close()
		delete(daos, name)
	}
}
