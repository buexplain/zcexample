package dao

import (
	"context"
	"fmt"
	"log/slog"
	"sort"
	"strings"

	"github.com/buexplain/zcexample/app/models"
	"github.com/buexplain/zckg/zcconfig"
)

// InitDemoData 为演示准备数据：users 表不存在则按方言建表，表为空则插入种子数据。
func InitDemoData(ctx context.Context) error {
	d := Default()
	if d == nil {
		return fmt.Errorf("数据库未初始化，无法准备演示数据")
	}
	if _, err := d.Exec(ctx, usersTableDDL(defaultDialect())); err != nil {
		return fmt.Errorf("创建演示数据表 users 失败: %w", err)
	}
	count, err := d.Builder().Table("users").Count(ctx)
	if err != nil {
		return fmt.Errorf("统计演示数据失败: %w", err)
	}
	if count > 0 {
		return nil
	}
	// 用 zcmodel 生成的 DO 结构体批量插入：nil 的 any 字段（id/created_at）自动跳过，
	// 交由数据库自增主键与默认时间戳填充
	seed := []models.UsersDO{
		{Name: "张三", Email: "zhangsan@example.com", Age: 28},
		{Name: "李四", Email: "lisi@example.com", Age: 32},
		{Name: "王五", Email: "wangwu@example.com", Age: 25},
		{Name: "赵六", Email: "zhaoliu@example.com", Age: 41},
		{Name: "钱七", Email: "qianqi@example.com", Age: 36},
	}
	if _, err := d.Builder().Table("users").Insert(ctx, seed); err != nil {
		return fmt.Errorf("插入演示数据失败: %w", err)
	}
	slog.Info("demo data seeded", "table", "users", "rows", len(seed))
	return nil
}

// defaultDialect 返回默认连接池（与 Default 相同的字典序规则）的方言名。
func defaultDialect() string {
	config := zcconfig.Config("database", map[string]any{})
	if len(config) == 0 {
		return ""
	}
	keys := make([]string, 0, len(config))
	for name := range config {
		keys = append(keys, name)
	}
	sort.Strings(keys)
	dbConfig, _ := config[keys[0]].(zcconfig.DBConfig)
	return dbConfig.Dialect
}

// usersTableDDL 按方言生成 users 建表语句（演示 zckg 三方言支持）。
func usersTableDDL(dialectName string) string {
	switch strings.ToLower(dialectName) {
	case "postgres", "postgresql", "pgsql":
		return `CREATE TABLE IF NOT EXISTS "users" (
			"id" BIGSERIAL PRIMARY KEY,
			"name" VARCHAR(50) NOT NULL DEFAULT '',
			"email" VARCHAR(100) NOT NULL DEFAULT '',
			"age" INT NOT NULL DEFAULT 0,
			"created_at" TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`
	case "mysql":
		return "CREATE TABLE IF NOT EXISTS `users` (" +
			"`id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT," +
			"`name` VARCHAR(50) NOT NULL DEFAULT ''," +
			"`email` VARCHAR(100) NOT NULL DEFAULT ''," +
			"`age` INT NOT NULL DEFAULT 0," +
			"`created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP," +
			"PRIMARY KEY (`id`)" +
			") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4"
	default: // sqlite
		return `CREATE TABLE IF NOT EXISTS "users" (
			"id" INTEGER PRIMARY KEY AUTOINCREMENT,
			"name" VARCHAR(50) NOT NULL DEFAULT '',
			"email" VARCHAR(100) NOT NULL DEFAULT '',
			"age" INT NOT NULL DEFAULT 0,
			"created_at" DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`
	}
}
