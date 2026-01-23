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
	"fmt"
	"runtime"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
)

var (
	requestCounter  uint64
	errorCounter    uint64
	startTime       = time.Now()
)

// IncrementRequestCounter increments the request counter.
func IncrementRequestCounter() {
	atomic.AddUint64(&requestCounter, 1)
}

// IncrementErrorCounter increments the error counter.
func IncrementErrorCounter() {
	atomic.AddUint64(&errorCounter, 1)
}

// MetricsResponse represents the metrics response.
type MetricsResponse struct {
	// Process metrics
	UptimeSeconds     float64 `json:"uptime_seconds"`
	GoroutineCount    int     `json:"goroutine_count"`
	MemoryAllocMB     float64 `json:"memory_alloc_mb"`
	MemoryTotalMB     float64 `json:"memory_total_mb"`
	MemorySysMB       float64 `json:"memory_sys_mb"`
	NumGC             uint32  `json:"num_gc"`

	// Request metrics
	TotalRequests     uint64  `json:"total_requests"`
	TotalErrors       uint64  `json:"total_errors"`
	ErrorRate         float64 `json:"error_rate"`

	// Instance metrics
	ConnectedInstances int    `json:"connected_instances"`
}

// GetMetrics returns Prometheus-style metrics.
// @Summary Get metrics
// @Description Returns application metrics in Prometheus format
// @Tags Metrics
// @Produce text/plain
// @Success 200 {string} string "Prometheus metrics"
// @Router /metrics [get]
func (h *Handler) GetMetrics(c *gin.Context) {
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	uptime := time.Since(startTime).Seconds()
	requests := atomic.LoadUint64(&requestCounter)
	errors := atomic.LoadUint64(&errorCounter)

	var errorRate float64
	if requests > 0 {
		errorRate = float64(errors) / float64(requests) * 100
	}

	connectedInstances := 0
	if h.instanceProvider != nil {
		connectedInstances = h.instanceProvider.GetInstanceCount()
	}

	// Output in Prometheus text format
	metrics := fmt.Sprintf(`# HELP pixiu_admin_uptime_seconds Time since the application started
# TYPE pixiu_admin_uptime_seconds gauge
pixiu_admin_uptime_seconds %.2f

# HELP pixiu_admin_goroutines Current number of goroutines
# TYPE pixiu_admin_goroutines gauge
pixiu_admin_goroutines %d

# HELP pixiu_admin_memory_alloc_bytes Current memory allocation in bytes
# TYPE pixiu_admin_memory_alloc_bytes gauge
pixiu_admin_memory_alloc_bytes %d

# HELP pixiu_admin_memory_total_bytes Total memory allocated in bytes
# TYPE pixiu_admin_memory_total_bytes counter
pixiu_admin_memory_total_bytes %d

# HELP pixiu_admin_memory_sys_bytes System memory in bytes
# TYPE pixiu_admin_memory_sys_bytes gauge
pixiu_admin_memory_sys_bytes %d

# HELP pixiu_admin_gc_runs_total Total number of GC runs
# TYPE pixiu_admin_gc_runs_total counter
pixiu_admin_gc_runs_total %d

# HELP pixiu_admin_http_requests_total Total number of HTTP requests
# TYPE pixiu_admin_http_requests_total counter
pixiu_admin_http_requests_total %d

# HELP pixiu_admin_http_errors_total Total number of HTTP errors
# TYPE pixiu_admin_http_errors_total counter
pixiu_admin_http_errors_total %d

# HELP pixiu_admin_error_rate_percent Current error rate percentage
# TYPE pixiu_admin_error_rate_percent gauge
pixiu_admin_error_rate_percent %.4f

# HELP pixiu_admin_connected_instances Number of connected Pixiu gateway instances
# TYPE pixiu_admin_connected_instances gauge
pixiu_admin_connected_instances %d
`,
		uptime,
		runtime.NumGoroutine(),
		memStats.Alloc,
		memStats.TotalAlloc,
		memStats.Sys,
		memStats.NumGC,
		requests,
		errors,
		errorRate,
		connectedInstances,
	)

	c.Header("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	c.String(200, metrics)
}

// GetMetricsJSON returns metrics in JSON format.
// @Summary Get metrics in JSON
// @Description Returns application metrics in JSON format
// @Tags Metrics
// @Produce json
// @Success 200 {object} MetricsResponse
// @Router /api/metrics [get]
func (h *Handler) GetMetricsJSON(c *gin.Context) {
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	uptime := time.Since(startTime).Seconds()
	requests := atomic.LoadUint64(&requestCounter)
	errors := atomic.LoadUint64(&errorCounter)

	var errorRate float64
	if requests > 0 {
		errorRate = float64(errors) / float64(requests) * 100
	}

	connectedInstances := 0
	if h.instanceProvider != nil {
		connectedInstances = h.instanceProvider.GetInstanceCount()
	}

	response := MetricsResponse{
		UptimeSeconds:      uptime,
		GoroutineCount:     runtime.NumGoroutine(),
		MemoryAllocMB:      float64(memStats.Alloc) / 1024 / 1024,
		MemoryTotalMB:      float64(memStats.TotalAlloc) / 1024 / 1024,
		MemorySysMB:        float64(memStats.Sys) / 1024 / 1024,
		NumGC:              memStats.NumGC,
		TotalRequests:      requests,
		TotalErrors:        errors,
		ErrorRate:          errorRate,
		ConnectedInstances: connectedInstances,
	}

	c.JSON(200, gin.H{
		"code": 0,
		"data": response,
	})
}

// MetricsMiddleware is a middleware that counts requests and errors.
func (h *Handler) MetricsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		IncrementRequestCounter()
		c.Next()

		if c.Writer.Status() >= 400 {
			IncrementErrorCounter()
		}
	}
}
