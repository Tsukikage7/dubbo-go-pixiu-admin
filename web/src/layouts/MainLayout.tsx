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

import { useState } from 'react';
import { Outlet, useNavigate, useLocation } from 'react-router-dom';
import { Layout, Menu, Button, Dropdown, Space, Avatar, message, theme, Drawer, Grid } from 'antd';
import {
  DashboardOutlined,
  ApiOutlined,
  ClusterOutlined,
  AudioOutlined,
  AppstoreOutlined,
  UserOutlined,
  SettingOutlined,
  SunOutlined,
  MoonOutlined,
  GlobalOutlined,
  MenuFoldOutlined,
  MenuUnfoldOutlined,
  LogoutOutlined,
  TeamOutlined,
  SafetyCertificateOutlined,
  KeyOutlined,
  HeartOutlined,
} from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import { useThemeStore } from '../stores/theme';
import { useAuthStore } from '../stores/auth';
import type { MenuProps } from 'antd';
import type { GlobalToken } from 'antd/es/theme/interface';

const { Header, Sider, Content } = Layout;
const { useBreakpoint } = Grid;

// Sidebar logo component (defined outside to avoid recreation during render)
interface SidebarLogoProps {
  isCollapsed?: boolean;
  token: GlobalToken;
}

function SidebarLogo({ isCollapsed = false, token }: SidebarLogoProps) {
  return (
    <div
      style={{
        height: 56,
        display: 'flex',
        alignItems: 'center',
        justifyContent: isCollapsed ? 'center' : 'flex-start',
        padding: isCollapsed ? 0 : '0 20px',
      }}
    >
      <div
        style={{
          width: 32,
          height: 32,
          borderRadius: 8,
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'center',
          background: token.colorPrimary,
          color: '#fff',
          fontWeight: 600,
          fontSize: 16,
        }}
      >
        P
      </div>
      {!isCollapsed && (
        <span
          style={{
            marginLeft: 12,
            fontSize: 16,
            fontWeight: 600,
          }}
        >
          Pixiu
        </span>
      )}
    </div>
  );
}

// Sidebar menu component (defined outside to avoid recreation during render)
interface SidebarMenuProps {
  selectedKeys: string[];
  items: MenuProps['items'];
  onClick: MenuProps['onClick'];
}

function SidebarMenu({ selectedKeys, items, onClick }: SidebarMenuProps) {
  return (
    <Menu
      mode="inline"
      selectedKeys={selectedKeys}
      items={items}
      onClick={onClick}
      style={{
        borderRight: 0,
      }}
    />
  );
}

