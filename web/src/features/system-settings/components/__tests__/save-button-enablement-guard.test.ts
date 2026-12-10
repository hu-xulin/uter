/*
Copyright (C) 2023-2026 Uter.ai

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@uter.ai
*/
import { readFileSync, readdirSync } from "node:fs";
import { join } from "node:path";

import { describe, expect, it } from "vitest";

const SETTINGS_ROOT = join(process.cwd(), "src/features/system-settings");

function sourceFiles(dir: string): string[] {
  return readdirSync(dir, { withFileTypes: true }).flatMap((entry) => {
    const path = join(dir, entry.name);
    if (entry.isDirectory()) {
      if (entry.name === "__tests__" || entry.name === "node_modules") {
        return [];
      }
      return sourceFiles(path);
    }
    return /\.tsx?$/.test(entry.name) && !/\.(test|spec)\./.test(entry.name)
      ? [path]
      : [];
  });
}

// Save buttons use the brand-colour primary style by default. Passing a
// pristine-form check to isSaveDisabled turns them grey on page load, which
// made otherwise identical pages look inconsistent. Business blockers (invalid
// id, request in flight, upstream error) are still allowed.
describe("settings save button enablement", () => {
  it("never disables a save button only because the form is pristine", () => {
    const pristineCheck = /isSaveDisabled=\{[^}]*!\s*(?:[\w.]+\.)?isDirty/;
    const hits: string[] = [];
    for (const file of sourceFiles(SETTINGS_ROOT)) {
      const source = readFileSync(file, "utf8");
      if (pristineCheck.test(source)) hits.push(file);
    }
    expect(hits).toEqual([]);
  });
});
