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
	"runtime"
	"time"

	"github.com/gin-gonic/gin"
)

// ComponentHealth represents health status of a component.
type ComponentHealth struct {
	Name    string `json:"name"`
	Status  string `json:"status"` // healthy, unhealthy, degraded
	Message string `json:"message,omitempty"`
	Latency int64  `json:"latencyMs,omitempty"`
}

// HealthResponse represents the health check response.
type HealthResponse struct {
	Status     string            `json:"status"` // healthy, unhealthy, degraded
	Version    string            `json:"version"`
	Uptime     string            `json:"uptime"`
	Timestamp  string            `json:"timestamp"`
	Components []ComponentHealth `json:"components"`
}

// GetHealth returns comprehensive health status.
func (h *Handler) GetHealth(c *gin.Context) {
	components := make([]ComponentHealth, 0)
	overallStatus := "healthy"

	// Check etcd/config repository
	if h.etcd != nil {
		start := time.Now()
		_, err := h.etcd.ListClusters()
		latency := time.Since(start).Milliseconds()

		if err != nil {
			components = append(components, ComponentHealth{
				Name:    "etcd",
				Status:  "unhealthy",
				Message: err.Error(),
				Latency: latency,
			})
			overallStatus = "unhealthy"
		} else {
			status := "healthy"
			if latency > 1000 {
				status = "degraded"
				if overallStatus == "healthy" {
					overallStatus = "degraded"
				}
			}
			components = append(components, ComponentHealth{
				Name:    "etcd",
				Status:  status,
				Latency: latency,
			})
		}
	} else {
		components = append(components, ComponentHealth{
			Name:    "etcd",
			Status:  "unhealthy",
			Message: "Config repository not initialized",
		})
		overallStatus = "unhealthy"
	}

	// Check user repository (MySQL)
	if h.mysql != nil {
		start := time.Now()
		_, err := h.mysql.GetUserInfo("admin") // Simple query to test connection
		latency := time.Since(start).Milliseconds()

		if err != nil && err.Error() != "record not found" {
			components = append(components, ComponentHealth{
				Name:    "mysql",
				Status:  "unhealthy",
				Message: err.Error(),
				Latency: latency,
			})
			overallStatus = "unhealthy"
		} else {
			status := "healthy"
			if latency > 500 {
				status = "degraded"
				if overallStatus == "healthy" {
					overallStatus = "degraded"
				}
			}
			components = append(components, ComponentHealth{
				Name:    "mysql",
				Status:  status,
				Latency: latency,
			})
		}
	} else {
		components = append(components, ComponentHealth{
			Name:    "mysql",
			Status:  "unhealthy",
			Message: "User repository not initialized",
		})
		overallStatus = "unhealthy"
	}

	// Check memory usage
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)
	memUsedMB := float64(memStats.Alloc) / 1024 / 1024

	memStatus := "healthy"
	memMessage := ""
	if memUsedMB > 1024 { // More than 1GB
		memStatus = "degraded"
		memMessage = "High memory usage"
		if overallStatus == "healthy" {
			overallStatus = "degraded"
		}
	}
	components = append(components, ComponentHealth{
		Name:    "memory",
		Status:  memStatus,
		Message: memMessage,
	})

	// Check connected instances
	instanceCount := 0
	if h.instanceProvider != nil {
		instanceCount = h.instanceProvider.GetInstanceCount()
	}

	instanceStatus := "healthy"
	instanceMessage := ""
	if instanceCount == 0 {
		instanceStatus = "degraded"
		instanceMessage = "No gateway instances connected"
	}
	components = append(components, ComponentHealth{
		Name:    "gateway_instances",
		Status:  instanceStatus,
		Message: instanceMessage,
	})

	response := HealthResponse{
		Status:     overallStatus,
		Version:    "1.0.0",
		Uptime:     time.Since(startTime).Round(time.Second).String(),
		Timestamp:  time.Now().UTC().Format(time.RFC3339),
		Components: components,
	}

	statusCode := 200
	if overallStatus == "unhealthy" {
		statusCode = 503
	}

	c.JSON(statusCode, gin.H{
		"code": 0,
		"data": response,
	})
}

// GetLiveness returns a simple liveness probe response.
func (h *Handler) GetLiveness(c *gin.Context) {
	c.JSON(200, gin.H{
		"status": "ok",
	})
}

// GetReadiness returns a readiness probe response.
func (h *Handler) GetReadiness(c *gin.Context) {
	// Check if essential components are ready
	ready := true

	if h.etcd == nil {
		ready = false
	} else {
		_, err := h.etcd.ListClusters()
		if err != nil {
			ready = false
		}
	}

	if ready {
		c.JSON(200, gin.H{
			"status": "ready",
		})
	} else {
		c.JSON(503, gin.H{
			"status": "not ready",
		})
	}
}
