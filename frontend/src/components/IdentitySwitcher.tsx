import {
  ApartmentOutlined,
  DashboardOutlined,
  SwapOutlined,
  UserOutlined,
} from "@ant-design/icons";
import { Button, Dropdown, message } from "antd";
import type { MenuProps } from "antd";
import { useEffect, useState } from "react";
import { useLocation, useNavigate } from "react-router-dom";
import { useTranslation } from "react-i18next";
import {
  fetchAndSyncIdentityContext,
  readIdentityContext,
  switchActiveIdentity,
  type IdentityOption,
  type StoredIdentityContext,
} from "../identitySession";
import { buildSearchString } from "../utils/urlState";
import { sanitizeInternalPath } from "../utils/safeRedirect";
import { formatOrgApiError } from "../utils/orgErrorMessage";

type IdentitySwitcherProps = {
  buttonType?: "default" | "text" | "link";
  compact?: boolean;
  className?: string;
  onSwitched?: () => void;
};

export function IdentitySwitcher({
  buttonType = "default",
  compact = false,
  className,
  onSwitched,
}: IdentitySwitcherProps) {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const location = useLocation();
  const sharedSearch = buildSearchString(location.search);
  const [messageApi, contextHolder] = message.useMessage();
  const [ctx, setCtx] = useState<StoredIdentityContext | null>(() =>
    readIdentityContext(),
  );
  const [switching, setSwitching] = useState(false);

  useEffect(() => {
    const syncFromStorage = () => setCtx(readIdentityContext());
    window.addEventListener("identity-context-updated", syncFromStorage);
    if (!readIdentityContext()) {
      void fetchAndSyncIdentityContext()
        .then(setCtx)
        .catch(() => undefined);
    }
    return () =>
      window.removeEventListener("identity-context-updated", syncFromStorage);
  }, []);

  const identities = ctx?.identities || [];
  if (identities.length <= 1) {
    return null;
  }

  const currentOrgId = location.pathname.startsWith("/org/")
    ? location.pathname.split("/").filter(Boolean)[1] || ""
    : "";
  const currentType = location.pathname.startsWith("/admin")
    ? "platform_admin"
    : location.pathname.startsWith("/org/")
      ? "org"
      : "personal";

  const activeIdentity = identities.find((item) => {
    if (currentType === "org") {
      return item.type === "org" && item.org_id === currentOrgId;
    }
    return item.type === currentType;
  });

  const currentLabel =
    activeIdentity?.type === "personal"
      ? t("identity.personalAccount")
      : activeIdentity?.type === "platform_admin"
        ? t("identity.platformAdminConsole")
        : activeIdentity?.name || t("identity.switchIdentity");

  async function handlePick(item: IdentityOption) {
    setSwitching(true);
    try {
      const targetOrgId =
        item.type === "org"
          ? item.org_id || ""
          : item.type === "platform_admin"
            ? "platform_admin"
            : "";
      const chosen = await switchActiveIdentity(targetOrgId);
      const safeEntry = sanitizeInternalPath(
        chosen.entry_path || item.entry_path,
        "/me",
      );
      onSwitched?.();
      navigate(`${safeEntry}${sharedSearch}`);
    } catch (err) {
      messageApi.error(
        formatOrgApiError(t, err, t("common.loadingFailed")),
      );
    } finally {
      setSwitching(false);
    }
  }

  const menuItems: MenuProps["items"] = identities.map((item) => ({
    key: `${item.type}:${item.org_id || ""}`,
    icon:
      item.type === "personal" ? (
        <UserOutlined />
      ) : item.type === "platform_admin" ? (
        <DashboardOutlined />
      ) : (
        <ApartmentOutlined />
      ),
    label:
      item.type === "personal"
        ? t("identity.personalAccount")
        : item.type === "platform_admin"
          ? t("identity.platformAdminConsole")
          : item.name,
    onClick: () => void handlePick(item),
  }));

  return (
    <>
      {contextHolder}
      <Dropdown
        trigger={["click"]}
        menu={{
          items: menuItems,
          selectedKeys: [
            `${currentType}:${currentType === "org" ? currentOrgId : ""}`,
          ],
        }}
      >
        <Button
          type={buttonType}
          className={className}
          icon={<SwapOutlined />}
          loading={switching}
          title={currentLabel}
          aria-label={t("identity.switchIdentity")}
          style={
            buttonType === "link"
              ? { paddingInline: 0 }
              : compact
                ? undefined
                : { maxWidth: 200 }
          }
        >
          {compact ? null : (
            <span
              style={{
                display: "inline-block",
                maxWidth: 150,
                overflow: "hidden",
                textOverflow: "ellipsis",
                whiteSpace: "nowrap",
                verticalAlign: "bottom",
              }}
            >
              {currentLabel}
            </span>
          )}
        </Button>
      </Dropdown>
    </>
  );
}
