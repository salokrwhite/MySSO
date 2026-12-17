import { Card, Tabs, Typography } from "antd";
import { useEffect, useRef } from "react";
import { getSettingsTabMeta } from "../../constants";
import { useAdminI18n } from "../../i18n";
import type { SettingsTabKey } from "../../types";
import {
  SettingsTabContent,
  type SettingsTabContentProps,
} from "./SettingsTabContent";

export type SystemSettingsPanelProps = Omit<
  SettingsTabContentProps,
  "tabKey"
> & {
  activeSettingsTab: SettingsTabKey;
  onTabChange: (key: string) => void;
  tabs: Array<{ key: SettingsTabKey; label: string }>;
};

export function SystemSettingsPanel({
  activeSettingsTab,
  onTabChange,
  tabs,
  ...tabContentProps
}: SystemSettingsPanelProps) {
  const { t } = useAdminI18n();
  const settingsTabMeta = getSettingsTabMeta(t);
  const scrollBodyRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (scrollBodyRef.current) {
      scrollBodyRef.current.scrollTop = 0;
    }
  }, [activeSettingsTab]);

  return (
    <Card className="settings-shell-card">
      <div className="settings-tabs-header">
        <Tabs
          activeKey={activeSettingsTab}
          className="settings-tabs"
          items={tabs.map((item) => ({
            key: item.key,
            label: item.label,
          }))}
          onChange={onTabChange}
        />
      </div>

      <div ref={scrollBodyRef} className="settings-scroll-body">
        <div className="settings-section-head">
          <Typography.Title level={5} style={{ marginBottom: 4 }}>
            {settingsTabMeta[activeSettingsTab].title}
          </Typography.Title>
          <Typography.Text type="secondary">
            {settingsTabMeta[activeSettingsTab].description}
          </Typography.Text>
        </div>

        <SettingsTabContent tabKey={activeSettingsTab} {...tabContentProps} />
      </div>
    </Card>
  );
}
