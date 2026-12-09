package cGenModel

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/buexplain/zckg/zcconfig"
	"github.com/buexplain/zckg/zcdb"
	"github.com/buexplain/zckg/zcmodel"
	"github.com/urfave/cli/v3"

	// 注册各数据库驱动
	_ "github.com/go-sql-driver/mysql" // MySQL 驱动
	_ "github.com/lib/pq"              // PostgreSQL 驱动
	_ "modernc.org/sqlite"             // SQLite 驱动
)

var Model = &cli.Command{
	Name:  "gen:model",
	Usage: "生成数据库表的模型",
	Flags: []cli.Flag{
		&cli.StringFlag{
			Name:  "pool",
			Usage: "数据库连接池名称（database 配置下的键）；当前仅配置一个数据库连接时可以省略",
		},
		&cli.StringFlag{
			Name:  "path",
			Usage: "模型输出目录；默认是当前项目的 app/models 目录；传递绝对路径时直接使用，传递相对路径时以项目根目录为前缀拼接",
		},
		&cli.StringFlag{
			Name:  "table",
			Usage: "要生成模型的表名，多个表用逗号分割；不传递时生成整个库的所有表",
		},
	},
	Action: func(ctx context.Context, cmd *cli.Command) error {
		// 读取 database 配置，map 的 key 即为数据库连接池名称
		config := zcconfig.Config("database", map[string]any{})
		if len(config) == 0 {
			return fmt.Errorf("未配置任何数据库连接，请先在 config/database.go 中注册")
		}

		// 处理 --pool 参数：配置了多个连接时必须显式指定，只有一个时可以省略
		pool := cmd.String("pool")
		if pool == "" {
			if len(config) > 1 {
				return fmt.Errorf("配置了多个数据库连接（%s），必须通过 --pool 指定使用哪一个", dbKeys(config))
			}
			// 只有一个连接，默认取唯一的连接池名称
			for name := range config {
				pool = name
			}
		} else if _, ok := config[pool]; !ok {
			return fmt.Errorf("数据库连接池 %q 不存在，可用的连接池：%s", pool, dbKeys(config))
		}

		// 处理 --path 参数：默认输出到项目根目录下的 app/models 目录
		projectRoot, err := findProjectRoot()
		if err != nil {
			return err
		}
		path := cmd.String("path")
		var modelDir string
		if path == "" {
			if len(config) > 1 {
				// 多数据库，用文件夹做隔离
				modelDir = filepath.Join(projectRoot, "app", "models", pool)
			} else {
				modelDir = filepath.Join(projectRoot, "app", "models")
			}
		} else if filepath.IsAbs(path) {
			// 传递了完整路径，直接使用
			modelDir = filepath.Clean(path)
		} else {
			// 未传递完整路径，以项目根目录为前缀进行拼接
			modelDir = filepath.Join(projectRoot, path)
		}

		// 处理 --table 参数：多个表用逗号分割，未传递时生成整个库的所有表
		var specifiedTables []string
		if table := cmd.String("table"); table != "" {
			for _, t := range strings.Split(table, ",") {
				if t = strings.TrimSpace(t); t != "" {
					specifiedTables = append(specifiedTables, t)
				}
			}
		}

		// 获取选中的数据库连接配置
		dbConfig := zcconfig.Config("database."+pool, zcconfig.DBConfig{})
		if dbConfig.Driver == "" {
			return fmt.Errorf("数据库连接池 %q 的配置为空", pool)
		}

		// 1. 使用 zcdb 包构建连接池
		dbPool, err := zcdb.NewPool(ctx, zcdb.PoolConfig{
			DriverName: dbConfig.Driver,
			DSN:        dbConfig.GetMasterDSN(),
			SlaveDSNs:  dbConfig.GetSlaveDSN(),
		})
		if err != nil {
			return fmt.Errorf("构建数据库连接池 %q 失败: %w", pool, err)
		}
		defer func(dbPool *zcdb.Pool) {
			_ = dbPool.Close()
		}(dbPool)

		// 2. 构建 DBDao
		dao, err := zcdb.NewDBDao(dbPool, dbConfig.Dialect, nil, "db", "")
		if err != nil {
			return fmt.Errorf("构建数据库访问对象失败: %w", err)
		}

		// 3. 读取表信息
		inspector, err := dao.Schema()
		if err != nil {
			return fmt.Errorf("构建表信息读取器失败: %w", err)
		}
		tableInfos, err := inspector.Tables(ctx)
		if err != nil {
			return fmt.Errorf("读取表信息失败: %w", err)
		}
		if len(tableInfos) == 0 {
			return fmt.Errorf("数据库 %q 中没有可用的表", dbConfig.Database)
		}

		// 根据 --table 指定的表名过滤，未指定则生成整个库的所有表
		if len(specifiedTables) > 0 {
			byName := make(map[string]zcdb.TableInfo, len(tableInfos))
			for _, t := range tableInfos {
				byName[t.Name] = t
			}
			filtered := make([]zcdb.TableInfo, 0, len(specifiedTables))
			seen := make(map[string]bool, len(specifiedTables))
			for _, name := range specifiedTables {
				// 去重，避免重复表名并发写同一文件
				if seen[name] {
					continue
				}
				seen[name] = true
				t, ok := byName[name]
				if !ok {
					return fmt.Errorf("表 %q 不存在", name)
				}
				filtered = append(filtered, t)
			}
			tableInfos = filtered
		}

		// 4. 使用 zcmodel 生成表模型（并发生成，最多 10 个协程）
		const maxConcurrency = 10
		dialect := toZcmodelDialect(dbConfig.Dialect)
		tasks := make(chan zcdb.TableInfo, len(tableInfos))
		var (
			wg      sync.WaitGroup
			mu      sync.Mutex // 保护 errs 和 success
			errs    []error
			success int
		)
		for i := 0; i < maxConcurrency; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for t := range tasks {
					if err := generateTableModel(ctx, inspector, t, dialect, dbConfig.Database, modelDir); err != nil {
						mu.Lock()
						errs = append(errs, err)
						mu.Unlock()
						continue
					}
					mu.Lock()
					success++
					mu.Unlock()
				}
			}()
		}
		for _, t := range tableInfos {
			tasks <- t
		}
		close(tasks)
		wg.Wait()
		if len(errs) > 0 {
			return errors.Join(errs...)
		}
		fmt.Printf("完成，共生成 %d 个表的模型\n", success)
		return nil
	},
}

