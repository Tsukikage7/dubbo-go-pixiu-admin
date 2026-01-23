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
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// mockJWTConfig implements JWTConfig for testing.
type mockJWTConfig struct {
	signKey     string
	expireHours int
	issuer      string
}

func (m *mockJWTConfig) GetSignKey() string     { return m.signKey }
func (m *mockJWTConfig) GetExpireHours() int    { return m.expireHours }
func (m *mockJWTConfig) GetIssuer() string      { return m.issuer }

// mockServerConfig implements ServerConfig for testing.
type mockServerConfig struct {
	port    int
	xdsPort uint
}

func (m *mockServerConfig) GetPort() int      { return m.port }
func (m *mockServerConfig) GetXDSPort() uint  { return m.xdsPort }

func newTestHandler() *Handler {
	logger, _ := zap.NewDevelopment()
	return &Handler{
		logger: logger,
		jwtConfig: &mockJWTConfig{
			signKey:     "test-secret-key-for-testing",
			expireHours: 24,
			issuer:      "pixiu-admin-test",
		},
		serverConfig: &mockServerConfig{
			port:    18080,
			xdsPort: 18000,
		},
	}
}

func TestHandler_CreateToken(t *testing.T) {
	h := newTestHandler()

	token, err := h.createToken("testuser")
	require.NoError(t, err)
	assert.NotEmpty(t, token)

	// Verify the token can be parsed
	claims, err := h.parseToken(token)
	require.NoError(t, err)
	assert.Equal(t, "testuser", claims.Username)
}

func TestHandler_ParseToken_Valid(t *testing.T) {
	h := newTestHandler()

	// Create a valid token
	token, err := h.createToken("admin")
	require.NoError(t, err)

	// Parse it
	claims, err := h.parseToken(token)
	require.NoError(t, err)
	assert.Equal(t, "admin", claims.Username)
	assert.Equal(t, "pixiu-admin-test", claims.Issuer)
}

func TestHandler_ParseToken_Expired(t *testing.T) {
	h := newTestHandler()

	// Create an expired token
	token, err := h.createExpiredToken()
	require.NoError(t, err)

	// Wait a moment to ensure it's expired
	time.Sleep(100 * time.Millisecond)

	// Parse should fail with expired error
	_, err = h.parseToken(token)
	assert.ErrorIs(t, err, ErrTokenExpired)
}

func TestHandler_ParseToken_Malformed(t *testing.T) {
	h := newTestHandler()

	// Test with malformed token
	_, err := h.parseToken("not-a-valid-token")
	assert.ErrorIs(t, err, ErrTokenMalformed)
}

func TestHandler_ParseToken_InvalidSignature(t *testing.T) {
	h := newTestHandler()

	// Create token with different key
	claims := Claims{
		Username: "hacker",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
			Issuer:    "fake-issuer",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, _ := token.SignedString([]byte("wrong-key"))

	_, err := h.parseToken(tokenString)
	assert.Error(t, err)
}

func TestHandler_JWTAuth_MissingToken(t *testing.T) {
	h := newTestHandler()
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.GET("/test", h.JWTAuth(), func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "ok"})
	})

	// Request without Authorization header
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestHandler_JWTAuth_InvalidFormat(t *testing.T) {
	h := newTestHandler()
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.GET("/test", h.JWTAuth(), func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "ok"})
	})

	// Request with wrong format (no Bearer prefix)
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "InvalidFormat token123")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestHandler_JWTAuth_ValidToken(t *testing.T) {
	h := newTestHandler()
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.GET("/test", h.JWTAuth(), func(c *gin.Context) {
		username, _ := c.Get("username")
		c.JSON(200, gin.H{"username": username})
	})

	// Create valid token
	token, err := h.createToken("testuser")
	require.NoError(t, err)

	// Request with valid token
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "testuser")
}

func TestHandler_JWTAuth_ExpiredToken(t *testing.T) {
	h := newTestHandler()
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.GET("/test", h.JWTAuth(), func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "ok"})
	})

	// Create expired token
	token, err := h.createExpiredToken()
	require.NoError(t, err)

	// Wait a moment
	time.Sleep(100 * time.Millisecond)

	// Request with expired token
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}
