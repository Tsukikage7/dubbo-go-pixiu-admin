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
	"github.com/apache/dubbo-go-pixiu-admin/internal/repository"
	"github.com/gin-gonic/gin"
)

func (h *Handler) SetupRouter(r *gin.Engine) {
	// Prometheus metrics endpoint (no auth, root level)
	r.GET("/metrics", h.GetMetrics)

	// Kubernetes health probes (no auth, root level)
	r.GET("/health/live", h.GetLiveness)
	r.GET("/health/ready", h.GetReadiness)

	api := r.Group("/api")
	// Apply language, metrics and audit middleware to all API routes
	api.Use(h.Language())
	api.Use(h.MetricsMiddleware())
	api.Use(h.AuditMiddleware())

	// Server status endpoint (no auth required for basic status)
	api.GET("/server/status", h.GetServerStatus)
	// Metrics in JSON format
	api.GET("/metrics", h.GetMetricsJSON)
	// Health check endpoint
	api.GET("/health", h.GetHealth)

	auth := api.Group("/auth")
	{
		auth.POST("/login", h.Login)
		auth.POST("/register", h.Register)
	}

	user := api.Group("/user")
	user.Use(h.JWTAuth())
	{
		user.POST("/logout", h.Logout)
		user.POST("/password", h.EditPassword)
		user.GET("/info", h.GetUserInfo)
		user.GET("/role", h.GetUserRole)
		user.GET("/is-admin", h.CheckUserIsAdmin)
	}

	clusters := api.Group("/clusters")
	clusters.Use(h.JWTAuth())
	{
		clusters.GET("", h.RequirePermission(repository.ResourceClusters, repository.ActionRead), h.ListClusters)
		clusters.GET("/:name", h.RequirePermission(repository.ResourceClusters, repository.ActionRead), h.GetCluster)
		clusters.POST("", h.RequirePermission(repository.ResourceClusters, repository.ActionCreate), h.CreateCluster)
		clusters.PUT("/:name", h.RequirePermission(repository.ResourceClusters, repository.ActionUpdate), h.UpdateCluster)
		clusters.DELETE("/:name", h.RequirePermission(repository.ResourceClusters, repository.ActionDelete), h.DeleteCluster)
	}

	listeners := api.Group("/listeners")
	listeners.Use(h.JWTAuth())
	{
		listeners.GET("", h.RequirePermission(repository.ResourceListeners, repository.ActionRead), h.ListListeners)
		listeners.GET("/:name", h.RequirePermission(repository.ResourceListeners, repository.ActionRead), h.GetListener)
		listeners.POST("", h.RequirePermission(repository.ResourceListeners, repository.ActionCreate), h.CreateListener)
		listeners.PUT("/:name", h.RequirePermission(repository.ResourceListeners, repository.ActionUpdate), h.UpdateListener)
		listeners.DELETE("/:name", h.RequirePermission(repository.ResourceListeners, repository.ActionDelete), h.DeleteListener)
	}

	resources := api.Group("/resources")
	resources.Use(h.JWTAuth())
	{
		resources.GET("", h.RequirePermission(repository.ResourceResources, repository.ActionRead), h.ListResources)
		resources.GET("/:id", h.RequirePermission(repository.ResourceResources, repository.ActionRead), h.GetResource)
		resources.POST("", h.RequirePermission(repository.ResourceResources, repository.ActionCreate), h.CreateResource)
		resources.PUT("/:id", h.RequirePermission(repository.ResourceResources, repository.ActionUpdate), h.UpdateResource)
		resources.DELETE("/:id", h.RequirePermission(repository.ResourceResources, repository.ActionDelete), h.DeleteResource)
	}

	methods := api.Group("/methods")
	methods.Use(h.JWTAuth())
	{
		methods.GET("", h.RequirePermission(repository.ResourceMethods, repository.ActionRead), h.ListMethods)
		methods.GET("/:id", h.RequirePermission(repository.ResourceMethods, repository.ActionRead), h.GetMethod)
		methods.POST("", h.RequirePermission(repository.ResourceMethods, repository.ActionCreate), h.CreateMethod)
		methods.PUT("/:id", h.RequirePermission(repository.ResourceMethods, repository.ActionUpdate), h.UpdateMethod)
		methods.DELETE("/:id", h.RequirePermission(repository.ResourceMethods, repository.ActionDelete), h.DeleteMethod)
	}

	plugins := api.Group("/plugins")
	plugins.Use(h.JWTAuth())
	{
		plugins.GET("", h.RequirePermission(repository.ResourcePlugins, repository.ActionRead), h.ListPluginGroups)
		plugins.GET("/:name", h.RequirePermission(repository.ResourcePlugins, repository.ActionRead), h.GetPluginGroup)
		plugins.POST("", h.RequirePermission(repository.ResourcePlugins, repository.ActionCreate), h.CreatePluginGroup)
		plugins.PUT("/:name", h.RequirePermission(repository.ResourcePlugins, repository.ActionUpdate), h.UpdatePluginGroup)
		plugins.DELETE("/:name", h.RequirePermission(repository.ResourcePlugins, repository.ActionDelete), h.DeletePluginGroup)
	}

	instances := api.Group("/instances")
	instances.Use(h.JWTAuth())
	{
		instances.GET("", h.RequirePermission(repository.ResourceClusters, repository.ActionRead), h.ListInstances)
		instances.GET("/stats", h.RequirePermission(repository.ResourceClusters, repository.ActionRead), h.GetInstanceStats)
	}

	users := api.Group("/users")
	users.Use(h.JWTAuth())
	{
		users.GET("", h.RequirePermission(repository.ResourceUsers, repository.ActionRead), h.ListUsers)
		users.GET("/:id", h.RequirePermission(repository.ResourceUsers, repository.ActionRead), h.GetUser)
		users.POST("", h.RequirePermission(repository.ResourceUsers, repository.ActionCreate), h.CreateUserByAdmin)
		users.PUT("/:id", h.RequirePermission(repository.ResourceUsers, repository.ActionUpdate), h.UpdateUser)
		users.DELETE("/:id", h.RequirePermission(repository.ResourceUsers, repository.ActionDelete), h.DeleteUser)
		users.POST("/:id/reset-password", h.RequirePermission(repository.ResourceUsers, repository.ActionUpdate), h.ResetUserPassword)
		users.POST("/:id/assign-role", h.RequirePermission(repository.ResourceUsers, repository.ActionUpdate), h.AssignUserRole)
	}

	roles := api.Group("/roles")
	roles.Use(h.JWTAuth())
	{
		roles.GET("", h.RequirePermission(repository.ResourceUsers, repository.ActionRead), h.ListRoles)
		roles.GET("/:id", h.RequirePermission(repository.ResourceUsers, repository.ActionRead), h.GetRoleByID)
		roles.POST("", h.RequirePermission(repository.ResourceUsers, repository.ActionCreate), h.CreateRole)
		roles.PUT("/:id", h.RequirePermission(repository.ResourceUsers, repository.ActionUpdate), h.UpdateRole)
		roles.DELETE("/:id", h.RequirePermission(repository.ResourceUsers, repository.ActionDelete), h.DeleteRole)
		roles.GET("/:id/permissions", h.RequirePermission(repository.ResourceUsers, repository.ActionRead), h.GetRolePermissions)
		roles.PUT("/:id/permissions", h.RequirePermission(repository.ResourceUsers, repository.ActionUpdate), h.UpdateRolePermissions)
	}

	permissions := api.Group("/permissions")
	permissions.Use(h.JWTAuth())
	{
		permissions.GET("", h.RequirePermission(repository.ResourceUsers, repository.ActionRead), h.ListPermissions)
	}

	audit := api.Group("/audit")
	audit.Use(h.JWTAuth())
	{
		audit.GET("/logs", h.RequirePermission(repository.ResourceUsers, repository.ActionRead), h.GetAuditLogs)
	}

	config := api.Group("/config")
	config.Use(h.JWTAuth())
	{
		config.GET("/export", h.RequirePermission(repository.ResourceClusters, repository.ActionRead), h.ExportConfig)
		config.POST("/import", h.RequirePermission(repository.ResourceClusters, repository.ActionCreate), h.ImportConfig)
	}
}
