import {
  ApartmentOutlined,
  DashboardOutlined,
  RightOutlined,
  UserOutlined,
} from "@ant-design/icons";
import { Avatar, Card, Spin, Tag, Typography, message } from "antd";
import { useEffect, useState } from "react";
import { useLocation, useNavigate } from "react-router-dom";
import { useTranslation } from "react-i18next";
import {
  fetchAndSyncIdentityContext,
  readIdentityContext,
  switchActiveIdentity,
  type IdentityOption,
  type StoredIdentityContext,
} from "../../identitySession";
import { buildSearchString } from "../../utils/urlState";
import { formatBuiltinRoleLabel } from "../../utils/roleDisplay";
import { formatOrgApiError } from "../../utils/orgErrorMessage";
import { applyPreferredLocaleFromSession } from "../../i18n/accountLocalePreference";

export function SelectIdentityPage() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const location = useLocation();
  const sharedSearch = buildSearchString(location.search);
  const [messageApi, contextHolder] = message.useMessage();
  const [ctx, setCtx] = useState<StoredIdentityContext | null>(() =>
    readIdentityContext(),
  );
  const [loading, setLoading] = useState(!ctx);
  const [selectingKey, setSelectingKey] = useState("");

  useEffect(() => {
    let active = true;
    void Promise.all([
      fetchAndSyncIdentityContext(),
      applyPreferredLocaleFromSession().catch(() => undefined),
    ])
      .then(([nextCtx]) => {
        if (!active) return;
        setCtx(nextCtx);
        if (nextCtx.identities.length === 1) {
          navigate(`${nextCtx.identities[0].entry_path}${sharedSearch}`, {
            replace: true,
          });
        }
      })
      .catch(() => {
        if (active) {
          navigate("/login", { replace: true });
        }
      })
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, [navigate, sharedSearch]);

  async function handleSelect(item: IdentityOption) {
    const key = `${item.type}:${item.org_id || ""}`;
    setSelectingKey(key);
    try {
      const targetOrgId =
        item.type === "org"
          ? item.org_id || ""
          : item.type === "platform_admin"
            ? "platform_admin"
            : "";
      const chosen = await switchActiveIdentity(targetOrgId);
      navigate(`${chosen.entry_path || item.entry_path}${sharedSearch}`, {
        replace: true,
      });
    } catch (err) {
      messageApi.error(
        formatOrgApiError(t, err, t("common.loadingFailed")),
      );
    } finally {
      setSelectingKey("");
    }
  }

  return (
    <div
      style={{
        minHeight: "100vh",
        display: "flex",
        alignItems: "center",
        justifyContent: "center",
        padding: 24,
        background: "#f5f7fa",
      }}
    >
      {contextHolder}
      <Card
        style={{
          width: "100%",
          maxWidth: 520,
          borderRadius: 20,
          boxShadow: "0 20px 50px rgba(15, 23, 42, 0.08)",
        }}
        styles={{ body: { padding: 32 } }}
      >
        <Typography.Title level={3} style={{ marginTop: 0, marginBottom: 8 }}>
          {t("identity.selectTitle")}
        </Typography.Title>
        <Typography.Paragraph type="secondary" style={{ marginBottom: 24 }}>
          {t("identity.selectDesc")}
        </Typography.Paragraph>

        {loading ? (
          <div style={{ textAlign: "center", padding: "32px 0" }}>
            <Spin />
          </div>
        ) : (
          <div style={{ display: "flex", flexDirection: "column", gap: 12 }}>
            {(ctx?.identities || []).map((item) => {
              const key = `${item.type}:${item.org_id || ""}`;
              const isBusy = selectingKey === key;
              const label =
                item.type === "personal"
                  ? t("identity.personalAccount")
                  : item.type === "platform_admin"
                    ? t("identity.platformAdminConsole")
                    : item.name;
              const subLabel =
                item.type === "personal"
                  ? t("identity.personalAccountDesc")
                  : item.type === "platform_admin"
                    ? t("identity.platformAdminDesc")
                    : item.org_slug
                      ? `@${item.org_slug}`
                      : "";
              const icon =
                item.type === "personal" ? (
                  <UserOutlined />
                ) : item.type === "platform_admin" ? (
                  <DashboardOutlined />
                ) : (
                  <ApartmentOutlined />
                );

              return (
                <div
                  key={key}
                  role="button"
                  tabIndex={0}
                  onClick={() => !selectingKey && void handleSelect(item)}
                  onKeyDown={(e) => {
                    if ((e.key === "Enter" || e.key === " ") && !selectingKey) {
                      e.preventDefault();
                      void handleSelect(item);
                    }
                  }}
                  style={{
                    display: "flex",
                    alignItems: "center",
                    justifyContent: "space-between",
                    gap: 14,
                    padding: "14px 16px",
                    borderRadius: 14,
                    border: "1px solid #e5e7eb",
                    background: "#ffffff",
                    cursor: selectingKey ? "wait" : "pointer",
                    opacity: selectingKey && !isBusy ? 0.6 : 1,
                    transition: "border-color 0.18s ease, box-shadow 0.18s ease",
                  }}
                >
                  <div
                    style={{
                      display: "flex",
                      alignItems: "center",
                      gap: 12,
                      minWidth: 0,
                    }}
                  >
                    <Avatar
                      size={42}
                      src={item.logo_url || undefined}
                      icon={icon}
                      style={{
                        backgroundColor:
                          item.type === "platform_admin"
                            ? "#1677ff"
                            : item.type === "org"
                              ? "#0f766e"
                              : "#6b7280",
                        flexShrink: 0,
                      }}
                    />
                    <div style={{ minWidth: 0 }}>
                      <div
                        style={{
                          display: "flex",
                          alignItems: "center",
                          gap: 8,
                          flexWrap: "wrap",
                        }}
                      >
                        <Typography.Text strong>{label}</Typography.Text>
                        {item.role_names?.slice(0, 2).map((rn, idx) => (
                          <Tag key={`${item.roles?.[idx] || rn}-${idx}`} style={{ margin: 0 }}>
                            {formatBuiltinRoleLabel(t, item.roles?.[idx], rn)}
                          </Tag>
                        ))}
                      </div>
                      {subLabel ? (
                        <Typography.Text
                          type="secondary"
                          style={{ fontSize: 12 }}
                        >
                          {subLabel}
                        </Typography.Text>
                      ) : null}
                    </div>
                  </div>
                  {isBusy ? <Spin size="small" /> : <RightOutlined style={{ color: "#9ca3af" }} />}
                </div>
              );
            })}
          </div>
        )}
      </Card>
    </div>
  );
}
