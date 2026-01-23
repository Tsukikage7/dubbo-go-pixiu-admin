/*
 * Licensed to the Apache Software Foundation (ASF) under one or more
 * contributor license agreements.  See the NOTICE file distributed with
 * this work for additional information regarding copyright ownership.
 * The ASF licenses this file to You under the Apache License, Version 2.0
 * (the "License"); you may not use this file except in compliance with
 * the License.  You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package app

import (
	"github.com/google/wire"
	"go.uber.org/zap"

	"github.com/apache/dubbo-go-pixiu-admin/internal/handler"
	"github.com/apache/dubbo-go-pixiu-admin/internal/repository"
)

// ProviderSet is the wire provider set for app package.
var ProviderSet = wire.NewSet(
	ProvideConfig,
	ProvideLogger,
	ProvideMySQL,
	ProvideEtcd,
	ProvideHandler,
	ProvideXDSServer,
	ProvideServer,
)

// ProvideConfig loads configuration from the given path.
func ProvideConfig(path ConfigPath) (*Config, error) {
	return LoadConfig(string(path))
}

// ProvideLogger creates a logger from config.
func ProvideLogger(cfg *Config) (*zap.Logger, error) {
	return NewLogger(cfg.Zap)
}

// ProvideMySQL creates a MySQL repository.
func ProvideMySQL(cfg *Config) (*repository.MySQL, func(), error) {
	mysqlCfg := repository.MySQLConfig{
		Host:     cfg.MySQL.Host,
		Port:     cfg.MySQL.Port,
		Username: cfg.MySQL.Username,
		Password: cfg.MySQL.Password,
		Database: cfg.MySQL.Database,
	}
	mysql, err := repository.NewMySQL(mysqlCfg)
	if err != nil {
		return nil, nil, err
	}
	cleanup := func() {
		_ = mysql.Close()
	}
	return mysql, cleanup, nil
}

// ProvideEtcd creates an Etcd repository.
func ProvideEtcd(cfg *Config) (*repository.Etcd, func(), error) {
	client, err := NewEtcdClient(cfg.Etcd)
	if err != nil {
		return nil, nil, err
	}

	basePath := cfg.Etcd.Prefix
	if basePath == "" {
		basePath = "/pixiu/config"
	}

	etcd := repository.NewEtcd(client, basePath)
	cleanup := func() {
		etcd.Close()
	}
	return etcd, cleanup, nil
}

// ProvideHandler creates a handler with all dependencies.
func ProvideHandler(mysql *repository.MySQL, etcd *repository.Etcd, logger *zap.Logger, cfg *Config) *handler.Handler {
	return handler.New(mysql, etcd, logger, &cfg.JWT, &cfg.Server)
}

// ProvideXDSServer creates an XDS server.
func ProvideXDSServer(etcd *repository.Etcd, logger *zap.Logger, cfg *Config) *XDSServer {
	port := cfg.Server.XDSPort
	if port == 0 {
		port = 18000
	}
	return NewXDSServer(etcd, logger, port)
}

// ProvideServer creates the main server with all dependencies.
func ProvideServer(cfg *Config, logger *zap.Logger, mysql *repository.MySQL, etcd *repository.Etcd, h *handler.Handler, xdsServer *XDSServer) *Server {
	// Set instance provider for handler
	h.SetInstanceProvider(xdsServer)

	return &Server{
		Config:    cfg,
		Logger:    logger,
		MySQL:     mysql,
		Etcd:      etcd,
		Handler:   h,
		XDSServer: xdsServer,
	}
}
