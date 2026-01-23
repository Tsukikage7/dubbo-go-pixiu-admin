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

import { Row, Col, Card, Table, Tag } from 'antd';
import { useTranslation } from 'react-i18next';
import type { ColumnsType } from 'antd/es/table';
import type { Resource, Cluster, Listener } from '../../api';

interface OverviewTablesProps {
  resources: Resource[];
  clusters: Cluster[];
  listeners: Listener[];
}

/**
 * Overview tables component
 * Displays recent resources, clusters, and listeners
 */
export function OverviewTables({ resources, clusters, listeners }: OverviewTablesProps) {
  const { t } = useTranslation();

  // Resource table columns
  const resourceColumns: ColumnsType<Resource> = [
    {
      title: t('mapping.path'),
      dataIndex: 'path',
      key: 'path',
      align: 'center',
    },
    {
      title: t('mapping.type'),
      dataIndex: 'type',
      key: 'type',
      width: 120,
      align: 'center',
      render: (type) => <Tag color="blue">{type}</Tag>,
    },
    {
      title: t('mapping.description'),
      dataIndex: 'description',
      key: 'description',
      align: 'center',
      ellipsis: true,
    },
  ];

  // Cluster table columns
  const clusterColumns: ColumnsType<Cluster> = [
    {
      title: t('cluster.name'),
      dataIndex: 'name',
      key: 'name',
    },
    {
      title: t('cluster.type'),
      dataIndex: 'type',
      key: 'type',
      render: (type) => <Tag color="blue">{type}</Tag>,
    },
    {
      title: t('cluster.lbPolicy'),
      dataIndex: 'lb_policy',
      key: 'lb_policy',
      render: (policy) => <Tag color="green">{policy}</Tag>,
    },
  ];

  // Listener table columns
  const listenerColumns: ColumnsType<Listener> = [
    {
      title: t('listener.name'),
      dataIndex: 'name',
      key: 'name',
    },
    {
      title: t('listener.protocol'),
      dataIndex: 'protocol',
      key: 'protocol',
      render: (protocol) => <Tag color="purple">{protocol || 'HTTP'}</Tag>,
    },
    {
      title: t('listener.address'),
      dataIndex: 'address',
      key: 'address',
      render: (address) => {
        if (!address?.socket_address) return '-';
        const { address: addr, port } = address.socket_address;
        return `${addr}:${port}`;
      },
    },
  ];

  return (
    <>
      <Row gutter={[16, 16]} className="mt-4">
        <Col xs={24} lg={12}>
          <Card
            title={t('overview.recentClusters')}
            extra={
              <a href="/cluster" style={{ fontSize: 14 }}>
                {t('common.viewAll')}
              </a>
            }
          >
            <Table
              columns={clusterColumns}
              dataSource={clusters.slice(0, 5)}
              rowKey="name"
              pagination={false}
              size="small"
            />
          </Card>
        </Col>
        <Col xs={24} lg={12}>
          <Card
            title={t('overview.recentListeners')}
            extra={
              <a href="/listener" style={{ fontSize: 14 }}>
                {t('common.viewAll')}
              </a>
            }
          >
            <Table
              columns={listenerColumns}
              dataSource={listeners.slice(0, 5)}
              rowKey="name"
              pagination={false}
              size="small"
            />
          </Card>
        </Col>
      </Row>

      <Row gutter={[16, 16]} className="mt-4">
        <Col span={24}>
          <Card
            title={t('overview.recentResources')}
            extra={
              <a href="/mapping" style={{ fontSize: 14 }}>
                {t('common.viewAll')}
              </a>
            }
          >
            <Table
              columns={resourceColumns}
              dataSource={resources.slice(0, 5)}
              rowKey={(record) => record.id?.toString() || record.path}
              pagination={false}
              size="small"
            />
          </Card>
        </Col>
      </Row>
    </>
  );
}
