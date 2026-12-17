import {
  Button,
  DatePicker,
  Descriptions,
  Drawer,
  Empty,
  Modal,
  Pagination,
  Space,
  Tag,
  Timeline,
  Typography,
  message,
} from "antd";
import { ReloadOutlined } from "@ant-design/icons";
import type { Dayjs } from "dayjs";
import dayjs from "dayjs";
import { useEffect, useMemo, useState } from "react";
import { formatDateTime } from "../../../../utils/dateTime";
import { useAdminI18n } from "../../i18n";
import {
  deleteUserOperationLogs,
  listUserOperationLogs,
} from "../../services/adminApi";
import type { User, UserOperationLog } from "../../types";
import {
  formatDetailFieldLabel,
  formatDetailValue,
  formatLogAction,
} from "../../utils/logFormat";

const pageSizeOptions = ["10", "20", "50", "100"];

type UserOperationLogsModalProps = {
  open: boolean;
  user?: User;
  isMobile?: boolean;
  onCancel: () => void;
};

export function UserOperationLogsModal({
  open,
  user,
  isMobile,
  onCancel,
}: UserOperationLogsModalProps) {
  const { t, tDynamic, locale } = useAdminI18n();
  const [messageApi, contextHolder] = message.useMessage();
  const [logs, setLogs] = useState<UserOperationLog[]>([]);
  const [loading, setLoading] = useState(false);
  const [deleting, setDeleting] = useState(false);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(10);
  const [total, setTotal] = useState(0);
  const [range, setRange] = useState<[Dayjs | null, Dayjs | null] | null>(null);

  useEffect(() => {
    if (!open) {
      setLogs([]);
      setPage(1);
      setPageSize(10);
      setTotal(0);
      setRange(null);
      return;
    }
    if (!user) {
      return;
    }
    setPage(1);
  }, [open, user]);

  useEffect(() => {
    if (!open || !user) {
      return;
    }
    let cancelled = false;
    setLoading(true);
    void listUserOperationLogs(user.id, page, pageSize)
      .then((result) => {
        if (cancelled) {
          return;
        }
        setLogs(result.items);
        setTotal(result.total);
      })
      .catch((err) => {
        if (!cancelled) {
          messageApi.error(
            err instanceof Error ? err.message : t("admin.failedToLoadAccountOperation"),
          );
        }
      })
      .finally(() => {
        if (!cancelled) {
          setLoading(false);
        }
      });
    return () => {
      cancelled = true;
    };
  }, [messageApi, open, page, pageSize, t, user]);

  const timelineItems = useMemo(
    () =>
      logs.map((log) => {
        const detailEntries = Object.entries(log.detail || {}).filter(([, value]) => {
          if (value === null || value === undefined || value === "") {
            return false;
          }
          if (Array.isArray(value) && value.length === 0) {
            return false;
          }
          return true;
        });

        const renderHumanValue = (key: string, value: unknown) => {
          if (typeof value === "boolean") {
            return (
              <Tag color={value ? "green" : "default"}>
                {value ? t("admin.on") : t("admin.off")}
              </Tag>
            );
          }
          if (key === "acr" && typeof value === "string") {
            const suffix = value.replace(/^urn:mysso:acr:/, "");
            const acrKey = `log.acr.${suffix}`;
            const translated = tDynamic(acrKey);
            return <Tag color="blue">{translated !== acrKey ? translated : value}</Tag>;
          }
          if (key === "scopes" && Array.isArray(value)) {
            return (
              <Space wrap size={[4, 4]}>
                {value.map((scope) => (
                  <Tag key={String(scope)}>{String(scope)}</Tag>
                ))}
              </Space>
            );
          }
          if (Array.isArray(value)) {
            return (
              <Space wrap size={[4, 4]}>
                {value.map((item, idx) => (
                  <Tag key={`${key}-${idx}`}>{String(item)}</Tag>
                ))}
              </Space>
            );
          }
          return (
            <Typography.Text style={{ wordBreak: "break-all" }}>
              {formatDetailValue(value)}
            </Typography.Text>
          );
        };

        return {
          children: (
            <Space direction="vertical" size={8} style={{ width: "100%" }}>
              <Space size={8} wrap>
                <Typography.Text strong>
                  {formatLogAction(log.action, tDynamic)}
                </Typography.Text>
                <Typography.Text type="secondary">
                  {formatDateTime(log.created_at, locale)}
                </Typography.Text>
              </Space>
              {detailEntries.length > 0 ? (
                <Descriptions bordered size="small" column={1}>
                  {detailEntries.map(([key, value]) => (
                    <Descriptions.Item key={key} label={formatDetailFieldLabel(key, tDynamic)}>
                      {renderHumanValue(key, value)}
                    </Descriptions.Item>
                  ))}
                </Descriptions>
              ) : (
                <Typography.Text type="secondary">{t("admin.noAdditionalDetails")}</Typography.Text>
              )}
            </Space>
          ),
        };
      }),
    [locale, logs, t, tDynamic],
  );

  async function refreshCurrentPage(
    targetPage = page,
    targetPageSize = pageSize,
  ) {
    if (!user) {
      return;
    }
    setLoading(true);
    try {
      const result = await listUserOperationLogs(
        user.id,
        targetPage,
        targetPageSize,
      );
      setLogs(result.items);
      setTotal(result.total);
      setPage(result.page);
      setPageSize(result.page_size);
    } catch (err) {
      messageApi.error(
        err instanceof Error ? err.message : t("admin.failedToRefreshAccountOperation"),
      );
    } finally {
      setLoading(false);
    }
  }

  async function handleDelete(deleteAll: boolean) {
    if (!user) {
      return;
    }
    if (!deleteAll && (!range || !range[0] || !range[1])) {
      messageApi.warning(t("admin.pleaseSelectADeletionTime"));
      return;
    }
    setDeleting(true);
    try {
      await deleteUserOperationLogs(user.id, {
        delete_all: deleteAll,
        start_at: deleteAll
          ? undefined
          : range?.[0]?.startOf("day").toISOString(),
        end_at: deleteAll ? undefined : range?.[1]?.endOf("day").toISOString(),
      });
      messageApi.success(
        deleteAll
          ? t("admin.deletedAllOperationLogsFor")
          : t("admin.deletedOperationLogsWithinThe"),
      );
      await refreshCurrentPage(1, pageSize);
    } catch (err) {
      messageApi.error(
        err instanceof Error ? err.message : t("admin.failedToDeleteAccountOperation"),
      );
    } finally {
      setDeleting(false);
    }
  }

  return (
    <Drawer
      title={user ? t("admin.accountOperationLogs2", { email: user.email }) : t("admin.accountOperationLogs")}
      open={open}
      width={isMobile ? "100vw" : 820}
      placement="right"
      destroyOnHidden
      onClose={onCancel}
    >
      {contextHolder}
      {user ? (
        <Space direction="vertical" size={16} style={{ width: "100%" }}>
          <Descriptions bordered column={1} size="small">
            <Descriptions.Item label={t("admin.userId")}>{user.id}</Descriptions.Item>
            <Descriptions.Item label={t("admin.email2")}>{user.email}</Descriptions.Item>
            <Descriptions.Item label={t("admin.displayName")}>
              {user.display_name || "-"}
            </Descriptions.Item>
            <Descriptions.Item label={t("admin.phone")}>
              {user.phone || "-"}
            </Descriptions.Item>
          </Descriptions>

          <Space
            wrap
            style={{ justifyContent: "space-between", width: "100%" }}
          >
            <Space wrap>
              <Button
                icon={<ReloadOutlined />}
                loading={loading}
                onClick={() => void refreshCurrentPage()}
              >
                {t("admin.refresh")}
              </Button>
              <DatePicker.RangePicker
                showTime={false}
                value={range}
                onChange={(value) =>
                  setRange((value as [Dayjs | null, Dayjs | null]) ?? null)
                }
                presets={[
                  {
                    label: t("admin.last7Days"),
                    value: [dayjs().subtract(6, "day"), dayjs()],
                  },
                  {
                    label: t("admin.last30Days"),
                    value: [dayjs().subtract(29, "day"), dayjs()],
                  },
                ]}
              />
              <Button
                danger
                loading={deleting}
                onClick={() => void handleDelete(false)}
              >
                {t("admin.deleteLogsInRange")}
              </Button>
            </Space>
            <Button
              danger
              loading={deleting}
              onClick={() => {
                Modal.confirm({
                  title: t("admin.deleteAllOperationLogsFor"),
                  content: t("admin.thisActionCannotBeUndone2"),
                  okText: t("admin.confirmDelete"),
                  cancelText: t("admin.cancel"),
                  okButtonProps: { danger: true },
                  onOk: () => handleDelete(true),
                });
              }}
            >
              {t("admin.deleteAllLogs")}
            </Button>
          </Space>

          {timelineItems.length > 0 ? (
            <Timeline items={timelineItems} />
          ) : (
            <Empty description={loading ? t("admin.loading") : t("admin.noOperationLogsYet")} />
          )}

          <Pagination
            current={page}
            pageSize={pageSize}
            total={total}
            showSizeChanger
            showQuickJumper
            pageSizeOptions={pageSizeOptions}
            showTotal={(value) => t("admin.totalItems", { count: value })}
            onChange={(nextPage, nextPageSize) => {
              setPage(nextPage);
              setPageSize(nextPageSize);
            }}
          />
        </Space>
      ) : null}
    </Drawer>
  );
}
