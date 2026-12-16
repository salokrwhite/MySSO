import { Card, Checkbox, Empty, Grid, List, Space, Table, Typography } from "antd";
import type { TablePaginationConfig, TableRowSelection } from "antd/es/table/interface";
import { useAdminI18n } from "../../i18n";
import type { EmailSendLog } from "../../types";

type EmailSendLogsTableProps = {
  logs: EmailSendLog[];
  pagination?: false | TablePaginationConfig;
  rowSelection?: TableRowSelection<EmailSendLog>;
};

function formatDateTime(value: string) {
  if (!value) {
    return "-";
  }
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) {
    return value.replace("T", " ").replace(/Z$/, "");
  }
  const year = date.getFullYear();
  const month = `${date.getMonth() + 1}`.padStart(2, "0");
  const day = `${date.getDate()}`.padStart(2, "0");
  const hours = `${date.getHours()}`.padStart(2, "0");
  const minutes = `${date.getMinutes()}`.padStart(2, "0");
  const seconds = `${date.getSeconds()}`.padStart(2, "0");
  return `${year}-${month}-${day} ${hours}:${minutes}:${seconds}`;
}

export function EmailSendLogsTable({ logs, pagination, rowSelection }: EmailSendLogsTableProps) {
  const { t } = useAdminI18n();
  const screens = Grid.useBreakpoint();
  const isMobile = Object.keys(screens).length > 0 ? !screens.md : false;

  if (isMobile) {
    const selectedKeys = new Set(
      (rowSelection?.selectedRowKeys || []).map((k) => String(k)),
    );
    const mobilePagination =
      pagination && typeof pagination === "object"
        ? {
            current: pagination.current,
            pageSize: pagination.pageSize,
            total: pagination.total,
            simple: true,
            onChange: pagination.onChange,
          }
        : { pageSize: 10, simple: true };

    return (
      <List
        dataSource={logs}
        locale={{ emptyText: <Empty /> }}
        pagination={mobilePagination}
        renderItem={(record) => {
          const checked = selectedKeys.has(record.id);
          return (
            <List.Item style={{ padding: "0 0 12px 0", borderBlockEnd: "none" }}>
              <Card
                size="small"
                style={{
                  width: "100%",
                  borderRadius: 12,
                  border: "1px solid rgba(18, 38, 58, 0.08)",
                }}
              >
                <Space direction="vertical" size={8} style={{ width: "100%" }}>
                  <div
                    style={{
                      display: "flex",
                      justifyContent: "space-between",
                      alignItems: "flex-start",
                      gap: 8,
                    }}
                  >
                    <Space size={8} align="start" style={{ minWidth: 0, flex: 1 }}>
                      {rowSelection?.onChange ? (
                        <Checkbox
                          checked={checked}
                          style={{ marginTop: 2 }}
                          onChange={(event) => {
                            const nextKeys = event.target.checked
                              ? Array.from(new Set([...selectedKeys, record.id]))
                              : Array.from(selectedKeys).filter((k) => k !== record.id);
                            const nextRows = logs.filter((item) => nextKeys.includes(item.id));
                            rowSelection.onChange?.(nextKeys, nextRows, { type: "single" });
                          }}
                        />
                      ) : null}
                      <div style={{ minWidth: 0, flex: 1 }}>
                        <Typography.Text strong style={{ wordBreak: "break-all" }}>
                          {record.target_email || "-"}
                        </Typography.Text>
                        <div>
                          <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                            {formatDateTime(record.created_at)}
                          </Typography.Text>
                        </div>
                      </div>
                    </Space>
                  </div>
                  {record.account_email && record.account_email !== record.target_email ? (
                    <div style={{ fontSize: 12 }}>
                      <Typography.Text type="secondary">
                        {t("admin.userAccount")}:{" "}
                      </Typography.Text>
                      <Typography.Text style={{ wordBreak: "break-all" }}>
                        {record.account_email}
                      </Typography.Text>
                    </div>
                  ) : null}
                  <div
                    style={{
                      padding: "8px 10px",
                      borderRadius: 8,
                      background: "#f8fafc",
                      border: "1px solid rgba(18, 38, 58, 0.06)",
                    }}
                  >
                    <Typography.Paragraph
                      style={{
                        marginBottom: 0,
                        whiteSpace: "pre-wrap",
                        wordBreak: "break-word",
                        fontSize: 13,
                      }}
                    >
                      {record.content || "-"}
                    </Typography.Paragraph>
                  </div>
                </Space>
              </Card>
            </List.Item>
          );
        }}
      />
    );
  }

  return (
    <Table
      rowKey="id"
      dataSource={logs}
      rowSelection={rowSelection}
      scroll={{ x: 1100 }}
      pagination={pagination ?? { pageSize: 10, showSizeChanger: true, pageSizeOptions: ["10", "20", "50", "100"] }}
      columns={[
        { title: t("admin.time"), dataIndex: "created_at", width: 180, render: (value: string) => formatDateTime(value) },
        {
          title: t("admin.messageContent"),
          dataIndex: "content",
          render: (value: string) => (
            <Typography.Paragraph style={{ marginBottom: 0, whiteSpace: "pre-wrap" }}>{value || "-"}</Typography.Paragraph>
          )
        },
        { title: t("admin.targetEmail"), dataIndex: "target_email", width: 220, render: (value: string) => value || "-" },
        { title: t("admin.userAccount"), dataIndex: "account_email", width: 220, render: (value: string) => value || "-" }
      ]}
    />
  );
}
