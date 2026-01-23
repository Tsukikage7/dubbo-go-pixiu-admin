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

import { Row, Col, Card } from 'antd';
import { useTranslation } from 'react-i18next';
import { SafeECharts } from '../../components/SafeECharts';
import { useThemeStore } from '../../stores/theme';
import type { Resource, Cluster } from '../../api';

interface OverviewChartsProps {
  resources: Resource[];
  clusters: Cluster[];
}

/**
 * Overview charts component
 * Displays resource distribution and cluster type charts
 */
export function OverviewCharts({ resources, clusters }: OverviewChartsProps) {
  const { t } = useTranslation();
  const { isDark } = useThemeStore();

  // Resource distribution pie chart
  const getResourceChartOption = () => {
    const resourceTypes = resources.reduce(
      (acc, resource) => {
        const type = resource.type || 'unknown';
        acc[type] = (acc[type] || 0) + 1;
        return acc;
      },
      {} as Record<string, number>
    );

    return {
      tooltip: {
        trigger: 'item' as const,
        formatter: '{b}: {c} ({d}%)',
      },
      legend: {
        orient: 'vertical' as const,
        left: 'left',
        textStyle: {
          color: isDark ? '#fff' : '#000',
        },
      },
      series: [
        {
          name: t('overview.resourceDistribution'),
          type: 'pie' as const,
          radius: '50%',
          data: Object.entries(resourceTypes).map(([name, value]) => ({
            name,
            value,
          })),
          emphasis: {
            itemStyle: {
              shadowBlur: 10,
              shadowOffsetX: 0,
              shadowColor: 'rgba(0, 0, 0, 0.5)',
            },
          },
        },
      ],
    };
  };

  // Cluster types bar chart
  const getClusterChartOption = () => {
    const clusterTypes = clusters.reduce(
      (acc, cluster) => {
        const type = cluster.type || 'unknown';
        acc[type] = (acc[type] || 0) + 1;
        return acc;
      },
      {} as Record<string, number>
    );

    return {
      tooltip: {
        trigger: 'axis' as const,
        axisPointer: {
          type: 'shadow' as const,
        },
      },
      xAxis: {
        type: 'category' as const,
        data: Object.keys(clusterTypes),
        axisLabel: {
          color: isDark ? '#fff' : '#000',
        },
      },
      yAxis: {
        type: 'value' as const,
        axisLabel: {
          color: isDark ? '#fff' : '#000',
        },
      },
      series: [
        {
          name: t('overview.clusterTypes'),
          type: 'bar' as const,
          data: Object.values(clusterTypes),
          itemStyle: {
            color: '#1890ff',
          },
        },
      ],
    };
  };

  return (
    <Row gutter={[16, 16]} className="mt-4">
      <Col xs={24} lg={12}>
        <Card title={t('overview.resourceDistribution')} className="h-full">
          <SafeECharts
            option={getResourceChartOption()}
            style={{ height: '300px' }}
            theme={isDark ? 'dark' : undefined}
          />
        </Card>
      </Col>
      <Col xs={24} lg={12}>
        <Card title={t('overview.clusterTypes')} className="h-full">
          <SafeECharts
            option={getClusterChartOption()}
            style={{ height: '300px' }}
            theme={isDark ? 'dark' : undefined}
          />
        </Card>
      </Col>
    </Row>
  );
}
