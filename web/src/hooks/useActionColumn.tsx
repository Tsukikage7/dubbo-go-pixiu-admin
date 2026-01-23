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

import { useMemo } from 'react';
import { Button, Tooltip, Divider, Popconfirm } from 'antd';
import { EyeOutlined, EditOutlined, DeleteOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import type { ColumnType } from 'antd/es/table';

export interface ActionConfig<T> {
  /**
   * View action handler
   */
  onView?: (record: T) => void;

  /**
   * Edit action handler
   */
  onEdit?: (record: T) => void;

  /**
   * Delete action handler
   */
  onDelete?: (record: T) => void;

  /**
   * Custom delete confirmation message
   */
  deleteConfirmMessage?: string;

  /**
   * Hide view button
   */
  hideView?: boolean;

  /**
   * Hide edit button
   */
  hideEdit?: boolean;

  /**
   * Hide delete button
   */
  hideDelete?: boolean;

  /**
   * Conditional visibility for actions based on record
   */
  canView?: (record: T) => boolean;
  canEdit?: (record: T) => boolean;
  canDelete?: (record: T) => boolean;

  /**
   * Column width
   */
  width?: number;
}

/**
 * Hook to generate a standardized action column for Ant Design tables
 *
 * @example
 * ```tsx
 * const columns = [
 *   { title: 'Name', dataIndex: 'name' },
 *   useActionColumn({
 *     onView: handleView,
 *     onEdit: handleEdit,
 *     onDelete: handleDelete,
 *   }),
 * ];
 * ```
 */
export function useActionColumn<T extends Record<string, unknown>>(
  config: ActionConfig<T>
): ColumnType<T> {
  const { t } = useTranslation();

  const {
    onView,
    onEdit,
    onDelete,
    deleteConfirmMessage,
    hideView = false,
    hideEdit = false,
    hideDelete = false,
    canView,
    canEdit,
    canDelete,
    width = 150,
  } = config;

  return useMemo(
    () => ({
      title: t('common.operation'),
      key: 'action',
      align: 'center' as const,
      width,
      render: (_, record) => {
        const showView = !hideView && onView && (!canView || canView(record));
        const showEdit = !hideEdit && onEdit && (!canEdit || canEdit(record));
        const showDelete = !hideDelete && onDelete && (!canDelete || canDelete(record));

        return (
          <>
            {showView && (
              <>
                <Tooltip title={t('common.view')}>
                  <Button
                    type="text"
                    size="small"
                    icon={<EyeOutlined />}
                    onClick={() => onView(record)}
                  />
                </Tooltip>
                {(showEdit || showDelete) && <Divider type="vertical" />}
              </>
            )}

            {showEdit && (
              <>
                <Tooltip title={t('common.edit')}>
                  <Button
                    type="text"
                    size="small"
                    icon={<EditOutlined />}
                    onClick={() => onEdit(record)}
                  />
                </Tooltip>
                {showDelete && <Divider type="vertical" />}
              </>
            )}

            {showDelete && (
              <Popconfirm
                title={deleteConfirmMessage || t('common.deleteConfirm')}
                onConfirm={() => onDelete(record)}
                okText={t('common.yes')}
                cancelText={t('common.no')}
              >
                <Tooltip title={t('common.delete')}>
                  <Button type="text" size="small" danger icon={<DeleteOutlined />} />
                </Tooltip>
              </Popconfirm>
            )}
          </>
        );
      },
    }),
    [
      t,
      onView,
      onEdit,
      onDelete,
      deleteConfirmMessage,
      hideView,
      hideEdit,
      hideDelete,
      canView,
      canEdit,
      canDelete,
      width,
    ]
  );
}
