// Package db 数据库连接
package db

import (
	"database/sql"
	"fmt"
	"time"
)

const (
	// ConnMaxLifeTime 连接最大存活周期 0.5h，超过之后不再复用
	ConnMaxLifeTime = 1800
)

// DBConfig 数据库配置信息
type DBConfig struct {
	DriverName   string `yaml:"driver_name"`
	User         string `yaml:"user_name"`
	Password     string `yaml:"user_pwd"`
	Host         string `yaml:"db_host"`
	Port         int    `yaml:"db_port"`
	Database     string `yaml:"db_name"`
	Charset      string `yaml:"db_charset"`
	Timeout      int    `yaml:"timeout"`
	ReadTimeout  int    `yaml:"read_timeout"`
	WriteTimeout int    `yaml:"write_timeout"`
	MaxOpenConns int    `yaml:"max_open_conns"`
}

// NewDB 新建数据库连接
func NewDB(dbConfig *DBConfig) (*sql.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&timeout=%ds&readTimeout=%ds&writeTimeout=%ds",
		dbConfig.User,
		dbConfig.Password,
		dbConfig.Host,
		dbConfig.Port,
		dbConfig.Database,
		dbConfig.Charset,
		dbConfig.Timeout,
		dbConfig.ReadTimeout,
		dbConfig.WriteTimeout)
	// Open may just validate its arguments without creating a connection to the database.
	// To verify that the data source name is valid, call Ping.
	// The returned DB is safe for concurrent use by multiple goroutines and maintains its own pool of idle connections.
	// Thus, the Open function should be called just once.
	// It is rarely necessary to close a DB.
	db, err := sql.Open(dbConfig.DriverName, dsn)
	if err != nil {
		return nil, err
	}
	// If n <= 0, then there is no limit on the number of open connections. The default is 0 (unlimited).
	db.SetMaxOpenConns(dbConfig.MaxOpenConns)
	// wait_timeout of mysql set by anyshare is 3600s, maxLifetime should be shorter than wait_timeout, general recommended setting is wait_timeout/2
	db.SetConnMaxLifetime(time.Second * time.Duration(ConnMaxLifeTime))

	// Ping verifies a connection to the database is still alive, establishing a connection if necessary.
	if err := db.Ping(); err != nil {
		return nil, err
	}

	return db, nil
}
