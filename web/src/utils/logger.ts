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

/**
 * Logger utility for consistent logging across the application
 * In production, this can be integrated with external monitoring services like Sentry
 */

type LogLevel = 'debug' | 'info' | 'warn' | 'error';

interface LoggerConfig {
  enabled: boolean;
  level: LogLevel;
  enableTimestamp: boolean;
}

const config: LoggerConfig = {
  enabled: import.meta.env.DEV,
  level: 'debug',
  enableTimestamp: true,
};

const LOG_LEVELS: Record<LogLevel, number> = {
  debug: 0,
  info: 1,
  warn: 2,
  error: 3,
};

const shouldLog = (level: LogLevel): boolean => {
  if (!config.enabled) return false;
  return LOG_LEVELS[level] >= LOG_LEVELS[config.level];
};

const formatMessage = (level: LogLevel, message: string, ...args: unknown[]): [string, ...unknown[]] => {
  const timestamp = config.enableTimestamp ? `[${new Date().toISOString()}]` : '';
  const prefix = `${timestamp}[${level.toUpperCase()}]`;
  return [prefix, message, ...args];
};

export const logger = {
  /**
   * Debug level logging (development only)
   */
  debug(message: string, ...args: unknown[]): void {
    if (shouldLog('debug')) {
      console.log(...formatMessage('debug', message, ...args));
    }
  },

  /**
   * Info level logging
   */
  info(message: string, ...args: unknown[]): void {
    if (shouldLog('info')) {
      console.info(...formatMessage('info', message, ...args));
    }
  },

  /**
   * Warning level logging
   */
  warn(message: string, ...args: unknown[]): void {
    if (shouldLog('warn')) {
      console.warn(...formatMessage('warn', message, ...args));
    }
  },

  /**
   * Error level logging
   * In production, this should send errors to monitoring service
   */
  error(message: string, error?: unknown, ...args: unknown[]): void {
    if (shouldLog('error')) {
      console.error(...formatMessage('error', message, ...args));
      if (error) {
        console.error(error);
      }

      // TODO: In production, send to error monitoring service
      // if (import.meta.env.PROD && window.Sentry) {
      //   window.Sentry.captureException(error, { extra: { message, args } });
      // }
    }
  },

  /**
   * Configure logger settings
   */
  configure(newConfig: Partial<LoggerConfig>): void {
    Object.assign(config, newConfig);
  },
};

// Export type for external use
export type { LogLevel };
