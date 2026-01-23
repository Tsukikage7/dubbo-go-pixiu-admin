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
	"time"

	"github.com/stretchr/testify/assert"
)

func TestPixiuInstance(t *testing.T) {
	now := time.Now()
	instance := PixiuInstance{
		NodeID:      "node-1",
		Address:     "127.0.0.1:8888",
		Cluster:     "pixiu-cluster",
		Version:     "1.0.0",
		Metadata:    map[string]string{"env": "test"},
		Status:      "connected",
		LastSeen:    now,
		ConnectedAt: now,
	}

	assert.Equal(t, "node-1", instance.NodeID)
	assert.Equal(t, "127.0.0.1:8888", instance.Address)
	assert.Equal(t, "pixiu-cluster", instance.Cluster)
	assert.Equal(t, "1.0.0", instance.Version)
	assert.Equal(t, "test", instance.Metadata["env"])
	assert.Equal(t, "connected", instance.Status)
	assert.Equal(t, now, instance.LastSeen)
	assert.Equal(t, now, instance.ConnectedAt)
}

