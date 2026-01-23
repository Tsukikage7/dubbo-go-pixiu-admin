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

// Package pkg provides common utilities, constants, and response helpers.
package pkg

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	perrors "github.com/pkg/errors"
	"gopkg.in/yaml.v2"
)

// ==================== Constants ====================

// Filter constants
const (
	HTTPConnectManagerFilter = "dgp.filter.httpconnectionmanager"
	GRPCConnectManagerFilter = "dgp.filter.grpcconnectionmanager"
	// TODO: Pending refactor, move network.grpcconnectionmanager and network.dubboconnectionmanager into common
	GRPCProxyConnectionFilter = "dgp.filter.network.grpcconnectionmanager"
	DubboConnectManagerFilter = "dgp.filter.network.dubboconnectionmanager"

	HTTPAuthorityFilter        = "dgp.filter.http.authority"
	HTTPProxyFilter            = "dgp.filter.http.httpproxy"
	HTTPHeaderFilter           = "dgp.filter.http.header"
	HTTPHostFilter             = "dgp.filter.http.host"
	HTTPMetricFilter           = "dgp.filter.http.metric"
	HTTPRecoveryFilter         = "dgp.filter.http.recovery"
	HTTPResponseFilter         = "dgp.filter.http.response"
	HTTPAccessLogFilter        = "dgp.filter.http.accesslog"
	HTTPRateLimitFilter        = "dgp.filter.http.ratelimit"
	HTTPGrpcProxyFilter        = "dgp.filter.http.grpcproxy"
	HTTPDubboProxyFilter       = "dgp.filter.http.dubboproxy"
	HTTPDirectDubboProxyFilter = "dgp.filter.http.directdubboproxy"
	HTTPApiConfigFilter        = "dgp.filter.http.apiconfig"
	HTTPTimeoutFilter          = "dgp.filter.http.timeout"
	TracingFilter              = "dgp.filters.tracing"
	HTTPWasmFilter             = "dgp.filter.http.webassembly"
	HTTPCircuitBreakerFilter   = "dgp.filter.http.circuitbreaker"
	HTTPAuthJwtFilter          = "dgp.filter.http.auth.jwt"
	HTTPMCPAuthFilter          = "dgp.filter.http.auth.mcp"
	HTTPCorsFilter             = "dgp.filter.http.cors"
	HTTPCsrfFilter             = "dgp.filter.http.csrf"
	HTTPProxyRewriteFilter     = "dgp.filter.http.proxyrewrite"
	HTTPLoadBalanceFilter      = "dgp.filter.http.loadbalance"
	HTTPEventFilter            = "dgp.filter.http.event"
	HTTPTrafficFilter          = "dgp.filter.http.traffic"
	HTTPPrometheusMetricFilter = "dgp.filter.http.prometheusmetric"
	HTTPFailInjectFilter       = "dgp.filter.http.faultinjection"
	HTTPAuthOPAFilter          = "dgp.filter.http.opa"

	DubboHttpFilter  = "dgp.filter.dubbo.http"
	DubboProxyFilter = "dgp.filter.dubbo.proxy"
	GRPCProxyFilter  = "dgp.filter.grpc.proxy"

	LLMProxyFilter     = "dgp.filter.llm.proxy"
	LLMTokenizerFilter = "dgp.filter.llm.tokenizer"

	MCPServerFilter = "dgp.filter.mcp.mcpserver"
)

// Adapter constants
const (
	SpringCloudAdapter         = "dgp.adapter.springcloud"
	DubboRegistryCenterAdapter = "dgp.adapter.dubboregistrycenter"
	LLMRegistryCenterAdapter   = "dgp.adapter.llmregistrycenter"
	McpServerAdapter           = "dgp.adapter.mcpserver"
)

// Config key constants
const (
	ConfigPathKey    = "config"
	ApiConfigPathKey = "api-config"
	LogConfigPathKey = "log-config"
	LogLevelKey      = "log-level"
	LimitCpusKey     = "limit-cpus"
	LogFormatKey     = "log-format"
)

