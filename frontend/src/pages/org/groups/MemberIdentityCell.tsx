import { Space, Tag, Tooltip, Typography } from "antd";
import { useTranslation } from "react-i18next";

type MemberIdentityCellProps = {
  displayName?: string;
  email?: string;
  userId: string;
  employeeNo?: string;
  title?: string;
  accountType?: "personal" | "managed";
  status?: "active" | "suspended";
  departmentIds?: string[];
  deptPathMap?: Map<string, string>;
  compact?: boolean;
};

export function MemberIdentityCell({
  displayName,
  email,
  userId,
  employeeNo,
  title,
  accountType,
  status,
  departmentIds,
  deptPathMap,
  compact = false,
}: MemberIdentityCellProps) {
  const { t } = useTranslation();
  const primaryName = displayName || email || userId;
  const isManaged = accountType === "managed";
  const isSuspended = status === "suspended";

  const deptPaths = (departmentIds || [])
    .map((id) => deptPathMap?.get(id) || id)
    .filter(Boolean);

  const metaParts: string[] = [];
  if (email && email !== primaryName) metaParts.push(email);
  if (employeeNo) metaParts.push(`${t("orgWorkspace.employeeNo")}: ${employeeNo}`);
  if (title && !compact) metaParts.push(title);

  return (
    <div style={{ minWidth: 0 }}>
      <Space size={6} wrap align="center">
        <Typography.Text strong style={isSuspended ? { color: "#8c8c8c" } : undefined}>
          {primaryName}
        </Typography.Text>
        <Tag
          color={isManaged ? "blue" : "purple"}
          style={{ marginInlineEnd: 0, fontSize: 11, lineHeight: "18px" }}
        >
          {isManaged
            ? t("orgWorkspace.managedAccount")
            : t("orgWorkspace.personalAccount")}
        </Tag>
        {isSuspended ? (
          <Tag
            color="error"
            style={{ marginInlineEnd: 0, fontSize: 11, lineHeight: "18px" }}
          >
            {t("orgWorkspace.statusSuspended")}
          </Tag>
        ) : null}
      </Space>
      {metaParts.length > 0 ? (
        <div style={{ marginTop: 2 }}>
          <Typography.Text type="secondary" style={{ fontSize: 12 }}>
            {metaParts.join(" · ")}
          </Typography.Text>
        </div>
      ) : null}
      {!compact && deptPaths.length > 0 ? (
        <div style={{ marginTop: 4 }}>
          <Space size={4} wrap>
            {deptPaths.slice(0, 2).map((path) => (
              <Tooltip key={path} title={path}>
                <Tag
                  style={{
                    marginInlineEnd: 0,
                    fontSize: 11,
                    maxWidth: 200,
                    overflow: "hidden",
                    textOverflow: "ellipsis",
                    whiteSpace: "nowrap",
                  }}
                >
                  {path}
                </Tag>
              </Tooltip>
            ))}
            {deptPaths.length > 2 ? (
              <Tooltip title={deptPaths.slice(2).join("、")}>
                <Tag style={{ marginInlineEnd: 0, fontSize: 11 }}>
                  +{deptPaths.length - 2}
                </Tag>
              </Tooltip>
            ) : null}
          </Space>
        </div>
      ) : null}
    </div>
  );
}
