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

import { Grid } from 'antd';

const { useBreakpoint } = Grid;

/**
 * Hook for responsive design utilities
 * Uses Ant Design Grid breakpoints:
 * - xs: <576px
 * - sm: >=576px
 * - md: >=768px
 * - lg: >=992px
 * - xl: >=1200px
 * - xxl: >=1600px
 */
export function useResponsive() {
  const screens = useBreakpoint();

  // Mobile: < md (768px)
  const isMobile = !screens.md;
  // Tablet: md to lg
  const isTablet = screens.md && !screens.lg;
  // Desktop: >= lg
  const isDesktop = !!screens.lg;

  /**
   * Get responsive drawer width
   * On mobile, returns '100%' for full-width drawer
   * On desktop, returns the specified width
   */
  const getDrawerWidth = (desktopWidth: number | string): number | string => {
    return isMobile ? '100%' : desktopWidth;
  };

  /**
   * Get responsive container width for search inputs, etc.
   * Returns '100%' on mobile, otherwise the specified width
   */
  const getResponsiveWidth = (desktopWidth: number | string): number | string => {
    return isMobile ? '100%' : desktopWidth;
  };

  return {
    screens,
    isMobile,
    isTablet,
    isDesktop,
    getDrawerWidth,
    getResponsiveWidth,
  };
}