// MQ type constants
const (
	MQTypeKafka    = "kafka"
	MQTypeRocketMQ = "rocketmq"
)

// Dubbo metadata constants
const (
	ApplicationKey = "application"
	AppVersionKey  = "app.version"
	ClusterKey     = "cluster"
	GroupKey       = "group"
	VersionKey     = "version"
	InterfaceKey   = "interface"
	MethodsKey     = "methods"
	NameKey        = "name"
	RetriesKey     = "retries"
)

// Request type constants
const (
	DubboRequest = "dubbo"
	HTTPRequest  = "http"
	GRPCRequest  = "grpc"
)

// xDS resource type constants
const (
	ResourceTypePrefix = "dubbo-go.pixiu"
	ClusterType        = ResourceTypePrefix + "/v1/discovery:cluster"
	ListenerType       = ResourceTypePrefix + "/v1/discovery:listener"
	EndpointType       = ResourceTypePrefix + "/v1/discovery:endpoint"
	RouterType         = ResourceTypePrefix + "/v1/discovery:route"
	RuntimeType        = ResourceTypePrefix + "/v1/discovery:runtime"
)

// ==================== i18n ====================

// Language constants
const (
	LangEnglish = "en"
	LangChinese = "zh"
)

// Message key constants
const (
	// Cluster operations
	MsgClusterCreated = "cluster.created"
	MsgClusterUpdated = "cluster.updated"
	MsgClusterDeleted = "cluster.deleted"

	// Listener operations
	MsgListenerCreated = "listener.created"
	MsgListenerUpdated = "listener.updated"
	MsgListenerDeleted = "listener.deleted"

	// Resource operations
	MsgResourceCreated = "resource.created"
	MsgResourceUpdated = "resource.updated"
	MsgResourceDeleted = "resource.deleted"

	// Method operations
	MsgMethodCreated = "method.created"
	MsgMethodUpdated = "method.updated"
	MsgMethodDeleted = "method.deleted"

	// Plugin operations
	MsgPluginCreated = "plugin.created"
	MsgPluginUpdated = "plugin.updated"
	MsgPluginDeleted = "plugin.deleted"

	// User operations
	MsgUserRegistered  = "user.registered"
	MsgUserCreated     = "user.created"
	MsgPasswordChanged = "user.password_changed"
	MsgUserNotAdmin    = "user.not_admin"
	MsgUserIsAdmin     = "user.is_admin"
	MsgLoginSuccess    = "user.login_success"
	MsgLogoutSuccess   = "user.logout_success"
	MsgUserUpdated     = "user.updated"
	MsgUserDeleted     = "user.deleted"
	MsgPasswordReset   = "user.password_reset"
	MsgRoleAssigned    = "user.role_assigned"

	// Role operations
	MsgRoleCreated            = "role.created"
	MsgRoleUpdated            = "role.updated"
	MsgRoleDeleted            = "role.deleted"
	MsgRolePermissionsUpdated = "role.permissions_updated"

	// Authentication
	MsgTokenMissing     = "auth.token_missing"
	MsgTokenExpired     = "auth.token_expired"
	MsgNotAuthenticated = "auth.not_authenticated"
	MsgPermissionDenied = "auth.permission_denied"
	MsgCheckPermFailed  = "auth.check_permission_failed"

	// System errors
	MsgXDSNotInitialized = "error.xds_not_init"

	// Validation errors
	MsgInvalidParams = "error.invalid_params"
)

