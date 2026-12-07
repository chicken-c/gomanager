package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	_ "github.com/go-sql-driver/mysql"

	"github.com/gomanager/gomanager/internal/config"
)

func main() {
	var (
		configPath string
		dir        string
		action     string
	)
	flag.StringVar(&configPath, "config", "", "配置文件路径（为空则按 APP_ENV 自动加载）")
	flag.StringVar(&dir, "dir", "./migrations", "SQL 迁移脚本目录")
	flag.StringVar(&action, "action", "seed", "执行动作: up | seed | down")
	flag.Parse()

	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	if cfg.Database.Driver != "" && cfg.Database.Driver != "mysql" {
		log.Fatalf("migrate 命令仅面向 MySQL 数据库，当前 driver=%s", cfg.Database.Driver)
	}

	db, err := sql.Open("mysql", cfg.Database.MySQLDSN())
	if err != nil {
		log.Fatalf("连接 MySQL 失败: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("MySQL Ping 失败: %v", err)
	}

	if err := ensureMigrationsTable(db); err != nil {
		log.Fatalf("初始化 schema_migrations 表失败: %v", err)
	}

	switch action {
	case "up":
		if err := runUp(db, dir, false); err != nil {
			log.Fatalf("迁移失败: %v", err)
		}
	case "seed":
		if err := runUp(db, dir, true); err != nil {
			log.Fatalf("迁移与 Seed 失败: %v", err)
		}
	case "down":
		if err := runDown(db, dir); err != nil {
			log.Fatalf("回滚失败: %v", err)
		}
	default:
		log.Fatalf("不支持的 action=%s，请使用 up / seed / down", action)
	}
	log.Printf("migrate action=%s 执行完成", action)
}

func ensureMigrationsTable(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version VARCHAR(128) NOT NULL PRIMARY KEY,
			applied_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
	`)
	return err
}

func runUp(db *sql.DB, dir string, includeSeed bool) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	var files []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".up.sql") {
			continue
		}
		if !includeSeed && strings.Contains(e.Name(), "seed") {
			continue
		}
		files = append(files, e.Name())
	}
	sort.Strings(files)

	for _, name := range files {
		applied, err := isApplied(db, name)
		if err != nil {
			return err
		}
		if applied {
			log.Printf("[SKIP] 已应用迁移: %s", name)
			continue
		}
		content, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return err
		}
		log.Printf("[APPLY] 正在执行: %s", name)
		if _, err := db.Exec(string(content)); err != nil {
			return fmt.Errorf("执行 %s 失败: %w", name, err)
		}
		if _, err := db.Exec("INSERT INTO schema_migrations (version) VALUES (?)", name); err != nil {
			return err
		}
	}
	return nil
}

func runDown(db *sql.DB, dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".down.sql") {
			files = append(files, e.Name())
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(files)))

	for _, name := range files {
		content, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return err
		}
		log.Printf("[ROLLBACK] 正在回滚: %s", name)
		if _, err := db.Exec(string(content)); err != nil {
			return fmt.Errorf("执行回滚 %s 失败: %w", name, err)
		}
	}
	_, err = db.Exec("DELETE FROM schema_migrations")
	return err
}

func isApplied(db *sql.DB, version string) (bool, error) {
	var count int
	err := db.QueryRow("SELECT COUNT(1) FROM schema_migrations WHERE version = ?", version).Scan(&count)
	return count > 0, err
}
