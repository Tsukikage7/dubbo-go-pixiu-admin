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

package app

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	core "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
	clusterservice "github.com/envoyproxy/go-control-plane/envoy/service/cluster/v3"
	discovery "github.com/envoyproxy/go-control-plane/envoy/service/discovery/v3"
	endpointservice "github.com/envoyproxy/go-control-plane/envoy/service/endpoint/v3"
	extensionpb "github.com/envoyproxy/go-control-plane/envoy/service/extension/v3"
	listenerservice "github.com/envoyproxy/go-control-plane/envoy/service/listener/v3"
	routeservice "github.com/envoyproxy/go-control-plane/envoy/service/route/v3"
	runtimeservice "github.com/envoyproxy/go-control-plane/envoy/service/runtime/v3"
	secretservice "github.com/envoyproxy/go-control-plane/envoy/service/secret/v3"
	"github.com/envoyproxy/go-control-plane/pkg/cache/types"
	"github.com/envoyproxy/go-control-plane/pkg/cache/v3"
	"github.com/envoyproxy/go-control-plane/pkg/resource/v3"
	envoyServer "github.com/envoyproxy/go-control-plane/pkg/server/v3"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/structpb"

	adminmodel "github.com/apache/dubbo-go-pixiu-admin/internal/model"
	"github.com/apache/dubbo-go-pixiu-admin/internal/pkg"
	"github.com/apache/dubbo-go-pixiu-admin/internal/repository"
	"github.com/apache/dubbo-go-pixiu-admin/internal/xds/model"
)

const (
	grpcKeepaliveTime        = 30 * time.Second
	grpcKeepaliveTimeout     = 5 * time.Second
	grpcKeepaliveMinTime     = 30 * time.Second
	grpcMaxConcurrentStreams = 1000000

	defaultNodeID = "test-id"
)

// XDSServer represents an xDS server for serving configuration to Pixiu gateway.
type XDSServer struct {
	etcd            *repository.Etcd
	logger          *zap.Logger
	snapshot        cache.SnapshotCache
	nodeID          string
	port            uint
	instances       sync.Map // map[nodeID]*repository.PixiuInstance
	snapshotVersion uint64   // atomic counter for snapshot versions
}

// NewXDSServer creates a new xDS server.
func NewXDSServer(etcd *repository.Etcd, logger *zap.Logger, port uint) *XDSServer {
	return &XDSServer{
		etcd:   etcd,
		logger: logger,
		nodeID: defaultNodeID,
		port:   port,
	}
}

// Start starts the xDS server.
func (s *XDSServer) Start(ctx context.Context) error {
	s.snapshot = cache.NewSnapshotCache(false, cache.IDHash{}, &zapLogger{s.logger})

	snap := s.generateSnapshot()
	if err := snap.Consistent(); err != nil {
		s.logger.Error("config inconsistency", zap.Error(err))
		return err
	}

	if err := s.snapshot.SetSnapshot(ctx, s.nodeID, snap); err != nil {
		s.logger.Error("failed to set snapshot", zap.Error(err))
		return err
	}

	go s.watchConfigAndReload(ctx)

	srv := envoyServer.NewServer(ctx, s.snapshot, s.makeCallbacks(ctx))
	return s.runGRPCServer(ctx, srv)
}

// GetInstances returns all connected Pixiu instances.
func (s *XDSServer) GetInstances() []repository.PixiuInstance {
	var instances []repository.PixiuInstance
	s.instances.Range(func(key, value any) bool {
		if inst, ok := value.(*repository.PixiuInstance); ok {
			instances = append(instances, *inst)
		}
		return true
	})
	return instances
}

// GetInstanceCount returns the number of connected instances.
func (s *XDSServer) GetInstanceCount() int {
	count := 0
	s.instances.Range(func(key, value any) bool {
		count++
		return true
	})
	return count
}