// messages contains all translations organized by language
var messages = map[string]map[string]string{
	LangEnglish: {
		MsgClusterCreated:         "cluster created successfully",
		MsgClusterUpdated:         "cluster updated successfully",
		MsgClusterDeleted:         "cluster deleted successfully",
		MsgListenerCreated:        "listener created successfully",
		MsgListenerUpdated:        "listener updated successfully",
		MsgListenerDeleted:        "listener deleted successfully",
		MsgResourceCreated:        "resource created successfully",
		MsgResourceUpdated:        "resource updated successfully",
		MsgResourceDeleted:        "resource deleted successfully",
		MsgMethodCreated:          "method created successfully",
		MsgMethodUpdated:          "method updated successfully",
		MsgMethodDeleted:          "method deleted successfully",
		MsgPluginCreated:          "plugin group created successfully",
		MsgPluginUpdated:          "plugin group updated successfully",
		MsgPluginDeleted:          "plugin group deleted successfully",
		MsgUserRegistered:         "register successfully, please login",
		MsgUserCreated:            "user created successfully",
		MsgPasswordChanged:        "password changed successfully",
		MsgUserNotAdmin:           "user is not an admin",
		MsgUserIsAdmin:            "user is admin",
		MsgLoginSuccess:           "login successful",
		MsgLogoutSuccess:          "logout successful",
		MsgUserUpdated:            "user updated successfully",
		MsgUserDeleted:            "user deleted successfully",
		MsgPasswordReset:          "password reset successfully",
		MsgRoleAssigned:           "role assigned successfully",
		MsgRoleCreated:            "role created successfully",
		MsgRoleUpdated:            "role updated successfully",
		MsgRoleDeleted:            "role deleted successfully",
		MsgRolePermissionsUpdated: "role permissions updated successfully",
		MsgTokenMissing:           "request does not carry token",
		MsgTokenExpired:           "token has expired, please login again",
		MsgNotAuthenticated:       "user not authenticated",
		MsgPermissionDenied:       "permission denied",
		MsgCheckPermFailed:        "failed to check permission",
		MsgXDSNotInitialized:      "xDS server not initialized",
		MsgInvalidParams:          "invalid request parameters",
	},
	LangChinese: {
		MsgClusterCreated:         "集群创建成功",
		MsgClusterUpdated:         "集群更新成功",
		MsgClusterDeleted:         "集群删除成功",
		MsgListenerCreated:        "监听器创建成功",
		MsgListenerUpdated:        "监听器更新成功",
		MsgListenerDeleted:        "监听器删除成功",
		MsgResourceCreated:        "资源创建成功",
		MsgResourceUpdated:        "资源更新成功",
		MsgResourceDeleted:        "资源删除成功",
		MsgMethodCreated:          "方法创建成功",
		MsgMethodUpdated:          "方法更新成功",
		MsgMethodDeleted:          "方法删除成功",
		MsgPluginCreated:          "插件组创建成功",
		MsgPluginUpdated:          "插件组更新成功",
		MsgPluginDeleted:          "插件组删除成功",
		MsgUserRegistered:         "注册成功，请登录",
		MsgUserCreated:            "用户创建成功",
		MsgPasswordChanged:        "密码修改成功",
		MsgUserNotAdmin:           "用户不是管理员",
		MsgUserIsAdmin:            "用户是管理员",
		MsgLoginSuccess:           "登录成功",
		MsgLogoutSuccess:          "退出登录成功",
		MsgUserUpdated:            "用户更新成功",
		MsgUserDeleted:            "用户删除成功",
		MsgPasswordReset:          "密码重置成功",
		MsgRoleAssigned:           "角色分配成功",
		MsgRoleCreated:            "角色创建成功",
		MsgRoleUpdated:            "角色更新成功",
		MsgRoleDeleted:            "角色删除成功",
		MsgRolePermissionsUpdated: "角色权限更新成功",
		MsgTokenMissing:           "请求未携带令牌",
		MsgTokenExpired:           "令牌已过期，请重新登录",
		MsgNotAuthenticated:       "用户未认证",
		MsgPermissionDenied:       "权限不足",
		MsgCheckPermFailed:        "权限检查失败",
		MsgXDSNotInitialized:      "xDS 服务器未初始化",
		MsgInvalidParams:          "无效的请求参数",
	},
}

// T translates a message key to the specified language.
func T(lang, key string) string {
	if msgs, ok := messages[lang]; ok {
		if msg, ok := msgs[key]; ok {
			return msg
		}
	}
	if msgs, ok := messages[LangEnglish]; ok {
		if msg, ok := msgs[key]; ok {
			return msg
		}
	}
	return key
}

