package config

import "github.com/buexplain/zckg/zcconfig"

func init() {
	zcconfig.Register("database", func() map[string]any {
		config := map[string]any{}
		config["default_db"] = zcconfig.DBConfig{
			Driver:   zcconfig.Env("DB_DRIVER", "mysql"),  //驱动名（"mysql"、"postgres"、"sqlite"）
			Dialect:  zcconfig.Env("DB_DIALECT", "mysql"), //数据库方言（"mysql"、"postgres"、"sqlite"）
			Host:     zcconfig.Env("DB_HOST", "127.0.0.1"),
			Port:     zcconfig.Env("DB_PORT", 3306),
			Username: zcconfig.Env("DB_USERNAME", "root"),
			Password: zcconfig.Env("DB_PASSWORD", "root"),
			Database: zcconfig.Env("DB_DATABASE", "default_db"),
			Charset:  zcconfig.Env("DB_CHARSET", "utf8mb4"),
			Loc:      zcconfig.Env("DB_LOC", "Local"),
			Slaves:   nil,
		}
		return config
	})
}
