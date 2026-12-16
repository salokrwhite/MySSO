import { Button, Checkbox, Space, Tag, Typography } from "antd";
import { useMemo } from "react";
import { useTranslation } from "react-i18next";
import {
  formatPermissionGroupLabel,
  formatPermissionLabel,
} from "../utils/roleDisplay";
import type { PermissionMetaItem } from "../pages/org/types";

type PermissionMatrixPickerProps = {
  catalog: PermissionMetaItem[];
  value?: string[];
  onChange?: (next: string[]) => void;
};

const HIGH_RISK_PERMISSIONS = new Set([
  "platform.roles:write",
  "platform.settings:write",
  "platform.gateway:write",
  "platform.audit:write",
  "platform.send_logs:write",
  "org.roles:write",
  "org.settings:write",
  "org.gateway:write",
]);

function splitPermissionCode(code: string): { resource: string; action: string } {
  const idx = code.lastIndexOf(":");
  if (idx <= 0) {
    return { resource: code, action: "" };
  }
  return {
    resource: code.slice(0, idx),
    action: code.slice(idx + 1),
  };
}

export function PermissionMatrixPicker({
  catalog,
  value = [],
  onChange,
}: PermissionMatrixPickerProps) {
  const { t } = useTranslation();

  const selectedSet = useMemo(() => new Set(value), [value]);
  const catalogCodeSet = useMemo(
    () => new Set(catalog.map((item) => item.code)),
    [catalog],
  );

  const grouped = useMemo(() => {
    const order: string[] = [];
    const map = new Map<string, PermissionMetaItem[]>();
    for (const item of catalog) {
      const groupKey = (item.group || "other").trim().toLowerCase();
      if (!map.has(groupKey)) {
        order.push(groupKey);
        map.set(groupKey, []);
      }
      map.get(groupKey)!.push(item);
    }
    return order.map((group) => ({
      group,
      items: map.get(group)!,
    }));
  }, [catalog]);

  function emitOrdered(nextSet: Set<string>) {
    const ordered: string[] = [];
    for (const item of catalog) {
      if (nextSet.has(item.code)) {
        ordered.push(item.code);
      }
    }
    for (const code of nextSet) {
      if (!catalogCodeSet.has(code)) {
        ordered.push(code);
      }
    }
    onChange?.(ordered);
  }

  function togglePermission(code: string, checked: boolean) {
    const next = new Set(selectedSet);
    const { resource, action } = splitPermissionCode(code);
    if (checked) {
      next.add(code);
      if (action && action !== "read") {
        const readCode = `${resource}:read`;
        if (catalogCodeSet.has(readCode)) {
          next.add(readCode);
        }
      }
    } else {
      next.delete(code);
      if (action === "read") {
        for (const item of catalog) {
          const parsed = splitPermissionCode(item.code);
          if (parsed.resource === resource && parsed.action !== "read") {
            next.delete(item.code);
          }
        }
      }
    }
    emitOrdered(next);
  }

  function applyGroupPreset(
    items: PermissionMetaItem[],
    mode: "all" | "read_only" | "clear",
  ) {
    const next = new Set(selectedSet);
    for (const item of items) {
      const { action } = splitPermissionCode(item.code);
      if (mode === "all") {
        next.add(item.code);
      } else if (mode === "read_only") {
        if (action === "read") {
          next.add(item.code);
        } else {
          next.delete(item.code);
        }
      } else {
        next.delete(item.code);
      }
    }
    emitOrdered(next);
  }

  return (
    <Space direction="vertical" size={12} style={{ width: "100%" }}>
      <Typography.Text type="secondary" style={{ fontSize: 12 }}>
        {t("rbacPermissionUI.writeImpliesReadHint", {
          defaultValue:
            "勾选写入或审核权限时将自动联动勾选同模块只读权限；取消只读权限将同步取消对应写入权限。",
        })}
      </Typography.Text>
      {grouped.map(({ group, items }) => {
        const hasRead = items.some(
          (item) => splitPermissionCode(item.code).action === "read",
        );
        const hasNonRead = items.some(
          (item) => splitPermissionCode(item.code).action !== "read",
        );
        return (
          <div
            key={group}
            style={{
              border: "1px solid #f0f0f0",
              borderRadius: 10,
              padding: "10px 14px",
              background: "#fafafa",
            }}
          >
            <div
              style={{
                display: "flex",
                alignItems: "center",
                justifyContent: "space-between",
                gap: 8,
                marginBottom: 8,
                flexWrap: "wrap",
              }}
            >
              <Typography.Text strong>
                {formatPermissionGroupLabel(t, group)}
              </Typography.Text>
              <Space size={4}>
                {hasRead && hasNonRead ? (
                  <Button
                    type="link"
                    size="small"
                    style={{ padding: "0 4px", height: 22 }}
                    onClick={() => applyGroupPreset(items, "read_only")}
                  >
                    {t("rbacPermissionUI.readOnly", { defaultValue: "仅只读" })}
                  </Button>
                ) : null}
                <Button
                  type="link"
                  size="small"
                  style={{ padding: "0 4px", height: 22 }}
                  onClick={() => applyGroupPreset(items, "all")}
                >
                  {t("rbacPermissionUI.selectAll", { defaultValue: "全选" })}
                </Button>
                <Button
                  type="link"
                  size="small"
                  style={{ padding: "0 4px", height: 22 }}
                  onClick={() => applyGroupPreset(items, "clear")}
                >
                  {t("rbacPermissionUI.clear", { defaultValue: "清空" })}
                </Button>
              </Space>
            </div>
            <div
              style={{
                display: "flex",
                flexDirection: "column",
                gap: 8,
              }}
            >
              {items.map((item) => {
                const { action } = splitPermissionCode(item.code);
                const isHighRisk = HIGH_RISK_PERMISSIONS.has(item.code);
                const actionTag =
                  action === "read" ? (
                    <Tag color="blue" style={{ marginInlineEnd: 0 }}>
                      {t("rbacPermissionUI.tagRead", { defaultValue: "只读" })}
                    </Tag>
                  ) : action === "review" ? (
                    <Tag color="purple" style={{ marginInlineEnd: 0 }}>
                      {t("rbacPermissionUI.tagReview", { defaultValue: "审核" })}
                    </Tag>
                  ) : (
                    <Tag color="orange" style={{ marginInlineEnd: 0 }}>
                      {t("rbacPermissionUI.tagWrite", { defaultValue: "写入" })}
                    </Tag>
                  );
                return (
                  <label
                    key={item.code}
                    style={{
                      display: "flex",
                      alignItems: "flex-start",
                      gap: 8,
                      cursor: "pointer",
                      padding: "6px 8px",
                      borderRadius: 6,
                      background: "#ffffff",
                      border: "1px solid #f0f0f0",
                    }}
                  >
                    <Checkbox
                      checked={selectedSet.has(item.code)}
                      onChange={(e) =>
                        togglePermission(item.code, e.target.checked)
                      }
                      style={{ marginTop: 2 }}
                    />
                    <div style={{ flex: 1, minWidth: 0 }}>
                      <div
                        style={{
                          display: "flex",
                          alignItems: "center",
                          gap: 6,
                          flexWrap: "wrap",
                        }}
                      >
                        <Typography.Text style={{ fontSize: 13 }}>
                          {formatPermissionLabel(t, item.code, item.label)}
                        </Typography.Text>
                        {actionTag}
                        {isHighRisk ? (
                          <Tag color="red" style={{ marginInlineEnd: 0 }}>
                            {t("rbacPermissionUI.tagHighRisk", {
                              defaultValue: "高危",
                            })}
                          </Tag>
                        ) : null}
                      </div>
                      <Typography.Text
                        type="secondary"
                        style={{ fontSize: 12, display: "block", marginTop: 2 }}
                      >
                        {item.code}
                      </Typography.Text>
                    </div>
                  </label>
                );
              })}
            </div>
          </div>
        );
      })}
    </Space>
  );
}
