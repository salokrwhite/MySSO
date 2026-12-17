import { registerSessionCleanupHook } from "../../../auth/sessionCleanup";
import type {
  AdminDashboardSummary,
  Policy,
  ScopeDefinition,
  SystemSettings,
} from "../types";
import {
  createSessionScopedCache,
  loadCachedResource,
  readSessionScopedCache,
  resetSessionScopedCache,
  type SessionScopedCache,
} from "../../../utils/sessionScopedCache";

export {
  loadCachedResource,
  readSessionScopedCache,
  resetSessionScopedCache,
  type SessionScopedCache,
};

export const policiesCache: SessionScopedCache<Policy[]> =
  createSessionScopedCache();
export const scopesCache: SessionScopedCache<ScopeDefinition[]> =
  createSessionScopedCache();
export const systemSettingsCache: SessionScopedCache<SystemSettings> =
  createSessionScopedCache();
export const dashboardSummaryCache: SessionScopedCache<AdminDashboardSummary> =
  createSessionScopedCache();

export function clearAdminSessionCaches() {
  resetSessionScopedCache(policiesCache);
  resetSessionScopedCache(scopesCache);
  resetSessionScopedCache(systemSettingsCache);
  resetSessionScopedCache(dashboardSummaryCache);
}

registerSessionCleanupHook(clearAdminSessionCaches);
