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
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// AuditEntry represents a single audit log entry.
type AuditEntry struct {
	ID         int64     `json:"id"`
	Timestamp  time.Time `json:"timestamp"`
	Username   string    `json:"username"`
	Action     string    `json:"action"`
	Resource   string    `json:"resource"`
	ResourceID string    `json:"resourceId,omitempty"`
	Method     string    `json:"method"`
	Path       string    `json:"path"`
	StatusCode int       `json:"statusCode"`
	IPAddress  string    `json:"ipAddress"`
	UserAgent  string    `json:"userAgent"`
	Duration   int64     `json:"durationMs"`
	RequestBody string   `json:"requestBody,omitempty"`
}

// AuditLogger manages audit logging.
type AuditLogger struct {
	entries []AuditEntry
	mu      sync.RWMutex
	maxSize int
	nextID  int64
}

// NewAuditLogger creates a new audit logger.
func NewAuditLogger(maxSize int) *AuditLogger {
	if maxSize <= 0 {
		maxSize = 1000 // Default to 1000 entries
	}
	return &AuditLogger{
		entries: make([]AuditEntry, 0, maxSize),
		maxSize: maxSize,
		nextID:  1,
	}
}

// Log adds a new audit entry.
func (a *AuditLogger) Log(entry AuditEntry) {
	a.mu.Lock()
	defer a.mu.Unlock()

	entry.ID = a.nextID
	a.nextID++

	if len(a.entries) >= a.maxSize {
		// Remove oldest entry (FIFO)
		a.entries = a.entries[1:]
	}
	a.entries = append(a.entries, entry)
}

// GetEntries returns audit entries with optional filtering.
func (a *AuditLogger) GetEntries(limit int, offset int, username string, action string) []AuditEntry {
	a.mu.RLock()
	defer a.mu.RUnlock()

	// Filter entries
	filtered := make([]AuditEntry, 0)
	for i := len(a.entries) - 1; i >= 0; i-- {
		entry := a.entries[i]
		if username != "" && entry.Username != username {
			continue
		}
		if action != "" && entry.Action != action {
			continue
		}
		filtered = append(filtered, entry)
	}

	// Apply offset and limit
	if offset >= len(filtered) {
		return []AuditEntry{}
	}
	end := offset + limit
	if end > len(filtered) {
		end = len(filtered)
	}
	return filtered[offset:end]
}

// GetTotal returns the total number of entries.
func (a *AuditLogger) GetTotal() int {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return len(a.entries)
}

var globalAuditLogger = NewAuditLogger(1000)

// GetAuditLogger returns the global audit logger.
func GetAuditLogger() *AuditLogger {
	return globalAuditLogger
}

// determineAction extracts the action type from HTTP method and path.
func determineAction(method string, path string) string {
	switch method {
	case "GET":
		return "read"
	case "POST":
		if path == "/api/auth/login" {
			return "login"
		}
		if path == "/api/user/logout" {
			return "logout"
		}
		return "create"
	case "PUT", "PATCH":
		return "update"
	case "DELETE":
		return "delete"
	default:
		return "unknown"
	}
}

// determineResource extracts the resource type from the path.
func determineResource(path string) string {
	resources := []string{
		"/api/clusters", "/api/listeners", "/api/resources",
		"/api/methods", "/api/plugins", "/api/users",
		"/api/roles", "/api/permissions", "/api/instances",
	}

	for _, r := range resources {
		if len(path) >= len(r) && path[:len(r)] == r {
			// Extract resource name (e.g., "clusters" from "/api/clusters")
			if len(r) > 5 {
				return r[5:] // Remove "/api/" prefix
			}
		}
	}

	if len(path) >= 10 && path[:10] == "/api/auth/" {
		return "auth"
	}
	if len(path) >= 10 && path[:10] == "/api/user/" {
		return "user"
	}

	return "unknown"
}

// AuditMiddleware creates audit log entries for API requests.
func (h *Handler) AuditMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Skip metrics and health check endpoints
		if c.Request.URL.Path == "/metrics" || c.Request.URL.Path == "/api/server/status" {
			c.Next()
			return
		}

		start := time.Now()

		// Read request body for auditing (limited to 1KB)
		var requestBody string
		if c.Request.Body != nil && c.Request.Method != "GET" {
			bodyBytes, _ := io.ReadAll(io.LimitReader(c.Request.Body, 1024))
			requestBody = string(bodyBytes)
			// Restore body for handlers
			c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

			// Mask sensitive fields
			requestBody = maskSensitiveData(requestBody)
		}

		c.Next()

		// Get username from context (set by JWTAuth middleware)
		username, exists := c.Get("username")
		if !exists {
			username = "anonymous"
		}

		entry := AuditEntry{
			Timestamp:   start,
			Username:    username.(string),
			Action:      determineAction(c.Request.Method, c.Request.URL.Path),
			Resource:    determineResource(c.Request.URL.Path),
			Method:      c.Request.Method,
			Path:        c.Request.URL.Path,
			StatusCode:  c.Writer.Status(),
			IPAddress:   c.ClientIP(),
			UserAgent:   c.Request.UserAgent(),
			Duration:    time.Since(start).Milliseconds(),
			RequestBody: requestBody,
		}

		globalAuditLogger.Log(entry)
	}
}

// maskSensitiveData removes sensitive information from request body.
func maskSensitiveData(body string) string {
	var data map[string]interface{}
	if err := json.Unmarshal([]byte(body), &data); err != nil {
		return body
	}

	sensitiveFields := []string{"password", "newPassword", "oldPassword", "token", "secret", "apiKey"}
	for _, field := range sensitiveFields {
		if _, exists := data[field]; exists {
			data[field] = "***MASKED***"
		}
	}

	masked, err := json.Marshal(data)
	if err != nil {
		return body
	}
	return string(masked)
}

// GetAuditLogs returns audit log entries.
// @Summary Get audit logs
// @Description Returns audit log entries with optional filtering
// @Tags Audit
// @Produce json
// @Param limit query int false "Number of entries to return" default(50)
// @Param offset query int false "Offset for pagination" default(0)
// @Param username query string false "Filter by username"
// @Param action query string false "Filter by action (create, read, update, delete, login, logout)"
// @Success 200 {object} object{code=int,data=object{entries=[]AuditEntry,total=int}}
// @Router /api/audit/logs [get]
func (h *Handler) GetAuditLogs(c *gin.Context) {
	limit := 50
	offset := 0
	username := c.Query("username")
	action := c.Query("action")

	if l := c.Query("limit"); l != "" {
		if parsed, err := parseInt(l); err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		}
	}
	if o := c.Query("offset"); o != "" {
		if parsed, err := parseInt(o); err == nil && parsed >= 0 {
			offset = parsed
		}
	}

	entries := globalAuditLogger.GetEntries(limit, offset, username, action)
	total := globalAuditLogger.GetTotal()

	c.JSON(200, gin.H{
		"code": 0,
		"data": gin.H{
			"entries": entries,
			"total":   total,
		},
	})
}

func parseInt(s string) (int, error) {
	var i int
	_, err := fmt.Sscanf(s, "%d", &i)
	return i, err
}
