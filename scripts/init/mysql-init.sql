--
-- Licensed to the Apache Software Foundation (ASF) under one
-- or more contributor license agreements.  See the NOTICE file
-- distributed with this work for additional information
-- regarding copyright ownership.  The ASF licenses this file
-- to you under the Apache License, Version 2.0 (the
-- "License"); you may not use this file except in compliance
-- with the License.  You may obtain a copy of the License at
--
--   http://www.apache.org/licenses/LICENSE-2.0
--
-- Unless required by applicable law or agreed to in writing,
-- software distributed under the License is distributed on an
-- "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
-- KIND, either express or implied.  See the License for the
-- specific language governing permissions and limitations
-- under the License.
--

-- Create database if not exists
CREATE DATABASE IF NOT EXISTS pixiu_admin CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

USE pixiu_admin;

-- User table
CREATE TABLE IF NOT EXISTS pixiu_user (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    username VARCHAR(50) NOT NULL,
    password VARCHAR(64) NOT NULL,
    role INT NOT NULL DEFAULT 0,
    enabled TINYINT(1) NOT NULL DEFAULT 1,
    date_created DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    date_updated DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uk_username (username)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='User table';

-- Role table
CREATE TABLE IF NOT EXISTS pixiu_role (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    role_name VARCHAR(50) NOT NULL,
    description VARCHAR(200),
    PRIMARY KEY (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='Role table';

-- User-Role relationship table
CREATE TABLE IF NOT EXISTS pixiu_user_role (
    user_id BIGINT UNSIGNED NOT NULL,
    role_id BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (user_id, role_id),
    KEY idx_user_id (user_id),
    KEY idx_role_id (role_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='User-Role relationship';

-- Permission table
CREATE TABLE IF NOT EXISTS pixiu_permission (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    resource VARCHAR(50) NOT NULL,
    action VARCHAR(20) NOT NULL,
    PRIMARY KEY (id),
    KEY idx_resource_action (resource, action)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='Permission table';

-- Role-Permission relationship table
CREATE TABLE IF NOT EXISTS pixiu_role_permission (
    role_id BIGINT UNSIGNED NOT NULL,
    permission_id BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (role_id, permission_id),
    KEY idx_role_id (role_id),
    KEY idx_permission_id (permission_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='Role-Permission relationship';

-- Insert default admin user (username: admin, password: admin)
-- Password is bcrypt hash (cost 10) of 'admin'
INSERT INTO pixiu_user (username, password, role, enabled)
VALUES ('admin', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 1, 1)
ON DUPLICATE KEY UPDATE username=username;

-- Insert default roles
INSERT INTO pixiu_role (id, role_name, description) VALUES
(1, 'admin', 'Administrator with full access'),
(2, 'developer', 'Developer with read and write access'),
(3, 'viewer', 'Viewer with read-only access')
ON DUPLICATE KEY UPDATE role_name=VALUES(role_name);

-- Insert default permissions
INSERT INTO pixiu_permission (resource, action) VALUES
-- Clusters
('clusters', 'create'),
('clusters', 'read'),
('clusters', 'update'),
('clusters', 'delete'),
-- Listeners
('listeners', 'create'),
('listeners', 'read'),
('listeners', 'update'),
('listeners', 'delete'),
-- Resources
('resources', 'create'),
('resources', 'read'),
('resources', 'update'),
('resources', 'delete'),
-- Methods
('methods', 'create'),
('methods', 'read'),
('methods', 'update'),
('methods', 'delete'),
-- Plugins
('plugins', 'create'),
('plugins', 'read'),
('plugins', 'update'),
('plugins', 'delete'),
-- Users
('users', 'create'),
('users', 'read'),
('users', 'update'),
('users', 'delete')
ON DUPLICATE KEY UPDATE resource=VALUES(resource);

-- Assign all permissions to admin role
INSERT INTO pixiu_role_permission (role_id, permission_id)
SELECT 1, id FROM pixiu_permission
ON DUPLICATE KEY UPDATE role_id=VALUES(role_id);

-- Assign read permissions to viewer role
INSERT INTO pixiu_role_permission (role_id, permission_id)
SELECT 3, id FROM pixiu_permission WHERE action = 'read'
ON DUPLICATE KEY UPDATE role_id=VALUES(role_id);

-- Assign read and write permissions (except users) to developer role
INSERT INTO pixiu_role_permission (role_id, permission_id)
SELECT 2, id FROM pixiu_permission WHERE resource != 'users'
ON DUPLICATE KEY UPDATE role_id=VALUES(role_id);
