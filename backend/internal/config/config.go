package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config 全局应用配置根结构
type Config struct {
	App      AppConfig      `mapstructure:"app"`
	Database DatabaseConfig `mapstructure:"database"`
	Redis    RedisConfig    `mapstructure:"redis"`
	JWT      JWTConfig      `mapstructure:"jwt"`
	Log      LogConfig      `mapstructure:"log"`
	Storage  StorageConfig  `mapstructure:"storage"`
	Excel    ExcelConfig    `mapstructure:"excel"`
}

type AppConfig struct {
	Name                   string   `mapstructure:"name"`
	Env                    string   `mapstructure:"env"`
	Port                   int      `mapstructure:"port"`
	Mode                   string   `mapstructure:"mode"`
	ShutdownTimeoutSeconds int      `mapstructure:"shutdown_timeout_seconds"`
	CORSAllowOrigins       []string `mapstructure:"cors_allow_origins"`
}

type DatabaseConfig struct {
	Driver                 string `mapstructure:"driver"`
	DSN                    string `mapstructure:"dsn"`
	Host                   string `mapstructure:"host"`
	Port                   int    `mapstructure:"port"`
	User                   string `mapstructure:"user"`
	Password               string `mapstructure:"password"`
	DBName                 string `mapstructure:"dbname"`
	Charset                string `mapstructure:"charset"`
	MaxOpenConns           int    `mapstructure:"max_open_conns"`
	MaxIdleConns           int    `mapstructure:"max_idle_conns"`
	ConnMaxLifetimeMinutes int    `mapstructure:"conn_max_lifetime_minutes"`
	LogLevel               string `mapstructure:"log_level"`
}

// MySQLDSN 生成 MySQL 连接字符串
func (d DatabaseConfig) MySQLDSN() string {
	if d.DSN != "" {
		return d.DSN
	}
	charset := d.Charset
	if charset == "" {
		charset = "utf8mb4"
	}
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=Local&multiStatements=true",
		d.User, d.Password, d.Host, d.Port, d.DBName, charset)
}

type RedisConfig struct {
	Enabled  bool   `mapstructure:"enabled"`
	Addr     string `mapstructure:"addr"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
	PoolSize int    `mapstructure:"pool_size"`
}

type JWTConfig struct {
	Secret              string `mapstructure:"secret"`
	Issuer              string `mapstructure:"issuer"`
	AccessExpireMinutes int    `mapstructure:"access_expire_minutes"`
	RefreshExpireHours  int    `mapstructure:"refresh_expire_hours"`
}

func (j JWTConfig) AccessTTL() time.Duration {
	if j.AccessExpireMinutes <= 0 {
		return 2 * time.Hour
	}
	return time.Duration(j.AccessExpireMinutes) * time.Minute
}

func (j JWTConfig) RefreshTTL() time.Duration {
	if j.RefreshExpireHours <= 0 {
		return 7 * 24 * time.Hour
	}
	return time.Duration(j.RefreshExpireHours) * time.Hour
}

type LogConfig struct {
	Level      string `mapstructure:"level"`
	Format     string `mapstructure:"format"`
	Filename   string `mapstructure:"filename"`
	MaxSizeMB  int    `mapstructure:"max_size_mb"`
	MaxBackups int    `mapstructure:"max_backups"`
	MaxAgeDays int    `mapstructure:"max_age_days"`
	Compress   bool   `mapstructure:"compress"`
}

type StorageConfig struct {
	Driver    string             `mapstructure:"driver"`
	MaxSizeMB int64              `mapstructure:"max_size_mb"`
	Local     LocalStorageConfig `mapstructure:"local"`
	S3        S3StorageConfig    `mapstructure:"s3"`
}

type LocalStorageConfig struct {
	BaseDir   string `mapstructure:"base_dir"`
	URLPrefix string `mapstructure:"url_prefix"`
}

type S3StorageConfig struct {
	Endpoint  string `mapstructure:"endpoint"`
	AccessKey string `mapstructure:"access_key"`
	SecretKey string `mapstructure:"secret_key"`
	Bucket    string `mapstructure:"bucket"`
	UseSSL    bool   `mapstructure:"use_ssl"`
	PublicURL string `mapstructure:"public_url"`
}

type ExcelConfig struct {
	MaxImportRows   int    `mapstructure:"max_import_rows"`
	DefaultPassword string `mapstructure:"default_password"`
}

// Load 加载指定路径或按 APP_ENV 推导的 YAML 配置，并允许使用 GM_ 前缀环境变量覆盖
// 例如：GM_DATABASE_HOST=127.0.0.1、GM_JWT_SECRET=xxx
func Load(configPath string) (*Config, error) {
	v := viper.New()

	if configPath != "" {
		v.SetConfigFile(configPath)
	} else {
		env := os.Getenv("APP_ENV")
		if env == "" {
			env = "dev"
		}
		v.SetConfigName("config." + env)
		v.SetConfigType("yaml")
		v.AddConfigPath("./configs")
		v.AddConfigPath("../configs")
		v.AddConfigPath("../../configs")
		v.AddConfigPath("/app/configs")
	}

	v.SetEnvPrefix("GM")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("read config failed: %w", err)
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config failed: %w", err)
	}

	applyDefaults(&cfg)
	return &cfg, nil
}

func applyDefaults(cfg *Config) {
	if cfg.App.Port == 0 {
		cfg.App.Port = 8080
	}
	if cfg.App.ShutdownTimeoutSeconds <= 0 {
		cfg.App.ShutdownTimeoutSeconds = 10
	}
	if cfg.Storage.MaxSizeMB <= 0 {
		cfg.Storage.MaxSizeMB = 10
	}
	if cfg.Storage.Driver == "" {
		cfg.Storage.Driver = "local"
	}
	if cfg.Storage.Local.BaseDir == "" {
		cfg.Storage.Local.BaseDir = "uploads"
	}
	if cfg.Storage.Local.URLPrefix == "" {
		cfg.Storage.Local.URLPrefix = "/uploads"
	}
	if cfg.Excel.MaxImportRows <= 0 {
		cfg.Excel.MaxImportRows = 1000
	}
	if cfg.Excel.DefaultPassword == "" {
		cfg.Excel.DefaultPassword = "Init@123456"
	}
}
