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

package handler

import (
	"go.uber.org/zap"

	"github.com/apache/dubbo-go-pixiu-admin/internal/repository"
)

// JWTConfig holds JWT configuration interface.
type JWTConfig interface {
	GetSignKey() string
	GetExpireHours() int
	GetIssuer() string
}

// ServerConfig holds server configuration interface.
type ServerConfig interface {
	GetPort() int
	GetXDSPort() uint
}

// InstanceProvider provides Pixiu instance information.
type InstanceProvider interface {
	GetInstances() []repository.PixiuInstance
	GetInstanceCount() int
}

// Handler contains all HTTP handlers and their dependencies.
type Handler struct {
	mysql            *repository.MySQL
	etcd             *repository.Etcd
	logger           *zap.Logger
	jwtConfig        JWTConfig
	serverConfig     ServerConfig
	instanceProvider InstanceProvider
}

// New creates a new Handler with the given dependencies.
func New(mysql *repository.MySQL, etcd *repository.Etcd, logger *zap.Logger, jwtConfig JWTConfig, serverConfig ServerConfig) *Handler {
	return &Handler{
		mysql:        mysql,
		etcd:         etcd,
		logger:       logger,
		jwtConfig:    jwtConfig,
		serverConfig: serverConfig,
	}
}

// SetInstanceProvider sets the instance provider (called after XDS server initialization).
func (h *Handler) SetInstanceProvider(provider InstanceProvider) {
	h.instanceProvider = provider
}
