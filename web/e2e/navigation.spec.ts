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

import { test, expect } from '@playwright/test';

// Helper to login before tests
async function login(page) {
  await page.goto('/login');
  await page.getByRole('textbox', { name: /username/i }).fill('admin');
  await page.getByRole('textbox', { name: /password/i }).fill('admin123');
  await page.getByRole('button', { name: /sign in/i }).click();
  await page.waitForURL('/');
}

test.describe('Navigation', () => {
  // These tests require a running backend with authentication
  test.skip(({ }, testInfo) => !!process.env.CI, 'Requires running backend');

  test.beforeEach(async ({ page }) => {
    await login(page);
  });

  test('should navigate to clusters page', async ({ page }) => {
    await page.getByRole('link', { name: /cluster/i }).click();
    await expect(page).toHaveURL(/\/clusters/);
  });

  test('should navigate to listeners page', async ({ page }) => {
    await page.getByRole('link', { name: /listener/i }).click();
    await expect(page).toHaveURL(/\/listeners/);
  });

  test('should navigate to plugins page', async ({ page }) => {
    await page.getByRole('link', { name: /plugin/i }).click();
    await expect(page).toHaveURL(/\/plugins/);
  });

  test('should navigate to settings page', async ({ page }) => {
    await page.getByRole('link', { name: /settings/i }).click();
    await expect(page).toHaveURL(/\/settings/);
  });

  test('should logout successfully', async ({ page }) => {
    // Find and click logout button
    await page.getByRole('button', { name: /logout/i }).click();

    // Should redirect to login
    await expect(page).toHaveURL(/\/login/);
  });
});

test.describe('Language Switching', () => {
  test('should switch to Chinese', async ({ page }) => {
    await page.goto('/login');

    // Look for language switcher
    const languageSelector = page.getByRole('combobox', { name: /language/i });
    if (await languageSelector.isVisible()) {
      await languageSelector.selectOption('zh');

      // Check for Chinese text
      await expect(page.getByText(/登录|用户名/)).toBeVisible();
    }
  });
});