func (s *XDSServer) runGRPCServer(ctx context.Context, srv envoyServer.Server) error {
	grpcOptions := []grpc.ServerOption{
		grpc.MaxConcurrentStreams(grpcMaxConcurrentStreams),
		grpc.KeepaliveParams(keepalive.ServerParameters{
			Time:    grpcKeepaliveTime,
			Timeout: grpcKeepaliveTimeout,
		}),
		grpc.KeepaliveEnforcementPolicy(keepalive.EnforcementPolicy{
			MinTime:             grpcKeepaliveMinTime,
			PermitWithoutStream: true,
		}),
	}
	grpcServer := grpc.NewServer(grpcOptions...)

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", s.port))
	if err != nil {
		return err
	}

	discovery.RegisterAggregatedDiscoveryServiceServer(grpcServer, srv)
	endpointservice.RegisterEndpointDiscoveryServiceServer(grpcServer, srv)
	clusterservice.RegisterClusterDiscoveryServiceServer(grpcServer, srv)
	routeservice.RegisterRouteDiscoveryServiceServer(grpcServer, srv)
	listenerservice.RegisterListenerDiscoveryServiceServer(grpcServer, srv)
	secretservice.RegisterSecretDiscoveryServiceServer(grpcServer, srv)
	runtimeservice.RegisterRuntimeDiscoveryServiceServer(grpcServer, srv)
	extensionpb.RegisterExtensionConfigDiscoveryServiceServer(grpcServer, srv)

	s.logger.Info("xDS management server starting", zap.Uint("port", s.port))

	return grpcServer.Serve(lis)
}

func (s *XDSServer) watchConfigAndReload(ctx context.Context) {
	ch, err := s.etcd.WatchConfig()
	if err != nil {
		s.logger.Error("failed to watch config", zap.Error(err))
		return
	}

	for {
		select {
		case <-ctx.Done():
			return
		case <-ch:
			s.logger.Info("etcd config changed, reloading snapshots for all nodes")

			snap := s.generateSnapshot()
			if err := snap.Consistent(); err != nil {
				s.logger.Error("config inconsistency on reload", zap.Error(err))
				continue
			}

			if err := s.snapshot.SetSnapshot(ctx, s.nodeID, snap); err != nil {
				s.logger.Error("failed to set snapshot for default node", zap.Error(err))
			}

			s.instances.Range(func(key, value any) bool {
				nodeID := key.(string)
				if nodeID != s.nodeID {
					if err := s.snapshot.SetSnapshot(ctx, nodeID, snap); err != nil {
						s.logger.Error("failed to set snapshot for node", zap.String("nodeID", nodeID), zap.Error(err))
					}
				}
				return true
			})

			s.logger.Info("snapshots reloaded successfully", zap.Int("instances", s.GetInstanceCount()))
		}
	}
}

func (s *XDSServer) nextVersion() string {
	version := atomic.AddUint64(&s.snapshotVersion, 1)
	return strconv.FormatUint(version, 10)
}

func (s *XDSServer) generateSnapshot() *cache.Snapshot {
	ldsResource, _ := anypb.New(s.makeListeners())
	cdsResource, _ := anypb.New(s.makeClusters())
	rdsResource, _ := anypb.New(s.makeRoutes())

	version := s.nextVersion()
	s.logger.Debug("generating snapshot", zap.String("version", version))

	snap, _ := cache.NewSnapshot(version,
		map[resource.Type][]types.Resource{
			resource.ExtensionConfigType: {
				&core.TypedExtensionConfig{
					Name:        pkg.ClusterType,
					TypedConfig: cdsResource,
				},
				&core.TypedExtensionConfig{
					Name:        pkg.ListenerType,
					TypedConfig: ldsResource,
				},
				&core.TypedExtensionConfig{
					Name:        pkg.RouterType,
					TypedConfig: rdsResource,
				},
			},
		},
	)
	return snap
}

