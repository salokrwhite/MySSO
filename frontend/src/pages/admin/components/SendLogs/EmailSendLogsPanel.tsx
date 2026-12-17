import { useAdminI18n } from "../../i18n";
import type { EmailSendLog } from "../../types";
import { SendLogsPanel, type SendLogsPanelProps } from "./SendLogsPanel";

type EmailSendLogsPanelProps = Omit<
  SendLogsPanelProps<EmailSendLog>,
  | "cardTitle"
  | "searchPlaceholder"
  | "targetColumnTitle"
  | "targetDataIndex"
  | "getTargetValue"
  | "shouldShowMobileAccountEmail"
>;

export function EmailSendLogsPanel(props: EmailSendLogsPanelProps) {
  const { t } = useAdminI18n();
  return (
    <SendLogsPanel<EmailSendLog>
      {...props}
      cardTitle={t("admin.emailSendLogs")}
      searchPlaceholder={t("admin.searchByTargetEmail")}
      targetColumnTitle={t("admin.targetEmail")}
      targetDataIndex="target_email"
      getTargetValue={(record) => record.target_email}
      shouldShowMobileAccountEmail={(record) =>
        Boolean(
          record.account_email && record.account_email !== record.target_email,
        )
      }
    />
  );
}
