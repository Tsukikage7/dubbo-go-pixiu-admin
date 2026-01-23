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
 * Application-wide constants
 */

// ========== Storage Keys ==========
export const STORAGE_KEYS = {
  AUTH: 'pixiu-auth',
  THEME: 'pixiu-theme',
  LANGUAGE: 'pixiu-language',
} as const;

// ========== Query Keys ==========
export const QUERY_KEYS = {
  // Clusters
  clusters: ['clusters'] as const,
  cluster: (name: string) => ['cluster', name] as const,

  // Listeners
  listeners: ['listeners'] as const,
  listener: (name: string) => ['listener', name] as const,

  // Resources
  resources: ['resources'] as const,
  resource: (id: string) => ['resource', id] as const,

  // Methods
  methods: (resourceId: string) => ['methods', resourceId] as const,
  method: (resourceId: string, methodId: string) => ['method', resourceId, methodId] as const,

  // Plugin Groups
  pluginGroups: ['pluginGroups'] as const,
  pluginGroup: (name: string) => ['pluginGroup', name] as const,

  // Routes
  routes: ['routes'] as const,
  route: (id: string) => ['route', id] as const,

  // Users
  users: ['users'] as const,
  user: (id: string) => ['user', id] as const,

  // Roles
  roles: ['roles'] as const,
  role: (id: string) => ['role', id] as const,

  // Permissions
  permissions: ['permissions'] as const,
} as const;

// ========== UI Constants ==========
export const UI_CONSTANTS = {
  // Drawer widths
  DRAWER_WIDTH: {
    SMALL: 400,
    MEDIUM: 600,
    LARGE: 800,
    XLARGE: 1000,
  },

  // Modal widths
  MODAL_WIDTH: {
    SMALL: 400,
    MEDIUM: 600,
    LARGE: 800,
  },

  // Layout dimensions
  HEADER_HEIGHT: 56,
  SIDEBAR_WIDTH: 200,
  SIDEBAR_COLLAPSED_WIDTH: 64,

  // Card dimensions
  CARD_MIN_HEIGHT: 280,
  CHART_HEIGHT: 260,

  // Table pagination
  DEFAULT_PAGE_SIZE: 10,
  PAGE_SIZE_OPTIONS: [10, 20, 50, 100],
} as const;

// ========== Time Constants ==========
export const TIME_CONSTANTS = {
  // Cache durations (in milliseconds)
  CACHE_TIME: {
    SHORT: 1 * 60 * 1000,      // 1 minute
    MEDIUM: 5 * 60 * 1000,     // 5 minutes
    LONG: 30 * 60 * 1000,      // 30 minutes
    VERY_LONG: 60 * 60 * 1000, // 1 hour
  },

  // Stale time for React Query
  STALE_TIME: {
    SHORT: 30 * 1000,          // 30 seconds
    MEDIUM: 5 * 60 * 1000,     // 5 minutes
    LONG: 30 * 60 * 1000,      // 30 minutes
  },

  // Debounce/Throttle delays
  DEBOUNCE_DELAY: 300,
  THROTTLE_DELAY: 1000,
} as const;

// ========== Route Paths ==========
export const ROUTES = {
  HOME: '/',
  LOGIN: '/login',
  OVERVIEW: '/overview',
  CLUSTER: '/cluster',
  LISTENER: '/listener',
  RESOURCE: '/resource',
  PLUGIN: '/plugin',
  ROUTE: '/route',
  USER: '/user',
  ROLE: '/role',
} as const;

// ========== API Endpoints ==========
export const API_ENDPOINTS = {
  // Auth
  LOGIN: '/api/auth/login',
  LOGOUT: '/api/auth/logout',
  USER_INFO: '/api/auth/userinfo',

  // Clusters
  CLUSTERS: '/api/clusters',
  CLUSTER: (name: string) => `/api/clusters/${name}`,

  // Listeners
  LISTENERS: '/api/listeners',
  LISTENER: (name: string) => `/api/listeners/${name}`,

  // Resources
  RESOURCES: '/api/resources',
  RESOURCE: (id: string) => `/api/resources/${id}`,

  // Methods
  METHODS: '/api/methods',
  METHOD: (id: string) => `/api/methods/${id}`,

  // Plugin Groups
  PLUGIN_GROUPS: '/api/plugins',
  PLUGIN_GROUP: (name: string) => `/api/plugins/${name}`,

  // Routes
  ROUTES: '/api/routes',
  ROUTE: (id: string) => `/api/routes/${id}`,

  // Users
  USERS: '/api/users',
  USER: (id: string) => `/api/users/${id}`,

  // Roles
  ROLES: '/api/roles',
  ROLE: (id: string) => `/api/roles/${id}`,

  // Permissions
  PERMISSIONS: '/api/permissions',
} as const;

// ========== Validation Rules ==========
export const VALIDATION = {
  // Username
  USERNAME_MIN_LENGTH: 3,
  USERNAME_MAX_LENGTH: 50,

  // Password
  PASSWORD_MIN_LENGTH: 6,
  PASSWORD_MAX_LENGTH: 128,

  // Name fields
  NAME_MAX_LENGTH: 100,

  // Description
  DESCRIPTION_MAX_LENGTH: 500,

  // Port range
  PORT_MIN: 1,
  PORT_MAX: 65535,
} as const;