export function MainLayout() {
  const [collapsed, setCollapsed] = useState(false);
  const [mobileDrawerOpen, setMobileDrawerOpen] = useState(false);
  const { t, i18n } = useTranslation();
  const { isDark, toggleTheme } = useThemeStore();
  const { username, logout } = useAuthStore();
  const navigate = useNavigate();
  const location = useLocation();
  const { token } = theme.useToken();
  const screens = useBreakpoint();

  // On mobile, isMobile = true when screen width < md (768px)
  const isMobile = !screens.md;

  const menuItems: MenuProps['items'] = [
    {
      key: '/overview',
      icon: <DashboardOutlined />,
      label: t('menu.overview'),
    },
    {
      key: '/mapping',
      icon: <ApiOutlined />,
      label: t('menu.mapping'),
    },
    {
      key: '/cluster',
      icon: <ClusterOutlined />,
      label: t('menu.cluster'),
    },
    {
      key: '/listener',
      icon: <AudioOutlined />,
      label: t('menu.listener'),
    },
    {
      key: '/plugin',
      icon: <AppstoreOutlined />,
      label: t('menu.plugin'),
    },
    {
      key: '/user-management',
      icon: <TeamOutlined />,
      label: t('menu.userManagement'),
    },
    {
      key: '/role-management',
      icon: <SafetyCertificateOutlined />,
      label: t('menu.roleManagement'),
    },
    {
      key: '/permission-management',
      icon: <KeyOutlined />,
      label: t('menu.permissionManagement'),
    },
    {
      key: '/health',
      icon: <HeartOutlined />,
      label: t('menu.health'),
    },
  ];

  const languageItems: MenuProps['items'] = [
    {
      key: 'en',
      label: t('language.en'),
      onClick: () => i18n.changeLanguage('en'),
    },
    {
      key: 'zh',
      label: t('language.zh'),
      onClick: () => i18n.changeLanguage('zh'),
    },
  ];

  const handleLogout = async () => {
    await logout();
    message.success(t('common.logoutSuccess') || 'Logged out successfully');
    navigate('/login');
  };

  const userMenuItems: MenuProps['items'] = [
    {
      key: 'profile',
      icon: <UserOutlined />,
      label: t('menu.profile'),
      onClick: () => navigate('/profile'),
    },
    {
      key: 'settings',
      icon: <SettingOutlined />,
      label: t('menu.settings'),
      onClick: () => navigate('/settings'),
    },
    {
      type: 'divider',
    },
    {
      key: 'logout',
      icon: <LogoutOutlined />,
      label: t('common.logout') || 'Logout',
      onClick: handleLogout,
    },
  ];

  const handleMenuClick: MenuProps['onClick'] = ({ key }) => {
    navigate(key);
    // Close mobile drawer after navigation
    if (isMobile && mobileDrawerOpen) {
      setMobileDrawerOpen(false);
    }
  };

  return (
    <Layout style={{ minHeight: '100vh' }}>
      {/* Mobile Drawer */}
      {isMobile && (
        <Drawer
          placement="left"
          open={mobileDrawerOpen}
          onClose={() => setMobileDrawerOpen(false)}
          styles={{ body: { padding: 0 }, wrapper: { width: 240 } }}
        >
          <SidebarLogo token={token} />
          <SidebarMenu
            selectedKeys={[location.pathname]}
            items={menuItems}
            onClick={handleMenuClick}
          />
        </Drawer>
      )}

      {/* Desktop Sider */}
      {!isMobile && (
        <Sider
          trigger={null}
          collapsible
          collapsed={collapsed}
          width={240}
          style={{
            position: 'fixed',
            left: 0,
            top: 0,
            bottom: 0,
            zIndex: 100,
          }}
        >
          <SidebarLogo isCollapsed={collapsed} token={token} />
          <SidebarMenu
            selectedKeys={[location.pathname]}
            items={menuItems}
            onClick={handleMenuClick}
          />
        </Sider>
      )}

      <Layout
        style={{
          marginLeft: isMobile ? 0 : (collapsed ? 80 : 240),
          transition: 'margin-left 0.2s ease',
        }}
      >
        <Header
          style={{
            padding: '0 16px',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            height: 56,
            position: 'sticky',
            top: 0,
            zIndex: 99,
          }}
        >
          <Button
            type="text"
            icon={isMobile ? <MenuUnfoldOutlined /> : (collapsed ? <MenuUnfoldOutlined /> : <MenuFoldOutlined />)}
            onClick={() => isMobile ? setMobileDrawerOpen(true) : setCollapsed(!collapsed)}
          />

          <Space size={isMobile ? 4 : 8}>
            <Dropdown menu={{ items: languageItems }} placement="bottom">
              <Button
                type="text"
                icon={<GlobalOutlined />}
              />
            </Dropdown>
            <Button
              type="text"
              icon={isDark ? <SunOutlined /> : <MoonOutlined />}
              onClick={toggleTheme}
            />
            <Dropdown menu={{ items: userMenuItems }} placement="bottomRight">
              <Space style={{ cursor: 'pointer', padding: '4px 8px', borderRadius: 6, marginLeft: isMobile ? 0 : 8 }}>
                <Avatar size={isMobile ? 28 : 32}>
                  {username?.[0]?.toUpperCase() || 'U'}
                </Avatar>
                {!isMobile && (
                  <span style={{ fontSize: 14 }}>
                    {username || 'User'}
                  </span>
                )}
              </Space>
            </Dropdown>
          </Space>
        </Header>

        <Content
          style={{
            margin: isMobile ? 12 : 20,
            padding: isMobile ? 16 : 24,
            minHeight: 'calc(100vh - 96px)',
          }}
        >
          <Outlet />
        </Content>
      </Layout>
    </Layout>
  );
}
