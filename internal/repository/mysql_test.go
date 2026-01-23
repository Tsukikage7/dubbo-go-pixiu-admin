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

package repository

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHashPassword(t *testing.T) {
	password := "test-password-123"

	hash, err := hashPassword(password)
	require.NoError(t, err)
	assert.NotEmpty(t, hash)
	assert.Len(t, hash, 60) // bcrypt hash is always 60 characters
}

func TestHashPassword_DifferentHashes(t *testing.T) {
	password := "same-password"

	hash1, err := hashPassword(password)
	require.NoError(t, err)

	hash2, err := hashPassword(password)
	require.NoError(t, err)

	// Same password should produce different hashes (due to salt)
	assert.NotEqual(t, hash1, hash2)
}

func TestCheckPassword_Valid(t *testing.T) {
	password := "correct-password"

	hash, err := hashPassword(password)
	require.NoError(t, err)

	// Correct password should return true
	assert.True(t, checkPassword(password, hash))
}

func TestCheckPassword_Invalid(t *testing.T) {
	password := "correct-password"
	wrongPassword := "wrong-password"

	hash, err := hashPassword(password)
	require.NoError(t, err)

	// Wrong password should return false
	assert.False(t, checkPassword(wrongPassword, hash))
}

func TestCheckPassword_EmptyPassword(t *testing.T) {
	hash, err := hashPassword("some-password")
	require.NoError(t, err)

	// Empty password should return false
	assert.False(t, checkPassword("", hash))
}

func TestCheckPassword_InvalidHash(t *testing.T) {
	// Invalid hash format should return false
	assert.False(t, checkPassword("password", "invalid-hash"))
}

func TestMySQLConfig(t *testing.T) {
	config := MySQLConfig{
		Host:     "localhost",
		Port:     3306,
		Username: "root",
		Password: "password",
		Database: "test_db",
	}

	assert.Equal(t, "localhost", config.Host)
	assert.Equal(t, 3306, config.Port)
	assert.Equal(t, "root", config.Username)
	assert.Equal(t, "password", config.Password)
	assert.Equal(t, "test_db", config.Database)
}
