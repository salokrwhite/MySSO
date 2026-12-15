import type { TFunction } from "i18next";

const ACTION_COLOR_MAP: Record<string, string> = {
  "org.settings.update": "blue",
  "org.email_domains.add": "green",
  "org.email_domains.verify": "green",
  "org.email_domains.delete": "red",
  "org.email_domains.update": "blue",
  "org.email_domains.admin_update": "purple",
  "org.email_domains.admin_unbind": "volcano",
  "org.deletion.request": "red",
  "org.deletion.cancel": "green",
  "org.app.create": "green",
  "org.app.update": "blue",
  "org.app.reset_secret": "orange",
  "org.app.delete": "red",
  "org.app.access_groups.update": "geekblue",
  "org.invitation.create": "green",
  "org.invitation.batch_create": "green",
  "org.invitation.revoke": "orange",
  "org.invitation.delete": "red",
  "org.invitation.batch_delete": "red",
  "org.member.managed.create": "green",
  "org.member.managed.batch_create": "green",
  "org.member.update": "blue",
  "org.member.suspend": "orange",
  "org.member.enable": "green",
  "org.member.reset_password": "orange",
  "org.member.remove": "red",
  "org.member.leave": "volcano",
  "org.department.create": "green",
  "org.department.update": "blue",
  "org.department.delete": "red",
  "org.group.create": "green",
  "org.group.update": "blue",
  "org.group.members.update": "geekblue",
  "org.group.members.add": "green",
  "org.group.members.remove": "orange",
  "org.group.members.transfer": "purple",
  "org.group.delete": "red",
  "org.role.create": "green",
  "org.role.update": "blue",
  "org.role.delete": "red",
  "org.role.bind": "cyan",
  "org.role.unbind": "orange",
  "org.gateway.policy.upsert": "blue",
  "org.gateway.policy.delete": "red",
  "org.gateway.config.update": "purple",
  "org.gateway.config.rotate_secret": "orange",
};

export function getOrgAuditActionColor(action: string): string {
  return ACTION_COLOR_MAP[action] || "default";
}

export function formatOrgAuditAction(t: TFunction, action: string): string {
  const key = action.replace(/\./g, "_");
  return t(`orgAudit.actions.${key}`, { defaultValue: action });
}

export function formatOrgAuditDetail(
  t: TFunction,
  detail?: Record<string, unknown>,
  targetId?: string,
): Array<{ label: string; value: string }> {
  const rows: Array<{ label: string; value: string }> = [];
  if (detail && typeof detail === "object") {
    for (const [k, raw] of Object.entries(detail)) {
      if (raw === undefined || raw === null || raw === "") continue;
      let valStr: string;
      if (typeof raw === "boolean") {
        valStr = raw
          ? t("orgWorkspace.statusEnabled", { defaultValue: "Enabled" })
          : t("orgWorkspace.statusOff", { defaultValue: "Off" });
      } else if (Array.isArray(raw)) {
        valStr = raw.map((v) => String(v)).join(", ");
      } else {
        valStr = String(raw);
      }
      if (k === "status") {
        if (valStr === "active") {
          valStr = t("orgWorkspace.statusActive", { defaultValue: "Active" });
        } else if (valStr === "suspended") {
          valStr = t("orgWorkspace.statusSuspended", { defaultValue: "Suspended" });
        }
      } else if (k === "subject_type") {
        if (valStr === "user") {
          valStr = t("orgWorkspace.subjectUser", { defaultValue: "User" });
        } else if (valStr === "group") {
          valStr = t("orgWorkspace.subjectGroup", { defaultValue: "Group" });
        } else if (valStr === "department") {
          valStr = t("orgWorkspace.subjectDepartment", { defaultValue: "Department" });
        }
      }
      rows.push({
        label: t(`orgAudit.fields.${k}`, { defaultValue: k }),
        value: valStr,
      });
    }
  }
  if (rows.length === 0 && targetId) {
    rows.push({
      label: t("orgWorkspace.targetColumn", { defaultValue: "Target" }),
      value: targetId,
    });
  }
  return rows;
}
