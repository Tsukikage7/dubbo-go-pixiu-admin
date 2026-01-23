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

import { Row, Col, Card, Statistic, Spin, Table, Tag, Progress, Badge, Space, Typography } from 'antd';
import {
  CheckCircleOutlined,
  CloseCircleOutlined,
  WarningOutlined,
  ClockCircleOutlined,
  CloudServerOutlined,
  DatabaseOutlined,
  ThunderboltOutlined,
  ApiOutlined,
} from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import { useHealth, useMetrics } from '../api';
import { useDocumentTitle } from '../hooks/useDocumentTitle';
import type { ColumnsType } from 'antd/es/table';
import type { ComponentHealth } from '../api';

const { Text, Title } = Typography;

// Status icon mapping
const getStatusIcon = (status: string) => {
  switch (status) {
    case 'healthy':
      return <CheckCircleOutlined style={{ color: '#52c41a', fontSize: 24 }} />;
    case 'unhealthy':
      return <CloseCircleOutlined style={{ color: '#ff4d4f', fontSize: 24 }} />;
    case 'degraded':
      return <WarningOutlined style={{ color: '#faad14', fontSize: 24 }} />;
    default:
      return <ClockCircleOutlined style={{ color: '#1890ff', fontSize: 24 }} />;
  }
};

// Status tag color mapping
const getStatusTagColor = (status: string) => {
  switch (status) {
    case 'healthy':
      return 'success';
    case 'unhealthy':
      return 'error';
    case 'degraded':
      return 'warning';
    default:
      return 'default';
  }
};

// Component icon mapping
const getComponentIcon = (name: string) => {
  switch (name.toLowerCase()) {
    case 'etcd':
      return <DatabaseOutlined />;
    case 'mysql':
      return <DatabaseOutlined />;
    case 'memory':
      return <ThunderboltOutlined />;
    case 'gateway_instances':
      return <CloudServerOutlined />;
    default:
      return <ApiOutlined />;
  }
};

export function Health() {
  const { t } = useTranslation();
  useDocumentTitle('menu.health');

  const { data: health, isLoading: isHealthLoading } = useHealth();
  const { data: metrics, isLoading: isMetricsLoading } = useMetrics();

  const isLoading = isHealthLoading || isMetricsLoading;

  // Component table columns
  const componentColumns: ColumnsType<ComponentHealth> = [
    {
      title: t('health.component'),
      dataIndex: 'name',
      key: 'name',
      render: (name: string) => (
        <Space>
          {getComponentIcon(name)}
          <Text strong style={{ textTransform: 'capitalize' }}>
            {name.replace(/_/g, ' ')}
          </Text>
        </Space>
      ),
    },
    {
      title: t('health.status'),
      dataIndex: 'status',
      key: 'status',
      render: (status: string) => (
        <Tag color={getStatusTagColor(status)}>{status.toUpperCase()}</Tag>
      ),
    },
    {
      title: t('health.latency'),
      dataIndex: 'latencyMs',
      key: 'latencyMs',
      render: (latency: number | undefined) => (
        latency !== undefined ? `${latency} ms` : '-'
      ),
    },
    {
      title: t('health.message'),
      dataIndex: 'message',
      key: 'message',
      render: (message: string | undefined) => message || '-',
    },
  ];

  if (isLoading) {
    return (
      <div style={{ textAlign: 'center', padding: '50px' }}>
        <Spin size="large" />
      </div>
    );
  }

  const overallStatus = health?.status || 'unknown';
  const memoryPercent = metrics ? (metrics.memory_alloc_mb / metrics.memory_sys_mb) * 100 : 0;

  return (
    <div style={{ padding: '24px' }}>
      {/* Overall Status */}
      <Card style={{ marginBottom: 24 }}>
        <Row align="middle" gutter={24}>
          <Col>{getStatusIcon(overallStatus)}</Col>
          <Col flex="auto">
            <Title level={4} style={{ margin: 0 }}>
              {t('health.systemStatus')}
            </Title>
            <Space>
              <Badge
                status={overallStatus === 'healthy' ? 'success' : overallStatus === 'degraded' ? 'warning' : 'error'}
                text={
                  <Text type={overallStatus === 'healthy' ? 'success' : overallStatus === 'degraded' ? 'warning' : 'danger'}>
                    {overallStatus.toUpperCase()}
                  </Text>
                }
              />
              {health?.uptime && (
                <Text type="secondary">
                  {t('health.uptime')}: {health.uptime}
                </Text>
              )}
              {health?.version && (
                <Text type="secondary">
                  {t('health.version')}: {health.version}
                </Text>
              )}
            </Space>
          </Col>
        </Row>
      </Card>

      {/* Metrics Cards */}
      <Row gutter={[16, 16]} style={{ marginBottom: 24 }}>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title={t('health.totalRequests')}
              value={metrics?.total_requests || 0}
              prefix={<ApiOutlined />}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title={t('health.totalErrors')}
              value={metrics?.total_errors || 0}
              valueStyle={{ color: metrics?.total_errors ? '#ff4d4f' : '#52c41a' }}
              prefix={<WarningOutlined />}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title={t('health.errorRate')}
              value={metrics?.error_rate || 0}
              precision={2}
              suffix="%"
              valueStyle={{ color: (metrics?.error_rate || 0) > 5 ? '#ff4d4f' : '#52c41a' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title={t('health.connectedInstances')}
              value={metrics?.connected_instances || 0}
              prefix={<CloudServerOutlined />}
            />
          </Card>
        </Col>
      </Row>

      {/* System Resources */}
      <Row gutter={[16, 16]} style={{ marginBottom: 24 }}>
        <Col xs={24} lg={12}>
          <Card title={t('health.memoryUsage')}>
            <Row gutter={16}>
              <Col span={12}>
                <Statistic
                  title={t('health.allocated')}
                  value={metrics?.memory_alloc_mb || 0}
                  precision={2}
                  suffix="MB"
                />
              </Col>
              <Col span={12}>
                <Statistic
                  title={t('health.system')}
                  value={metrics?.memory_sys_mb || 0}
                  precision={2}
                  suffix="MB"
                />
              </Col>
            </Row>
            <Progress
              percent={Math.round(memoryPercent)}
              status={memoryPercent > 80 ? 'exception' : 'normal'}
              style={{ marginTop: 16 }}
            />
          </Card>
        </Col>
        <Col xs={24} lg={12}>
          <Card title={t('health.runtime')}>
            <Row gutter={16}>
              <Col span={8}>
                <Statistic
                  title={t('health.goroutines')}
                  value={metrics?.goroutine_count || 0}
                />
              </Col>
              <Col span={8}>
                <Statistic
                  title={t('health.gcRuns')}
                  value={metrics?.num_gc || 0}
                />
              </Col>
              <Col span={8}>
                <Statistic
                  title={t('health.uptime')}
                  value={Math.floor((metrics?.uptime_seconds || 0) / 3600)}
                  suffix="h"
                />
              </Col>
            </Row>
          </Card>
        </Col>
      </Row>

      {/* Component Health Table */}
      <Card title={t('health.components')}>
        <Table
          columns={componentColumns}
          dataSource={health?.components || []}
          rowKey="name"
          pagination={false}
        />
      </Card>
    </div>
  );
}
