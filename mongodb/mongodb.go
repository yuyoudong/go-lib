// Package mongodb 数据库连接
package mongodb

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

// MongoDBConfig 数据库配置信息
type MongoDBConfig struct {
	MongoHost        string            `yaml:"mongo_host"`
	MongoPort        int               `yaml:"mongo_port"`
	MongoDatabase    string            `yaml:"mongo_database"`
	MongoUser        string            `yaml:"mongo_user"`
	MongoPassword    string            `yaml:"mongo_posseword"`
	MongoMinPoolSize int               `yaml:"mongo_min_pool_size"`
	MongoMaxPoolSize int               `yaml:"mongo_max_pool_size"`
	ConnectTimeoutMS int               `yaml:"mongo_connect_timoutMs"`
	MongoReplicaSet  string            `yaml:"mongo_replicaSet"`
	MongoOptions     map[string]string `yaml:"mongo_options"`
	MongoSsl         bool              `yaml:"mongo_ssl"`
	SslCAFile        string            `yaml:"mongo_ssl_ca_file"`
}

// NewMongoDB 新建数据库连接
func NewMongoDB(mongoDBConfig *MongoDBConfig) (*mongo.Client, error) {
	var mongoURL string
	if !mongoDBConfig.MongoSsl {
		mongoURL = fmt.Sprintf("mongodb://%s:%s@%s:%d/%s?minPoolSize=%d&maxPoolSize=%d&connectTimeoutMS=%d&replicaSet=%s",
			mongoDBConfig.MongoUser,
			mongoDBConfig.MongoPassword,
			mongoDBConfig.MongoHost,
			mongoDBConfig.MongoPort,
			mongoDBConfig.MongoDatabase,
			mongoDBConfig.MongoMinPoolSize,
			mongoDBConfig.MongoMaxPoolSize,
			mongoDBConfig.ConnectTimeoutMS,
			mongoDBConfig.MongoReplicaSet)
	} else {
		mongoURL = fmt.Sprintf("mongodb://%s:%s@%s:%d/%s?ssl=true&minPoolSize=%d&maxPoolSize=%d&connectTimeoutMS=%d&replicaSet=%s",
			mongoDBConfig.MongoUser,
			mongoDBConfig.MongoPassword,
			mongoDBConfig.MongoHost,
			mongoDBConfig.MongoPort,
			mongoDBConfig.MongoDatabase,
			mongoDBConfig.MongoMinPoolSize,
			mongoDBConfig.MongoMaxPoolSize,
			mongoDBConfig.ConnectTimeoutMS,
			mongoDBConfig.MongoReplicaSet)
	}
	if len(mongoDBConfig.MongoOptions) != 0 {
		for optionKey := range mongoDBConfig.MongoOptions {
			mongoURL = fmt.Sprintf("%s&%s=%s", mongoURL, optionKey, mongoDBConfig.MongoOptions[optionKey])
		}
	}
	opts := options.Client().ApplyURI(mongoURL)
	// 连接数据库
	client, err := mongo.Connect(context.Background(), opts)
	if err != nil {
		return nil, err
	}

	// 判断服务是不是可用
	if err := client.Ping(context.Background(), readpref.Primary()); err != nil {
		return nil, err
	}

	return client, nil
}
