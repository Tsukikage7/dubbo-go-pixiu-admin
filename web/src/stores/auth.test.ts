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

import { describe, it, expect, beforeEach, vi } from 'vitest';
import { useAuthStore } from './auth';

// Mock the API module
vi.mock('../api', () => ({
  login: vi.fn(),
  logout: vi.fn(),
  getUserInfo: vi.fn(),
  API_CODE: {
    SUCCESS: 0,
  },
}));

// Mock logger
vi.mock('../utils/logger', () => ({
  logger: {
    error: vi.fn(),
  },
}));

describe('useAuthStore', () => {
  beforeEach(() => {
    // Reset store state before each test
    useAuthStore.setState({
      token: null,
      username: null,
      userInfo: null,
      isAuthenticated: false,
      isLoading: false,
    });
    vi.clearAllMocks();
  });

  describe('initial state', () => {
    it('has correct initial values', () => {
      const state = useAuthStore.getState();
      expect(state.token).toBeNull();
      expect(state.username).toBeNull();
      expect(state.userInfo).toBeNull();
      expect(state.isAuthenticated).toBe(false);
      expect(state.isLoading).toBe(false);
    });
  });

  describe('clearAuth', () => {
    it('clears all auth state', () => {
      // Set some state first
      useAuthStore.setState({
        token: 'test-token',
        username: 'testuser',
        userInfo: { userId: 1, username: 'testuser', role: 'admin' },
        isAuthenticated: true,
      });

      // Clear auth
      useAuthStore.getState().clearAuth();

      // Verify state is cleared
      const state = useAuthStore.getState();
      expect(state.token).toBeNull();
      expect(state.username).toBeNull();
      expect(state.userInfo).toBeNull();
      expect(state.isAuthenticated).toBe(false);
    });
  });

  describe('login', () => {
    it('sets loading state during login', async () => {
      const { login: loginApi } = await import('../api');
      vi.mocked(loginApi).mockImplementation(
        () =>
          new Promise((resolve) =>
            setTimeout(() => resolve({ code: 0, data: { token: 'test', username: 'test' } }), 100)
          )
      );

      const promise = useAuthStore.getState().login({ username: 'test', password: 'test' });

      // Should be loading immediately
      expect(useAuthStore.getState().isLoading).toBe(true);

      await promise;

      // Should not be loading after completion
      expect(useAuthStore.getState().isLoading).toBe(false);
    });

    it('sets auth state on successful login', async () => {
      const { login: loginApi } = await import('../api');
      vi.mocked(loginApi).mockResolvedValue({
        code: 0,
        data: { token: 'new-token', username: 'admin' },
      });

      const result = await useAuthStore.getState().login({
        username: 'admin',
        password: 'password',
      });

      expect(result).toBe(true);
      const state = useAuthStore.getState();
      expect(state.token).toBe('new-token');
      expect(state.username).toBe('admin');
      expect(state.isAuthenticated).toBe(true);
    });

    it('returns false on failed login', async () => {
      const { login: loginApi } = await import('../api');
      vi.mocked(loginApi).mockResolvedValue({
        code: 1,
        message: 'Invalid credentials',
        data: { token: '', username: '' },
      });

      const result = await useAuthStore.getState().login({
        username: 'wrong',
        password: 'wrong',
      });

      expect(result).toBe(false);
      expect(useAuthStore.getState().isAuthenticated).toBe(false);
    });
  });
});
