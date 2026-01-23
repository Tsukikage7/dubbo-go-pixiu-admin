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

import { Row, Col, Card, Statistic } from 'antd';
import {
  CloudServerOutlined,
  ApiOutlined,
  AudioOutlined,
  ClusterOutlined,
} from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import { useNavigate } from 'react-router-dom';

interface OverviewStatisticsProps {
  clusterCount: number;
  listenerCount: number;
  resourceCount: number;
  pluginCount: number;
}

/**
 * Overview statistics cards component
 * Displays counts for clusters, listeners, resources, and plugins
 */
export function OverviewStatistics({
  clusterCount,
  listenerCount,
  resourceCount,
  pluginCount,
}: OverviewStatisticsProps) {
  const { t } = useTranslation();
  const navigate = useNavigate();

  const statistics = [
    {
      title: t('menu.cluster'),
      value: clusterCount,
      icon: <CloudServerOutlined style={{ fontSize: 24, color: '#1890ff' }} />,
      path: '/cluster',
    },
    {
      title: t('menu.listener'),
      value: listenerCount,
      icon: <AudioOutlined style={{ fontSize: 24, color: '#52c41a' }} />,
      path: '/listener',
    },
    {
      title: t('menu.mapping'),
      value: resourceCount,
      icon: <ApiOutlined style={{ fontSize: 24, color: '#faad14' }} />,
      path: '/mapping',
    },
    {
      title: t('menu.plugin'),
      value: pluginCount,
      icon: <ClusterOutlined style={{ fontSize: 24, color: '#722ed1' }} />,
      path: '/plugin',
    },
  ];

  return (
    <Row gutter={[16, 16]}>
      {statistics.map((stat) => (
        <Col xs={24} sm={12} lg={6} key={stat.title}>
          <Card hoverable onClick={() => navigate(stat.path)} className="h-full">
            <Statistic title={stat.title} value={stat.value} prefix={stat.icon} />
          </Card>
        </Col>
      ))}
    </Row>
  );
}