func (s *XDSServer) makeListeners() *model.PixiuExtensionListeners {
	listeners, err := s.etcd.ListListeners()
	if err != nil {
		s.logger.Error("failed to get listeners", zap.Error(err))
		return nil
	}

	if len(listeners) == 0 {
		return nil
	}

	pbListeners := &model.PixiuExtensionListeners{}
	for _, listener := range listeners {
		protocol := model.Listener_HTTP
		if p, ok := model.Listener_Protocols_value[listener.ProtocolStr]; ok {
			protocol = model.Listener_Protocols(p)
		}

		pbListeners.Listeners = append(pbListeners.Listeners, &model.Listener{
			Name: listener.Name,
			Address: &model.Address{
				SocketAddress: &model.SocketAddress{
					Address: listener.Address.SocketAddress.Address,
					Port:    int64(listener.Address.SocketAddress.Port),
				},
				Name: listener.Address.Name,
			},
			FilterChain: s.convertFilterChain(listener.FilterChain),
			Protocol:    protocol,
		})
	}
	return pbListeners
}

func (s *XDSServer) convertFilterChain(fc adminmodel.FilterChain) *model.FilterChain {
	var pbFilters []*model.NetworkFilter
	for _, f := range fc.Filters {
		pbFilters = append(pbFilters, &model.NetworkFilter{
			Name: f.Name,
			Config: &model.NetworkFilter_Struct{
				Struct: func() *structpb.Struct {
					if f.Config == nil {
						return nil
					}
					v, err := structpb.NewStruct(f.Config)
					if err != nil {
						s.logger.Error("failed to create struct", zap.Error(err))
						return nil
					}
					return v
				}(),
			},
		})
	}

	return &model.FilterChain{
		Filters: pbFilters,
	}
}

func (s *XDSServer) makeClusters() *model.PixiuExtensionClusters {
	clusters, err := s.etcd.ListClusters()
	if err != nil {
		s.logger.Error("failed to get clusters", zap.Error(err))
		return nil
	}

	if len(clusters) == 0 {
		return nil
	}

	pbCluster := &model.PixiuExtensionClusters{}
	for _, c := range clusters {
		var endpoints []*model.Endpoint
		for i, ep := range c.Endpoints {
			endpoints = append(endpoints, &model.Endpoint{
				Id: c.Name + strconv.Itoa(i),
				Address: &model.SocketAddress{
					Address: ep.Address.Address,
					Port:    int64(ep.Address.Port),
				},
			})
		}

		pbCluster.Clusters = append(pbCluster.Clusters, &model.Cluster{
			Name:      c.Name,
			TypeStr:   c.TypeStr,
			LbStr:     string(c.LbStr),
			Endpoints: endpoints,
		})
	}

	return pbCluster
}

func (s *XDSServer) makeRoutes() *model.RouteConfiguration {
	listeners, err := s.etcd.ListListeners()
	if err != nil {
		s.logger.Error("failed to get listeners for routes", zap.Error(err))
		return nil
	}

	if len(listeners) == 0 {
		return nil
	}

	routeConfig := &model.RouteConfiguration{
		Dynamic: true,
	}

	for _, listener := range listeners {
		for _, filter := range listener.FilterChain.Filters {
			if filter.Name != pkg.HTTPConnectManagerFilter {
				continue
			}
			if filter.Config == nil {
				continue
			}

			rcRaw, ok := filter.Config["route_config"]
			if !ok {
				continue
			}
			rc, ok := rcRaw.(map[string]any)
			if !ok {
				continue
			}

			routesRaw, ok := rc["routes"]
			if !ok {
				continue
			}
			routes, ok := routesRaw.([]any)
			if !ok {
				continue
			}

			for _, routeRaw := range routes {
				route, ok := routeRaw.(map[string]any)
				if !ok {
					continue
				}

				var prefix string
				if matchRaw, ok := route["match"].(map[string]any); ok {
					if p, ok := matchRaw["prefix"].(string); ok {
						prefix = p
					}
				}

				var cluster string
				var clusterNotFoundCode int64
				if routeActionRaw, ok := route["route"].(map[string]any); ok {
					if c, ok := routeActionRaw["cluster"].(string); ok {
						cluster = c
					}
					if code, ok := routeActionRaw["cluster_not_found_response_code"].(float64); ok {
						clusterNotFoundCode = int64(code)
					}
				}

				if prefix == "" || cluster == "" {
					continue
				}

				routeConfig.Routes = append(routeConfig.Routes, &model.Router{
					Match: &model.RouterMatch{
						Prefix: prefix,
					},
					Route: &model.RouteAction{
						Cluster:                     cluster,
						ClusterNotFoundResponseCode: clusterNotFoundCode,
					},
				})
			}
		}
	}

	if len(routeConfig.Routes) == 0 {
		return nil
	}

	s.logger.Debug("extracted routes from listeners",
		zap.Int("routeCount", len(routeConfig.Routes)))

	return routeConfig
}

