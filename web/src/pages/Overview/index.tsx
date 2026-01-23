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

import { Spin } from 'antd';
import { useDocumentTitle } from '../../hooks/useDocumentTitle';
import {
  useClusterList,
  useListenerList,
  useResourceList,
  usePluginGroupList,
} from '../../api';
import { OverviewStatistics } from './OverviewStatistics';
import { OverviewCharts } from './OverviewCharts';
import { OverviewTables } from './OverviewTables';

/**
 * Overview page - Dashboard with statistics, charts, and recent data
 *
 * Refactored into smaller sub-components for better maintainability:
 * - OverviewStatistics: Statistics cards
 * - OverviewCharts: Resource and cluster charts
 * - OverviewTables: Recent resources, clusters, and listeners tables
 */
export function Overview() {
  useDocumentTitle('menu.overview');

  // Fetch data
  const { data: clusters = [], isLoading: isClustersLoading } = useClusterList();
  const { data: listeners = [], isLoading: isListenersLoading } = useListenerList();
  const { data: resources = [], isLoading: isResourcesLoading } = useResourceList();
  const { data: pluginGroups = [], isLoading: isPluginsLoading } = usePluginGroupList();

  const isLoading = isClustersLoading || isListenersLoading || isResourcesLoading || isPluginsLoading;

  if (isLoading) {
    return (
      <div style={{ textAlign: 'center', padding: '50px' }}>
        <Spin size="large" />
      </div>
    );
  }

  return (
    <div className="p-6">
      {/* Statistics Cards */}
      <OverviewStatistics
        clusterCount={clusters.length}
        listenerCount={listeners.length}
        resourceCount={resources.length}
        pluginCount={pluginGroups.length}
      />

      {/* Charts */}
      <OverviewCharts resources={resources} clusters={clusters} />

      {/* Tables */}
      <OverviewTables resources={resources} clusters={clusters} listeners={listeners} />
    </div>
  );
}
