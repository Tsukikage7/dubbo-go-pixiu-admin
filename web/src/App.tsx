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

import { lazy, Suspense } from 'react';
import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom';
import { MainLayout } from './layouts/MainLayout';
import { AuthGuard } from './components/AuthGuard';
import { ErrorBoundary } from './components/ErrorBoundary';
import { PageLoading } from './components/PageLoading';

// Lazy load page components for code splitting
const Login = lazy(() => import('./pages/Login').then(m => ({ default: m.Login })));
const Overview = lazy(() => import('./pages/Overview').then(m => ({ default: m.Overview })));
const Cluster = lazy(() => import('./pages/Cluster').then(m => ({ default: m.Cluster })));
const Mapping = lazy(() => import('./pages/Mapping').then(m => ({ default: m.Mapping })));
const Listener = lazy(() => import('./pages/Listener').then(m => ({ default: m.Listener })));
const Plugin = lazy(() => import('./pages/Plugin').then(m => ({ default: m.Plugin })));
const Profile = lazy(() => import('./pages/Profile').then(m => ({ default: m.Profile })));
const Settings = lazy(() => import('./pages/Settings').then(m => ({ default: m.Settings })));
const UserManagement = lazy(() => import('./pages/UserManagement').then(m => ({ default: m.UserManagement })));
const RoleManagement = lazy(() => import('./pages/RoleManagement').then(m => ({ default: m.RoleManagement })));
const PermissionManagement = lazy(() => import('./pages/PermissionManagement').then(m => ({ default: m.PermissionManagement })));
const Health = lazy(() => import('./pages/Health').then(m => ({ default: m.Health })));

function App() {
  return (
    <ErrorBoundary>
      <BrowserRouter>
        <Suspense fallback={<PageLoading />}>
          <Routes>
            <Route path="/login" element={<Login />} />
            <Route
              path="/"
              element={
                <AuthGuard>
                  <MainLayout />
                </AuthGuard>
              }
            >
            <Route index element={<Navigate to="/overview" replace />} />
            <Route path="overview" element={<Overview />} />
            <Route path="mapping" element={<Mapping />} />
            <Route path="cluster" element={<Cluster />} />
            <Route path="listener" element={<Listener />} />
            <Route path="plugin" element={<Plugin />} />
            <Route path="profile" element={<Profile />} />
            <Route path="settings" element={<Settings />} />
            <Route path="user-management" element={<UserManagement />} />
            <Route path="role-management" element={<RoleManagement />} />
            <Route path="permission-management" element={<PermissionManagement />} />
            <Route path="health" element={<Health />} />
          </Route>
        </Routes>
        </Suspense>
      </BrowserRouter>
    </ErrorBoundary>
  );
}

export { App };
