import { useAdminI18n } from "../../i18n";
import type { PhoneSendLog } from "../../types";
import { SendLogsPanel, type SendLogsPanelProps } from "./SendLogsPanel";

type PhoneSendLogsPanelProps = Omit<
  SendLogsPanelProps<PhoneSendLog>,
  | "cardTitle"
  | "searchPlaceholder"
  | "targetColumnTitle"
  | "targetDataIndex"
  | "getTargetValue"
  | "shouldShowMobileAccountEmail"
>;

export function PhoneSendLogsPanel(props: PhoneSendLogsPanelProps) {
  const { t } = useAdminI18n();
  return (
    <SendLogsPanel<PhoneSendLog>
      {...props}
      cardTitle={t("admin.smsSendLogs")}
      searchPlaceholder={t("admin.searchByPhoneNumber")}
      targetColumnTitle={t("admin.targetPhone")}
      targetDataIndex="target_phone"
      getTargetValue={(record) => record.target_phone}
    />
  );
}
