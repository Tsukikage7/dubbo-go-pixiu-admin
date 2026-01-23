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
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gopkg.in/yaml.v3"

	"github.com/apache/dubbo-go-pixiu-admin/internal/pkg"
)

// ConfigExport represents exported configuration data.
type ConfigExport struct {
	Version    string           `json:"version" yaml:"version"`
	ExportedAt string           `json:"exportedAt" yaml:"exportedAt"`
	ExportedBy string           `json:"exportedBy" yaml:"exportedBy"`
	Clusters   []map[string]any `json:"clusters,omitempty" yaml:"clusters,omitempty"`
	Listeners  []map[string]any `json:"listeners,omitempty" yaml:"listeners,omitempty"`
	Resources  []map[string]any `json:"resources,omitempty" yaml:"resources,omitempty"`
	Plugins    []map[string]any `json:"plugins,omitempty" yaml:"plugins,omitempty"`
}

// ExportConfig exports all configuration data.
// @Summary Export configuration
// @Description Exports all configuration data in JSON or YAML format
// @Tags Config
// @Produce json
// @Produce application/x-yaml
// @Param format query string false "Output format (json or yaml)" default(json)
// @Success 200 {object} ConfigExport
// @Security BearerAuth
// @Router /api/config/export [get]
func (h *Handler) ExportConfig(c *gin.Context) {
	format := c.DefaultQuery("format", "json")

	username, _ := c.Get("username")
	usernameStr, ok := username.(string)
	if !ok {
		usernameStr = "unknown"
	}

	export := ConfigExport{
		Version:    "1.0",
		ExportedAt: time.Now().UTC().Format(time.RFC3339),
		ExportedBy: usernameStr,
	}

	// Export clusters
	if h.etcd != nil {
		clusters, err := h.etcd.ListClusters()
		if err == nil {
			export.Clusters = make([]map[string]any, len(clusters))
			for i, cluster := range clusters {
				data, _ := json.Marshal(cluster)
				var m map[string]any
				json.Unmarshal(data, &m)
				export.Clusters[i] = m
			}
		}

		// Export listeners
		listeners, err := h.etcd.ListListeners()
		if err == nil {
			export.Listeners = make([]map[string]any, len(listeners))
			for i, listener := range listeners {
				data, _ := json.Marshal(listener)
				var m map[string]any
				json.Unmarshal(data, &m)
				export.Listeners[i] = m
			}
		}

		// Export resources (published only)
		resources, err := h.etcd.ListResources(false)
		if err == nil {
			export.Resources = make([]map[string]any, len(resources))
			for i, resource := range resources {
				data, _ := json.Marshal(resource)
				var m map[string]any
				json.Unmarshal(data, &m)
				export.Resources[i] = m
			}
		}

		// Export plugins (published only)
		plugins, err := h.etcd.ListPluginGroups(false)
		if err == nil {
			export.Plugins = make([]map[string]any, len(plugins))
			for i, plugin := range plugins {
				data, _ := json.Marshal(plugin)
				var m map[string]any
				json.Unmarshal(data, &m)
				export.Plugins[i] = m
			}
		}
	}

	if format == "yaml" {
		c.Header("Content-Type", "application/x-yaml")
		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=pixiu-config-%s.yaml", time.Now().Format("20060102-150405")))
		data, err := yaml.Marshal(export)
		if err != nil {
			pkg.ErrorWithCode(c, http.StatusInternalServerError, err.Error())
			return
		}
		c.String(200, string(data))
	} else {
		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=pixiu-config-%s.json", time.Now().Format("20060102-150405")))
		c.JSON(200, gin.H{
			"code": 0,
			"data": export,
		})
	}
}

// ImportConfigRequest represents the import request.
type ImportConfigRequest struct {
	Config   string `json:"config" binding:"required"`
	Format   string `json:"format"`   // json or yaml
	Override bool   `json:"override"` // Whether to override existing configs
}

// ImportConfigResponse represents the import result.
type ImportConfigResponse struct {
	Message string `json:"message"`
}

// ImportConfig imports configuration data.
// @Summary Import configuration
// @Description Import configuration from JSON or YAML (currently read-only validation)
// @Tags Config
// @Accept json
// @Produce json
// @Param request body ImportConfigRequest true "Import request"
// @Success 200 {object} ImportConfigResponse
// @Security BearerAuth
// @Router /api/config/import [post]
func (h *Handler) ImportConfig(c *gin.Context) {
	var req ImportConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.ErrorWithCode(c, http.StatusBadRequest, err.Error())
		return
	}

	if req.Format == "" {
		req.Format = "json"
	}

	var export ConfigExport
	var err error

	if req.Format == "yaml" {
		err = yaml.Unmarshal([]byte(req.Config), &export)
	} else {
		err = json.Unmarshal([]byte(req.Config), &export)
	}

	if err != nil {
		pkg.ErrorWithCode(c, http.StatusBadRequest, fmt.Sprintf("Failed to parse config: %s", err.Error()))
		return
	}

	// Validate the config structure
	summary := fmt.Sprintf("Config validated: %d clusters, %d listeners, %d resources, %d plugins",
		len(export.Clusters), len(export.Listeners), len(export.Resources), len(export.Plugins))

	// Note: Full import functionality requires complex model mapping
	// For now, we validate the config and return a summary
	// TODO: Implement full import with proper model conversion

	c.JSON(200, gin.H{
		"code": 0,
		"data": ImportConfigResponse{
			Message: summary,
		},
	})
}
