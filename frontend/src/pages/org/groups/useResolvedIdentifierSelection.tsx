import { CopyOutlined } from "@ant-design/icons";
import { Alert, Button, Checkbox, Space, Typography } from "antd";
import type { MessageInstance } from "antd/es/message/interface";
import { useCallback, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { copyTextToClipboard } from "../../../utils/clipboard";
import { formatOrgApiError } from "../../../utils/orgErrorMessage";
import { orgApi } from "../services/orgApi";
import type { OrgGroupResolveItem } from "../types";
import { MemberIdentityCell } from "./MemberIdentityCell";

export function useResolvedIdentifierSelection(
  orgId: string,
  groupId: string | undefined,
  messageApi: MessageInstance,
) {
  const { t } = useTranslation();
  const [resolving, setResolving] = useState(false);
  const [matched, setMatched] = useState<OrgGroupResolveItem[]>([]);
  const [notFound, setNotFound] = useState<string[]>([]);
  const [selectedIds, setSelectedIds] = useState<string[]>([]);
  const [hasResolved, setHasResolved] = useState(false);
  const reqSeqRef = useRef(0);

  const reset = useCallback(() => {
    reqSeqRef.current += 1;
    setResolving(false);
    setMatched([]);
    setNotFound([]);
    setSelectedIds([]);
    setHasResolved(false);
  }, []);

  const resolveIdentifiers = useCallback(
    async (identifiers: string[]) => {
      if (!groupId) return false;
      const seq = ++reqSeqRef.current;
      setResolving(true);
      try {
        const res = await orgApi.resolveGroupMemberIdentifiers(
          orgId,
          groupId,
          identifiers,
        );
        if (seq !== reqSeqRef.current) {
          return false;
        }
        const nextMatched = res.matched || [];
        setMatched(nextMatched);
        setNotFound(res.not_found || []);
        setSelectedIds(
          nextMatched
            .filter((item) => !item.already_in_group)
            .map((item) => item.member.user_id),
        );
        setHasResolved(true);
        return true;
      } catch (err) {
        if (seq === reqSeqRef.current) {
          messageApi.error(formatOrgApiError(t, err, t("common.loadingFailed")));
        }
        return false;
      } finally {
        if (seq === reqSeqRef.current) {
          setResolving(false);
        }
      }
    },
    [groupId, messageApi, orgId, t],
  );

  const newItems = useMemo(
    () => matched.filter((item) => !item.already_in_group),
    [matched],
  );
  const existingItems = useMemo(
    () => matched.filter((item) => item.already_in_group),
    [matched],
  );

  return {
    resolving,
    matched,
    notFound,
    selectedIds,
    setSelectedIds,
    hasResolved,
    newItems,
    existingItems,
    reset,
    resolveIdentifiers,
  };
}

type ResolvedIdentifierResultListProps = {
  readyItems: OrgGroupResolveItem[];
  notFoundItems: string[];
  selectedIds: string[];
  onSelectIds: (ids: string[]) => void;
  messageApi: MessageInstance;
};

export function ResolvedIdentifierResultList({
  readyItems,
  notFoundItems,
  selectedIds,
  onSelectIds,
  messageApi,
}: ResolvedIdentifierResultListProps) {
  const { t } = useTranslation();

  async function handleCopyNotFound() {
    const escaped = notFoundItems.map((cell) => {
      const s = String(cell ?? "");
      return /^[=+\-@\t\r]/.test(s) ? `'${s}` : s;
    });
    const ok = await copyTextToClipboard(escaped.join("\n"));
    if (ok) {
      messageApi.success(t("orgWorkspace.copied"));
    } else {
      messageApi.error(t("common.operationFailed"));
    }
  }

  return (
    <Space direction="vertical" size={10} style={{ width: "100%" }}>
      {notFoundItems.length > 0 ? (
        <Alert
          type="warning"
          showIcon
          title={t("orgWorkspace.groupPasteNotFoundTitle", {
            count: notFoundItems.length,
          })}
          description={
            <Space direction="vertical" size={6} style={{ width: "100%" }}>
              <Typography.Text style={{ wordBreak: "break-all" }}>
                {notFoundItems.slice(0, 20).join(", ")}
                {notFoundItems.length > 20 ? " ..." : ""}
              </Typography.Text>
              <div>
                <Button
                  size="small"
                  icon={<CopyOutlined />}
                  onClick={() => void handleCopyNotFound()}
                >
                  {t("orgWorkspace.groupCopyNotFound")}
                </Button>
              </div>
            </Space>
          }
        />
      ) : null}

      {readyItems.length > 0 ? (
        <div
          style={{
            border: "1px solid #f0f0f0",
            borderRadius: 10,
            padding: 10,
            maxHeight: 220,
            overflowY: "auto",
          }}
        >
          <Checkbox.Group
            value={selectedIds}
            onChange={(vals) => onSelectIds(vals as string[])}
            style={{ width: "100%" }}
          >
            <Space direction="vertical" size={8} style={{ width: "100%" }}>
              {readyItems.map((item) => (
                <Checkbox
                  key={item.member.user_id}
                  value={item.member.user_id}
                >
                  <MemberIdentityCell
                    displayName={item.member.display_name}
                    email={item.member.email}
                    userId={item.member.user_id}
                    employeeNo={item.member.employee_no}
                    accountType={item.member.account_type}
                    status={item.member.status}
                    compact
                  />
                </Checkbox>
              ))}
            </Space>
          </Checkbox.Group>
        </div>
      ) : (
        <Alert
          type="info"
          showIcon
          title={t("orgWorkspace.groupPasteNoNewMembers")}
        />
      )}
    </Space>
  );
}
