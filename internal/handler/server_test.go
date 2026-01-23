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
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHandler_GetServerStatus(t *testing.T) {
	h := newTestHandler()
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.GET("/api/server/status", h.GetServerStatus)

	req := httptest.NewRequest(http.MethodGet, "/api/server/status", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response ServerStatusResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.Equal(t, 18080, response.HTTPPort)
	assert.Equal(t, uint(18000), response.XDSPort)
	assert.Equal(t, "running", response.Status)
}

func TestHandler_GetServerStatus_DefaultPorts(t *testing.T) {
	h := newTestHandler()
	// Set ports to 0 to test default values
	h.serverConfig = &mockServerConfig{
		port:    0,
		xdsPort: 0,
	}
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.GET("/api/server/status", h.GetServerStatus)

	req := httptest.NewRequest(http.MethodGet, "/api/server/status", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response ServerStatusResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	// Should use default values
	assert.Equal(t, 8080, response.HTTPPort)
	assert.Equal(t, uint(18000), response.XDSPort)
	assert.Equal(t, "running", response.Status)
}
