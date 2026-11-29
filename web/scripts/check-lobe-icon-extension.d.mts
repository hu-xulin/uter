/*
 * Copyright (C) 2023-2026 Uter.ai
 *
 * This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU Affero General Public License as
 * published by the Free Software Foundation, either version 3 of the
 * License, or (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
 * GNU Affero General Public License for more details.
 *
 * You should have received a copy of the GNU Affero General Public License
 * along with this program. If not, see <https://www.gnu.org/licenses/>.
 *
 * For commercial licensing, please contact support@uter.ai
 */

export declare const WEB_ROOT: string
export declare const DEFAULT_SOURCE_PATH: string
export declare const DEFAULT_ES_ROOT: string
export declare const DEFAULT_LOCK_PATH: string

export declare function readLockedIconVersion(lockPath?: string): string
export declare function readInstalledIconVersion(esRoot?: string): string
export declare function assertVersionAlignment(options: {
  lockedVersion: string
  installedVersion: string
}): void

export interface InstalledIconContract {
  extension: string
  layout: string
  brandCount: number
  fileCount: number
  samples: string[]
  esRoot: string
}

export interface SourceContract {
  template: string
  importExtension: string
  importLayout: string
  includeSource: string
  includeExtension: string
  includeLayout: string
}

export declare function discoverInstalledIconContract(
  esRoot?: string
): InstalledIconContract

export declare function extractSourceContract(
  sourceText: string
): SourceContract

export declare function validateLobeIconContract(options?: {
  sourcePath?: string
  esRoot?: string
  sourceText?: string
}): InstalledIconContract & { sourcePath: string }

export declare function formatReport(report: {
  extension: string
  layout: string
  fileCount: number
  brandCount: number
  esRoot: string
  version?: string
}): string