// findProjectRoot 从当前工作目录向上查找包含 go.mod 的目录，作为项目根目录
func findProjectRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("获取当前工作目录失败: %w", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "", fmt.Errorf("未找到项目根目录（向上查找未发现 go.mod 文件）")
}

// dbKeys 返回数据库连接池名称的有序列表，用于错误信息提示
func dbKeys(db map[string]any) string {
	keys := make([]string, 0, len(db))
	for name := range db {
		keys = append(keys, name)
	}
	sort.Strings(keys)
	return strings.Join(keys, ", ")
}

// toZcmodelDialect 将数据库方言名规范化为 zcmodel 的方言枚举
func toZcmodelDialect(dialect string) zcmodel.Dialect {
	switch strings.ToLower(dialect) {
	case "postgresql", "postgres", "pgsql":
		return zcmodel.DialectPostgres
	case "sqlite", "sqlite3":
		return zcmodel.DialectSqlite
	default:
		return zcmodel.Dialect(strings.ToLower(dialect))
	}
}

// generateTableModel 读取指定表的字段信息并通过 zcmodel 生成模型文件，供并发生成任务使用。
// inspector 的 Columns 查询底层使用 *sql.DB，支持并发调用；
// 不同表写不同文件，zcmodel.Generate 之间互不影响。
func generateTableModel(ctx context.Context, inspector zcdb.SchemaInspector, t zcdb.TableInfo, dialect zcmodel.Dialect, database, modelDir string) error {
	columns, err := inspector.Columns(ctx, t.Name)
	if err != nil {
		return fmt.Errorf("读取表 %q 的字段信息失败: %w", t.Name, err)
	}
	modelColumns := make([]*zcmodel.Column, 0, len(columns))
	for _, c := range columns {
		nullable := c.Nullable
		modelColumns = append(modelColumns, &zcmodel.Column{
			Name:     c.Name,
			Type:     c.Type,
			Comment:  c.Comment,
			Nullable: &nullable, Default: c.Default, PrimaryKey: c.PrimaryKey, Extra: c.Extra,
		})
	}
	indexes, err := inspector.Indexes(ctx, t.Name)
	if err != nil {
		return fmt.Errorf("读取表 %q 的索引信息失败: %w", t.Name, err)
	}
	modelIndexes := make([]zcmodel.IndexInfo, 0, len(indexes))
	for _, idx := range indexes {
		modelIndexes = append(modelIndexes, zcmodel.IndexInfo{
			Name: idx.Name, Columns: idx.Columns, Unique: idx.Unique, Primary: idx.Primary,
		})
	}
	if err := zcmodel.Generate(zcmodel.Input{
		OutputDir:        modelDir,
		Database:         database,
		Dialect:          dialect,
		TableName:        t.Name,
		TableComment:     t.Comment,
		ColumnTagName:    "db",
		JsonTagValueCase: zcmodel.NameCaseLowerCamel,
		Columns:          modelColumns,
		Indexes:          modelIndexes,
	}); err != nil {
		return fmt.Errorf("生成表 %q 的模型失败: %w", t.Name, err)
	}
	fmt.Printf("已生成: %s\n", filepath.Join(modelDir, t.Name+".go"))
	return nil
}