type zapLogger struct {
	*zap.Logger
}

func (l *zapLogger) Debugf(format string, args ...any) {
	l.Sugar().Debugf(format, args...)
}

func (l *zapLogger) Infof(format string, args ...any) {
	l.Sugar().Infof(format, args...)
}

func (l *zapLogger) Warnf(format string, args ...any) {
	l.Sugar().Warnf(format, args...)
}

func (l *zapLogger) Errorf(format string, args ...any) {
	l.Sugar().Errorf(format, args...)
}

func (s *XDSServer) makeCallbacks(ctx context.Context) *envoyServer.CallbackFuncs {
	return &envoyServer.CallbackFuncs{
		StreamClosedFunc: func(streamID int64, node *core.Node) {
			if node != nil && node.Id != "" {
				s.logger.Info("stream closed", zap.Int64("streamID", streamID), zap.String("nodeID", node.Id))
				if inst, ok := s.instances.Load(node.Id); ok {
					instance := inst.(*repository.PixiuInstance)
					instance.Status = repository.InstanceStatusDisconnected
					instance.LastSeen = time.Now()
				}
			}
		},
		StreamRequestFunc: func(streamID int64, req *discovery.DiscoveryRequest) error {
			if req.Node == nil || req.Node.Id == "" {
				return nil
			}
			s.registerOrUpdateInstance(ctx, req.Node)
			return nil
		},
		DeltaStreamClosedFunc: func(streamID int64, node *core.Node) {
			if node != nil && node.Id != "" {
				if inst, ok := s.instances.Load(node.Id); ok {
					instance := inst.(*repository.PixiuInstance)
					instance.Status = repository.InstanceStatusDisconnected
					instance.LastSeen = time.Now()
				}
			}
		},
	}
}

func (s *XDSServer) registerOrUpdateInstance(ctx context.Context, node *core.Node) {
	nodeID := node.Id
	now := time.Now()

	if _, ok := s.instances.Load(nodeID); !ok {
		instance := &repository.PixiuInstance{
			NodeID:      nodeID,
			Cluster:     node.Cluster,
			Status:      repository.InstanceStatusConnected,
			LastSeen:    now,
			ConnectedAt: now,
			Metadata:    make(map[string]string),
		}

		if node.Metadata != nil {
			for k, v := range node.Metadata.Fields {
				if sv := v.GetStringValue(); sv != "" {
					instance.Metadata[k] = sv
				}
			}
		}

		if node.Locality != nil {
			instance.Address = node.Locality.Zone
		}

		if node.UserAgentName != "" {
			instance.Version = node.UserAgentName
			if v, ok := node.UserAgentVersionType.(*core.Node_UserAgentVersion); ok {
				instance.Version += "/" + v.UserAgentVersion
			}
		}

		s.instances.Store(nodeID, instance)
		s.logger.Info("new instance connected",
			zap.String("nodeID", nodeID),
			zap.String("cluster", instance.Cluster),
			zap.String("version", instance.Version))

		snap := s.generateSnapshot()
		if err := s.snapshot.SetSnapshot(ctx, nodeID, snap); err != nil {
			s.logger.Error("failed to set snapshot for new node", zap.String("nodeID", nodeID), zap.Error(err))
		}
	} else {
		if inst, ok := s.instances.Load(nodeID); ok {
			instance := inst.(*repository.PixiuInstance)
			instance.LastSeen = now
			instance.Status = repository.InstanceStatusConnected
		}
	}
}