// ParseAcceptLanguage parses the Accept-Language header and returns the preferred language.
func ParseAcceptLanguage(header string) string {
	if header == "" {
		return LangEnglish
	}
	lower := strings.ToLower(header)
	if strings.Contains(lower, "zh") {
		return LangChinese
	}
	return LangEnglish
}

// ==================== Errors ====================

// ErrorCode defines error code type
type ErrorCode int

const (
	CodeSuccess       ErrorCode = 0
	CodeInternalError ErrorCode = -1
	CodeInvalidParams ErrorCode = -2
	CodeNotFound      ErrorCode = -3

	CodeUnauthorized    ErrorCode = 401
	CodeForbidden       ErrorCode = 403
	CodeTokenExpired    ErrorCode = 4011
	CodeInvalidToken    ErrorCode = 4012
	CodeInvalidPassword ErrorCode = 4013

	CodeAlreadyExists    ErrorCode = 5001
	CodeDependencyExists ErrorCode = 5002
	CodeInvalidState     ErrorCode = 5003
)

// AppError represents an application error.
type AppError struct {
	Code    ErrorCode
	Message string
	Err     error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%d] %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("[%d] %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error {
	return e.Err
}

// NewError creates a new application error.
func NewError(code ErrorCode, message string) *AppError {
	return &AppError{Code: code, Message: message}
}

// WrapError wraps an error.
func WrapError(code ErrorCode, message string, err error) *AppError {
	return &AppError{Code: code, Message: message, Err: err}
}

// Predefined errors
var (
	ErrInternalError    = NewError(CodeInternalError, "internal server error")
	ErrInvalidParams    = NewError(CodeInvalidParams, "invalid parameters")
	ErrNotFound         = NewError(CodeNotFound, "resource not found")
	ErrUnauthorized     = NewError(CodeUnauthorized, "unauthorized")
	ErrForbidden        = NewError(CodeForbidden, "forbidden")
	ErrTokenExpired     = NewError(CodeTokenExpired, "token expired")
	ErrInvalidToken     = NewError(CodeInvalidToken, "invalid token")
	ErrInvalidPassword  = NewError(CodeInvalidPassword, "invalid password")
	ErrAlreadyExists    = NewError(CodeAlreadyExists, "resource already exists")
	ErrDependencyExists = NewError(CodeDependencyExists, "dependency exists")
	ErrInvalidState     = NewError(CodeInvalidState, "invalid state")

	ErrUserNotFound          = NewError(CodeNotFound, "user not found")
	ErrUserAlreadyExists     = NewError(CodeAlreadyExists, "user already exists")
	ErrRoleNotFound          = NewError(CodeNotFound, "role not found")
	ErrRoleAlreadyExists     = NewError(CodeAlreadyExists, "role already exists")
	ErrClusterNotFound       = NewError(CodeNotFound, "cluster not found")
	ErrClusterAlreadyExists  = NewError(CodeAlreadyExists, "cluster already exists")
	ErrListenerNotFound      = NewError(CodeNotFound, "listener not found")
	ErrListenerAlreadyExists = NewError(CodeAlreadyExists, "listener already exists")
	ErrResourceNotFound      = NewError(CodeNotFound, "resource not found")
	ErrResourceAlreadyExists = NewError(CodeAlreadyExists, "resource already exists")
)

// IsError checks if errors match.
func IsError(err, target error) bool {
	return errors.Is(err, target)
}

// AsError tries to convert error to specified type.
func AsError(err error, target interface{}) bool {
	return errors.As(err, target)
}

// GetErrorCode gets error code.
func GetErrorCode(err error) ErrorCode {
	var appErr *AppError
	if AsError(err, &appErr) {
		return appErr.Code
	}
	return CodeInternalError
}

// ==================== Response ====================

// Response represents the standard API response structure.
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// getLang returns the language from the context.
func getLang(c *gin.Context) string {
	if lang, exists := c.Get("lang"); exists {
		if l, ok := lang.(string); ok {
			return l
		}
	}
	return LangEnglish
}

