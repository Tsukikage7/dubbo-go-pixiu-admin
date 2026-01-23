#!/bin/bash

#
# Licensed to the Apache Software Foundation (ASF) under one
# or more contributor license agreements.  See the NOTICE file
# distributed with this work for additional information
# regarding copyright ownership.  The ASF licenses this file
# to you under the Apache License, Version 2.0 (the
# "License"); you may not use this file except in compliance
# with the License.  You may obtain a copy of the License at
#
#   http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing,
# software distributed under the License is distributed on an
# "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
# KIND, either express or implied.  See the License for the
# specific language governing permissions and limitations
# under the License.
#

set -e

ETCD_ENDPOINTS="${ETCD_ENDPOINTS:-localhost:2379}"
PREFIX="/pixiu/config"

echo "Initializing etcd with test data..."
echo "ETCD endpoints: $ETCD_ENDPOINTS"
echo "Prefix: $PREFIX"

# Check if etcdctl is available
if ! command -v etcdctl &> /dev/null; then
    echo "Error: etcdctl command not found. Please install etcd client."
    echo "For macOS: brew install etcd"
    echo "For Linux: apt-get install etcd-client or yum install etcd"
    exit 1
fi

# Function to put YAML data to etcd
put_yaml() {
    local key=$1
    local value=$2
    echo "Setting $key..."
    echo "$value" | etcdctl --endpoints=$ETCD_ENDPOINTS put "$key"
}

# ========== Clusters ==========
echo ""
echo "Creating clusters..."

put_yaml "$PREFIX/clusters/user-service" 'name: "user-service"
type: Static
lb_policy: RoundRobin
endpoints:
  - ID: "user-service-0"
    socket_address:
      address: "127.0.0.1"
      port: 9001
  - ID: "user-service-1"
    socket_address:
      address: "127.0.0.1"
      port: 9002'

put_yaml "$PREFIX/clusters/order-service" 'name: "order-service"
type: Static
lb_policy: RoundRobin
endpoints:
  - ID: "order-service-0"
    socket_address:
      address: "127.0.0.1"
      port: 9101
  - ID: "order-service-1"
    socket_address:
      address: "127.0.0.1"
      port: 9102'

put_yaml "$PREFIX/clusters/product-service" 'name: "product-service"
type: Static
lb_policy: RoundRobin
endpoints:
  - ID: "product-service-0"
    socket_address:
      address: "127.0.0.1"
      port: 9201'

put_yaml "$PREFIX/clusters/dns-service" 'name: "dns-service"
type: DNS
lb_policy: RoundRobin
dns_lookup_family: V4_ONLY
endpoints:
  - ID: "dns-service-0"
    socket_address:
      address: "example.com"
      port: 80'

put_yaml "$PREFIX/clusters/eds-service" 'name: "eds-service"
type: EDS
lb_policy: LeastRequest
eds_cluster_config:
  service_name: "eds-service"'

# ========== Listeners ==========
echo ""
echo "Creating listeners..."

put_yaml "$PREFIX/listeners/http-listener" 'name: "http-listener"
address:
  socket_address:
    address: "0.0.0.0"
    port: 8888
route_config:
  routes:
    - match:
        prefix: "/"
      route:
        cluster: "default-cluster"
http_filters: []'

put_yaml "$PREFIX/listeners/grpc-listener" 'name: "grpc-listener"
address:
  socket_address:
    address: "0.0.0.0"
    port: 9999
protocol: Triple
route_config:
  routes:
    - match:
        prefix: "/"
      route:
        cluster: "default-cluster"'

# ========== Resources ==========
echo ""
echo "Creating resources..."

put_yaml "$PREFIX/resources/1" 'id: 1
type: restful
path: /api/v1/users
timeout: 30ms
description: 用户管理API
filters: []
methods: []'

put_yaml "$PREFIX/resources/2" 'id: 2
type: restful
path: /api/v1/orders
timeout: 30ms
description: 订单管理API
filters: []
methods: []'

put_yaml "$PREFIX/resources/3" 'id: 3
type: restful
path: /api/v1/products
timeout: 30ms
description: 产品管理API
filters: []
methods: []'

# ========== Methods ==========
echo ""
echo "Creating methods..."

