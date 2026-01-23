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
	"net/http"

	"github.com/gin-gonic/gin"
)

// ServerStatusResponse represents the server status response.
type ServerStatusResponse struct {
	HTTPPort int    `json:"httpPort"`
	XDSPort  uint   `json:"xdsPort"`
	Status   string `json:"status"`
}

// GetServerStatus returns the current server status including ports.
func (h *Handler) GetServerStatus(c *gin.Context) {
	httpPort := h.serverConfig.GetPort()
	if httpPort == 0 {
		httpPort = 8080
	}

	xdsPort := h.serverConfig.GetXDSPort()
	if xdsPort == 0 {
		xdsPort = 18000
	}

	c.JSON(http.StatusOK, ServerStatusResponse{
		HTTPPort: httpPort,
		XDSPort:  xdsPort,
		Status:   "running",
	})
}