// Success returns a successful response with data.
func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{Code: 0, Message: "success", Data: data})
}

// SuccessMessage returns a successful response with a message.
func SuccessMessage(c *gin.Context, message string) {
	c.JSON(http.StatusOK, Response{Code: 0, Message: message})
}

// SuccessMessageI18n returns a successful response with an i18n message.
func SuccessMessageI18n(c *gin.Context, key string) {
	c.JSON(http.StatusOK, Response{Code: 0, Message: T(getLang(c), key)})
}

// Error returns an error response with the error message.
func Error(c *gin.Context, err error) {
	c.JSON(http.StatusBadRequest, Response{Code: -1, Message: err.Error()})
}

// ErrorMessage returns an error response with a custom message.
func ErrorMessage(c *gin.Context, message string) {
	c.JSON(http.StatusBadRequest, Response{Code: -1, Message: message})
}

// ErrorMessageI18n returns an error response with an i18n message.
func ErrorMessageI18n(c *gin.Context, key string) {
	c.JSON(http.StatusBadRequest, Response{Code: -1, Message: T(getLang(c), key)})
}

// ErrorWithCode returns an error response with a custom HTTP status code.
func ErrorWithCode(c *gin.Context, code int, message string) {
	c.JSON(code, Response{Code: -1, Message: message})
}

// ErrorWithCodeI18n returns an error response with a custom HTTP status code and i18n message.
func ErrorWithCodeI18n(c *gin.Context, code int, key string) {
	c.JSON(code, Response{Code: -1, Message: T(getLang(c), key)})
}

// Unauthorized returns an unauthorized response.
func Unauthorized(c *gin.Context, message string) {
	c.JSON(http.StatusUnauthorized, Response{Code: -1, Message: message})
	c.Abort()
}

// UnauthorizedI18n returns an unauthorized response with an i18n message.
func UnauthorizedI18n(c *gin.Context, key string) {
	c.JSON(http.StatusUnauthorized, Response{Code: -1, Message: T(getLang(c), key)})
	c.Abort()
}

// Forbidden returns a forbidden response.
func Forbidden(c *gin.Context, message string) {
	c.JSON(http.StatusForbidden, Response{Code: -1, Message: message})
	c.Abort()
}

// ForbiddenI18n returns a forbidden response with an i18n message.
func ForbiddenI18n(c *gin.Context, key string) {
	c.JSON(http.StatusForbidden, Response{Code: -1, Message: T(getLang(c), key)})
	c.Abort()
}

// ==================== YAML Utilities ====================

// UnmarshalYMLConfig unmarshals a YAML config file.
func UnmarshalYMLConfig(path string, out interface{}) error {
	if path == "" {
		return perrors.Errorf("path is empty")
	}
	if !filepath.IsAbs(path) {
		wd, err := os.Getwd()
		if err != nil {
			return perrors.Wrap(err, "failed to get working directory")
		}
		path = filepath.Join(wd, path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return perrors.Wrapf(err, "failed to read file: %s", path)
	}
	if err := yaml.Unmarshal(data, out); err != nil {
		return perrors.Wrapf(err, "failed to unmarshal yaml from: %s", path)
	}
	return nil
}

// UnmarshalYML unmarshals a YAML byte slice.
func UnmarshalYML(data []byte, out interface{}) error {
	return yaml.Unmarshal(data, out)
}

// MarshalYML serializes the value into YAML.
func MarshalYML(in interface{}) ([]byte, error) {
	return yaml.Marshal(in)
}

// ==================== Middleware ====================

// PermissionChecker is an interface for checking user permissions.
type PermissionChecker interface {
	HasPermission(username, resource, action string) (bool, error)
}

// Language returns a middleware that parses Accept-Language header.
func Language() gin.HandlerFunc {
	return func(c *gin.Context) {
		acceptLang := c.GetHeader("Accept-Language")
		lang := ParseAcceptLanguage(acceptLang)
		c.Set("lang", lang)
		c.Next()
	}
}