put_yaml "$PREFIX/resources/1/method/1" 'id: 1
httpVerb: GET
resourcePath: "/api/v1/users"
enable: true
timeout: "10s"
inboundRequest:
  requestType: http'

put_yaml "$PREFIX/resources/1/method/2" 'id: 2
httpVerb: POST
resourcePath: "/api/v1/users"
enable: true
timeout: "10s"
inboundRequest:
  requestType: http'

put_yaml "$PREFIX/resources/2/method/3" 'id: 3
httpVerb: GET
resourcePath: "/api/v1/orders"
enable: true
timeout: "10s"
inboundRequest:
  requestType: http'

put_yaml "$PREFIX/resources/2/method/4" 'id: 4
httpVerb: POST
resourcePath: "/api/v1/orders"
enable: true
timeout: "10s"
inboundRequest:
  requestType: http'

put_yaml "$PREFIX/resources/3/method/5" 'id: 5
httpVerb: GET
resourcePath: "/api/v1/products"
enable: true
timeout: "10s"
inboundRequest:
  requestType: http'

# ========== Routes ==========
echo ""
echo "Creating routes..."

put_yaml "$PREFIX/routes/1" 'id: 1
name: user-api-route
listener_id: http-listener
match:
  prefix: /api/v1/users
  methods:
    - GET
    - POST
    - PUT
    - DELETE
action:
  cluster: user-service
  timeout: 30s
priority: 100
enabled: true'

put_yaml "$PREFIX/routes/2" 'id: 2
name: order-api-route
listener_id: http-listener
match:
  prefix: /api/v1/orders
  methods:
    - GET
    - POST
action:
  cluster: order-service
  timeout: 30s
priority: 90
enabled: true'

put_yaml "$PREFIX/routes/3" 'id: 3
name: product-api-route
listener_id: http-listener
match:
  prefix: /api/v1/products
  methods:
    - GET
action:
  cluster: product-service
  timeout: 30s
priority: 80
enabled: true'

put_yaml "$PREFIX/routes/4" 'id: 4
name: default-route
listener_id: http-listener
match:
  prefix: /
action:
  cluster: user-service
  timeout: 30s
priority: 1
enabled: true'

# ========== Plugin Groups ==========
echo ""
echo "Creating plugin groups..."

put_yaml "$PREFIX/pluginGroup/auth-plugins" 'groupName: "auth-plugins"
plugins:
  - name: "dgp.filter.http.auth.jwt"
    version: "1.0.0"
    priority: 100
    externalLookupName: ""
    config:
      issuer: "https://auth.example.com"
      secret: "your-jwt-secret-key"'

put_yaml "$PREFIX/pluginGroup/monitoring-plugins" 'groupName: "monitoring-plugins"
plugins:
  - name: "dgp.filter.http.accesslog"
    version: "1.0.0"
    priority: 200
    externalLookupName: ""
    config:
      format: "json"
  - name: "dgp.filter.http.prometheus"
    version: "1.0.0"
    priority: 201
    externalLookupName: ""
    config:
      port: 9090'

put_yaml "$PREFIX/pluginGroup/security-plugins" 'groupName: "security-plugins"
plugins:
  - name: "dgp.filter.http.cors"
    version: "1.0.0"
    priority: 50
    externalLookupName: ""
    config:
      allowOrigins:
        - "*"
      allowMethods:
        - GET
        - POST
        - PUT
        - DELETE
      allowHeaders:
        - "*"
  - name: "dgp.filter.http.ratelimit"
    version: "1.0.0"
    priority: 51
    externalLookupName: ""
    config:
      requests: 100
      duration: "1m"'

# ========== ID Counters ==========
echo ""
echo "Setting ID counters..."

etcdctl --endpoints=$ETCD_ENDPOINTS put "$PREFIX/methodId" "5"
etcdctl --endpoints=$ETCD_ENDPOINTS put "$PREFIX/resourceId" "3"
etcdctl --endpoints=$ETCD_ENDPOINTS put "$PREFIX/routeId" "4"

echo ""
echo "✅ etcd initialization completed successfully!"
echo ""
echo "To verify the data, run:"
echo "  etcdctl --endpoints=$ETCD_ENDPOINTS get \"$PREFIX/\" --prefix"
