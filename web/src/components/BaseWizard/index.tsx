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

import type { ReactNode } from 'react';
import { Drawer, Spin, Grid } from 'antd';
import { useTranslation } from 'react-i18next';

const { useBreakpoint } = Grid;

export interface BaseWizardProps {
  /**
   * Whether the wizard is open
   */
  open: boolean;

  /**
   * Callback when wizard is closed
   */
  onClose: () => void;

  /**
   * Wizard mode: create or edit
   */
  mode?: 'create' | 'edit';

  /**
   * Whether data is loading
   */
  loading?: boolean;

  /**
   * Whether initial data is loading (for edit mode)
   */
  initialDataLoading?: boolean;

  /**
   * Wizard title (optional, will use default based on mode)
   */
  title?: string;

  /**
   * Drawer width
   */
  width?: number;

  /**
   * Content to render inside the wizard
   */
  children: ReactNode;
}

/**
 * Base Wizard component - Common wrapper for all wizard dialogs
 *
 * Provides consistent:
 * - Drawer layout
 * - Loading states
 * - Title based on mode
 * - Close handling
 *
 * Usage:
 * ```tsx
 * <BaseWizard
 *   open={open}
 *   onClose={onClose}
 *   mode="create"
 *   loading={loading}
 * >
 *   <YourFormContent />
 * </BaseWizard>
 * ```
 *
 * Note: This is a simplified base component. Specific wizards (Cluster, Listener, etc.)
 * can extend this with their own form logic and YAML preview functionality.
 */
export function BaseWizard({
  open,
  onClose,
  mode = 'create',
  loading = false,
  initialDataLoading = false,
  title,
  width = 600,
  children,
}: BaseWizardProps) {
  const { t } = useTranslation();
  const screens = useBreakpoint();

  // On mobile (< md breakpoint), use full width
  const isMobile = !screens.md;
  const drawerWidth = isMobile ? '100%' : width;

  // Generate default title based on mode if not provided
  const drawerTitle = title || (mode === 'create' ? t('common.create') : t('common.edit'));

  return (
    <Drawer
      title={drawerTitle}
      width={drawerWidth}
      open={open}
      onClose={onClose}
      destroyOnClose
      maskClosable={!loading}
      keyboard={!loading}
    >
      <Spin spinning={initialDataLoading || loading}>
        {children}
      </Spin>
    </Drawer>
  );
}
