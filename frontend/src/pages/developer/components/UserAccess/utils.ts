import type { DeveloperAccessLog } from "../../types";
import type { useDeveloperTranslation } from "../../i18n";

export type GroupFormValues = {
  name: string;
  description?: string;
};

export type BanFormValues = {
  app_ids: string[];
  user_id?: string;
  reason: string;
};

export type BatchGroupFormValues = {
  group_ids: string[];
  mode?: BatchGroupMode;
};

export type BatchGroupMode = "append" | "replace" | "remove";

export type UserQuickFilter = "all" | "ungrouped" | "recent";

export type UserAccessTabKey = "groups" | "users" | "apps" | "groupMembers" | "logs";

const userAccessTabKeys = new Set<UserAccessTabKey>([
  "groups",
  "users",
  "apps",
  "groupMembers",
  "logs",
]);

export function resolveUserAccessTab(value: string | null): UserAccessTabKey {
  return value && userAccessTabKeys.has(value as UserAccessTabKey)
    ? (value as UserAccessTabKey)
    : "groups";
}

export function formatAccessLogTime(value: string) {
  return String(value || "").replace("T", " ").replace(/Z$/, "");
}

function accessLogDetailCount(
  detail: Record<string, unknown> | undefined,
  key: string,
) {
  const value = detail?.[key];
  if (Array.isArray(value)) {
    return value.length;
  }
  if (typeof value === "number") {
    return value;
  }
  return 0;
}

export function buildAccessLogDisplay(
  log: DeveloperAccessLog,
  t: ReturnType<typeof useDeveloperTranslation>["t"],
) {
  const groupCount = accessLogDetailCount(log.detail, "group_ids");
  const userCount = accessLogDetailCount(log.detail, "user_ids");
  const fallbackTarget = log.user_id || log.app_id || log.group_id || log.target_id || "";

  switch (log.action) {
    case "developer.group.create":
      return {
        action: t("userAccess.accessLogActions.groupCreate"),
        summary: t("userAccess.accessLogSummaries.groupCreate", {
          name: String(log.detail?.name || fallbackTarget || t("common.unnamedTarget")),
        }),
      };
    case "developer.group.update":
      return {
        action: t("userAccess.accessLogActions.groupUpdate"),
        summary: t("userAccess.accessLogSummaries.groupUpdate", {
          name: String(log.detail?.name || fallbackTarget || t("common.unnamedTarget")),
        }),
      };
    case "developer.group.delete":
      return {
        action: t("userAccess.accessLogActions.groupDelete"),
        summary: t("userAccess.accessLogSummaries.groupDelete", {
          name: String(log.detail?.name || fallbackTarget || t("common.unnamedTarget")),
        }),
      };
    case "developer.user.groups.update":
      return {
        action: t("userAccess.accessLogActions.userGroupsUpdate"),
        summary: t("userAccess.accessLogSummaries.userGroupsUpdate", {
          groupCount,
        }),
      };
    case "developer.user.groups.batch_update":
      return {
        action: t("userAccess.accessLogActions.userGroupsBatchUpdate"),
        summary: t("userAccess.accessLogSummaries.userGroupsBatchUpdate", {
          userCount,
          groupCount,
          mode: t(`userAccess.batchGroupMode${String(log.detail?.mode || "append")
            .slice(0, 1)
            .toUpperCase()}${String(log.detail?.mode || "append").slice(1)}`),
        }),
      };
    case "developer.app.group_bindings.update":
      return {
        action: t("userAccess.accessLogActions.appBindingsUpdate"),
        summary: t("userAccess.accessLogSummaries.appBindingsUpdate", {
          groupCount,
        }),
      };
    case "developer.app.user_ban.create":
      return {
        action: t("userAccess.accessLogActions.userBanCreate"),
        summary: t("userAccess.accessLogSummaries.userBanCreate", {
          reason: String(log.detail?.reason || t("userAccess.bannedStatus")),
        }),
      };
    case "developer.app.user_ban.delete":
      return {
        action: t("userAccess.accessLogActions.userBanDelete"),
        summary: t("userAccess.accessLogSummaries.userBanDelete"),
      };
    default:
      return {
        action: t("userAccess.accessLogActions.generic"),
        summary: t("userAccess.accessLogSummaries.generic"),
      };
  }
}

