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

/**
 * Standardized API response type definitions
 */

// Error code enumeration
export enum ErrorCode {
  // Success
  SUCCESS = 0,

  // General errors
  INTERNAL_ERROR = -1,
  INVALID_PARAMS = -2,
  NOT_FOUND = -3,

  // Authentication/Authorization errors (4xx)
  UNAUTHORIZED = 401,
  FORBIDDEN = 403,
  TOKEN_EXPIRED = 4011,
  INVALID_TOKEN = 4012,
  INVALID_PASSWORD = 4013,

  // Business errors (5xx)
  ALREADY_EXISTS = 5001,
  DEPENDENCY_EXISTS = 5002,
  INVALID_STATE = 5003,
}

// API response base structure
export interface ApiResponse<T = unknown> {
  code: number
  message?: string
  data?: T
  requestId?: string
  timestamp: number
}

// Pagination data structure
export interface PageData<T = unknown> {
  list: T[]
  total: number
  page: number
  pageSize: number
  totalPages: number
}

// Paginated response
export type PageResponse<T = unknown> = ApiResponse<PageData<T>>

// User information
export interface UserInfo {
  id: number
  username: string
  email?: string
  role?: string
  enabled: boolean
  createdAt?: string
  updatedAt?: string
}

// Role information
export interface Role {
  id: number
  roleName: string
  description?: string
  createdAt?: string
  updatedAt?: string
}

// Permission information
export interface Permission {
  id: number
  resource: string
  action: string
  description?: string
}

// Cluster configuration
export interface ClusterConfig {
  name: string
  type: string
  endpoints: string[]
  healthCheck?: {
    protocol: string
    timeout: string
    interval: string
    healthyThreshold: number
    unhealthyThreshold: number
  }
  loadBalance?: {
    strategy: string
  }
}

// Listener configuration
export interface ListenerConfig {
  name: string
  protocol: string
  address: string
  port: number
  config?: Record<string, unknown>
}

// API resource mapping configuration
export interface ResourceConfig {
  id: string
  path: string
  methods: string[]
  clusterId: string
}

// Plugin group configuration
export interface PluginGroupConfig {
  name: string
  plugins: Array<{
    name: string
    config?: Record<string, unknown>
  }>
}

// Error information
export interface ErrorInfo {
  code: number
  message: string
  requestId?: string
  timestamp?: number
}

// Login request
export interface LoginRequest {
  username: string
  password: string
}

// Login response
export interface LoginResponse {
  token: string
  username: string
}

// Change password request
export interface ChangePasswordRequest {
  oldPassword: string
  newPassword: string
}

// Create user request
export interface CreateUserRequest {
  username: string
  password: string
  email?: string
  roleId?: number
  enabled?: boolean
}

// Update user request
export interface UpdateUserRequest {
  id: number
  email?: string
  roleId?: number
  enabled?: boolean
}

// Create role request
export interface CreateRoleRequest {
  roleName: string
  description?: string
}

// Update role permissions request
export interface UpdateRolePermissionsRequest {
  roleId: number
  permissionIds: number[]
}
