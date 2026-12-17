import { TwoLocaleModal } from "../../../../components/TwoLocaleModal";
import type { AccountLocale } from "../../../../i18n/accountLocale";
import { useAdminI18n } from "../../i18n";

type AdminLanguageModalProps = {
  open: boolean;
  currentLocale: AccountLocale;
  onClose: () => void;
  onSelect: (locale: AccountLocale) => void;
};

export function AdminLanguageModal({
  open,
  currentLocale,
  onClose,
  onSelect,
}: AdminLanguageModalProps) {
  const { t } = useAdminI18n();

  return (
    <TwoLocaleModal
      open={open}
      currentLocale={currentLocale}
      title={t("admin.language")}
      description={t("admin.chooseTheDisplayLanguageFor")}
      onClose={onClose}
      onSelect={onSelect}
    />
  );
}
