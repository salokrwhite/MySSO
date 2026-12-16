import {
  ApartmentOutlined,
  PlusOutlined,
  SearchOutlined,
} from "@ant-design/icons";
import {
  Button,
  Card,
  Empty,
  Form,
  Grid,
  Input,
  InputNumber,
  Modal,
  Popconfirm,
  Space,
  Spin,
  Tree,
  TreeSelect,
  Typography,
  message,
} from "antd";
import type { DataNode } from "antd/es/tree";
import type { Key } from "react";
import { useCallback, useEffect, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { formatOrgApiError } from "../../utils/orgErrorMessage";
import {
  buildDeptTreeSelectData,
  collectDescendantDeptIds,
} from "./groups/deptTreeUtils";
import { orgApi } from "./services/orgApi";
import type { OrgDepartmentItem } from "./types";

type OrgDepartmentsPanelProps = {
  orgId: string;
  canWrite: boolean;
};

export function OrgDepartmentsPanel({
  orgId,
  canWrite,
}: OrgDepartmentsPanelProps) {
  const { t } = useTranslation();
  const screens = Grid.useBreakpoint();
  const isMobile = Object.keys(screens).length > 0 ? !screens.md : false;
  const [messageApi, contextHolder] = message.useMessage();
  const [items, setItems] = useState<OrgDepartmentItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [searchInput, setSearchInput] = useState("");
  const [searchKeyword, setSearchKeyword] = useState("");
  const [expandedKeys, setExpandedKeys] = useState<Key[]>([]);
  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState<OrgDepartmentItem | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [form] = Form.useForm<{
    name: string;
    parent_id?: string;
    sort_order?: number;
  }>();

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const res = await orgApi.listDepartments(orgId);
      const list = res.items || [];
      setItems(list);
      setExpandedKeys((prev) => {
        if (prev.length > 0) {
          return prev;
        }
        if (list.length <= 50) {
          return list.map((d) => d.id);
        }
        const byId = new Set(list.map((d) => d.id));
        return list
          .filter((d) => !d.parent_id || !byId.has(d.parent_id))
          .map((d) => d.id);
      });
    } catch (err) {
      messageApi.error(
        formatOrgApiError(t, err, t("common.loadingFailed")),
      );
    } finally {
      setLoading(false);
    }
  }, [messageApi, orgId, t]);

  useEffect(() => {
    setExpandedKeys([]);
    setSearchInput("");
    setSearchKeyword("");
    void load();
  }, [load]);

  useEffect(() => {
    const timer = window.setTimeout(() => {
      setSearchKeyword(searchInput);
    }, 300);
    return () => window.clearTimeout(timer);
  }, [searchInput]);

  const parentTreeSelectData = useMemo(() => {
    const exclude = editing
      ? collectDescendantDeptIds(items, editing.id)
      : undefined;
    return buildDeptTreeSelectData(items, exclude);
  }, [editing, items]);

  const { treeData, matchedExpandKeys } = useMemo(() => {
    const byId = new Map(items.map((d) => [d.id, d]));
    const byParent = new Map<string, OrgDepartmentItem[]>();
    for (const d of items) {
      const p = d.parent_id && byId.has(d.parent_id) ? d.parent_id : "";
      const list = byParent.get(p) || [];
      list.push(d);
      byParent.set(p, list);
    }
    for (const list of byParent.values()) {
      list.sort(
        (a, b) =>
          (a.sort_order ?? 0) - (b.sort_order ?? 0) ||
          a.name.localeCompare(b.name),
      );
    }

    const kw = searchKeyword.trim().toLowerCase();
    const visibleIds = new Set<string>();
    const expandSet = new Set<string>();
    if (kw) {
      for (const d of items) {
        if (d.name.toLowerCase().includes(kw)) {
          visibleIds.add(d.id);
          let cur = d.parent_id;
          const seen = new Set<string>([d.id]);
          while (cur && byId.has(cur) && !seen.has(cur)) {
            seen.add(cur);
            visibleIds.add(cur);
            expandSet.add(cur);
            cur = byId.get(cur)!.parent_id;
          }
        }
      }
    }

    const visited = new Set<string>();
    const buildNodes = (parentId: string): DataNode[] => {
      const nodes: DataNode[] = [];
      for (const dept of byParent.get(parentId) || []) {
        if (visited.has(dept.id)) continue;
        if (kw && !visibleIds.has(dept.id)) continue;
        visited.add(dept.id);
        nodes.push({
          key: dept.id,
          title: (
            <div
              style={{
                display: "flex",
                alignItems: isMobile ? "flex-start" : "center",
                justifyContent: "space-between",
                flexWrap: "wrap",
                gap: isMobile ? 8 : 16,
                minWidth: isMobile ? 0 : 240,
                padding: isMobile ? "4px 0" : 0,
              }}
            >
              <Space size={6} style={{ minWidth: 0 }}>
                <ApartmentOutlined />
                <Typography.Text strong style={{ wordBreak: "break-word" }}>
                  {dept.name}
                </Typography.Text>
              </Space>
              {canWrite ? (
                <Space size={6} wrap onClick={(e) => e.stopPropagation()}>
                  <Button
                    size="small"
                    onClick={() => {
                      setEditing(null);
                      form.setFieldsValue({
                        parent_id: dept.id,
                        name: "",
                        sort_order: 0,
                      });
                      setModalOpen(true);
                    }}
                  >
                    {t("orgWorkspace.addSubDept")}
                  </Button>
                  <Button
                    size="small"
                    onClick={() => {
                      setEditing(dept);
                      form.setFieldsValue({
                        parent_id: dept.parent_id || undefined,
                        name: dept.name,
                        sort_order: dept.sort_order,
                      });
                      setModalOpen(true);
                    }}
                  >
                    {t("common.edit")}
                  </Button>
                  <Popconfirm
                    title={t("orgWorkspace.deleteDeptConfirm")}
                    onConfirm={() =>
                      orgApi
                        .deleteDepartment(orgId, dept.id)
                        .then(() => {
                          messageApi.success(t("orgWorkspace.deleted"));
                          return load();
                        })
                        .catch((e) => {
                          messageApi.error(
                            formatOrgApiError(t, e, t("common.loadingFailed")),
                          );
                        })
                    }
                  >
                    <Button size="small" danger>
                      {t("orgWorkspace.delete")}
                    </Button>
                  </Popconfirm>
                </Space>
              ) : null}
            </div>
          ),
          children: buildNodes(dept.id),
        });
      }
      return nodes;
    };

    return {
      treeData: buildNodes(""),
      matchedExpandKeys: Array.from(expandSet),
    };
  }, [canWrite, form, isMobile, items, load, messageApi, orgId, searchKeyword, t]);

  useEffect(() => {
    if (searchKeyword.trim()) {
      setExpandedKeys(matchedExpandKeys);
    }
  }, [matchedExpandKeys, searchKeyword]);

  async function handleSubmit(values: {
    name: string;
    parent_id?: string;
    sort_order?: number;
  }) {
    setSubmitting(true);
    try {
      if (editing) {
        await orgApi.updateDepartment(orgId, editing.id, values);
      } else {
        await orgApi.createDepartment(orgId, values);
        if (values.parent_id) {
          setExpandedKeys((prev) =>
            Array.from(new Set([...prev, values.parent_id!])),
          );
        }
      }
      messageApi.success(t("orgWorkspace.saved"));
      setModalOpen(false);
      setEditing(null);
      form.resetFields();
      await load();
    } catch (err) {
      messageApi.error(
        formatOrgApiError(t, err, t("common.loadingFailed")),
      );
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <Card variant="borderless" style={{ borderRadius: 16 }}>
      {contextHolder}
      <div
        style={{
          display: "flex",
          justifyContent: "space-between",
          alignItems: isMobile ? "stretch" : "center",
          flexDirection: isMobile ? "column" : "row",
          gap: 12,
          flexWrap: "wrap",
          marginBottom: 16,
        }}
      >
        <Typography.Title level={4} style={{ margin: 0 }}>
          {t("orgWorkspace.departmentsTitle")}
        </Typography.Title>
        <Space
          direction={isMobile ? "vertical" : "horizontal"}
          wrap={!isMobile}
          size={isMobile ? 10 : 8}
          style={{ width: isMobile ? "100%" : undefined }}
        >
          <Input
            allowClear
            prefix={<SearchOutlined style={{ color: "#999" }} />}
            placeholder={t("orgWorkspace.deptSearchPlaceholder")}
            value={searchInput}
            onChange={(e) => setSearchInput(e.target.value)}
            style={{ width: isMobile ? "100%" : 200 }}
          />
          <Space wrap style={{ width: isMobile ? "100%" : undefined }}>
            {items.length > 0 ? (
              <>
                <Button onClick={() => setExpandedKeys(items.map((d) => d.id))}>
                  {t("orgWorkspace.expandAll")}
                </Button>
                <Button onClick={() => setExpandedKeys([])}>
                  {t("orgWorkspace.collapseAll")}
                </Button>
              </>
            ) : null}
            {canWrite ? (
              <Button
                type="primary"
                icon={<PlusOutlined />}
                onClick={() => {
                  setEditing(null);
                  form.setFieldsValue({
                    parent_id: undefined,
                    name: "",
                    sort_order: 0,
                  });
                  setModalOpen(true);
                }}
              >
                {t("orgWorkspace.createDept")}
              </Button>
            ) : null}
          </Space>
        </Space>
      </div>

      <Spin spinning={loading}>
        {treeData.length === 0 ? (
          loading ? (
            <div style={{ minHeight: 160 }} />
          ) : (
            <Empty description={t("orgWorkspace.emptyDepartments")} />
          )
        ) : (
          <Tree
            height={isMobile ? undefined : 560}
            blockNode
            selectable={false}
            expandedKeys={expandedKeys}
            onExpand={(keys) => setExpandedKeys(keys)}
            treeData={treeData}
          />
        )}
      </Spin>

      <Modal
        open={modalOpen}
        title={
          editing
            ? t("orgWorkspace.editDept")
            : t("orgWorkspace.createDept")
        }
        destroyOnHidden
        confirmLoading={submitting}
        onCancel={() => {
          setModalOpen(false);
          setEditing(null);
        }}
        onOk={() => form.submit()}
      >
        <Form
          form={form}
          layout="vertical"
          onFinish={(v) => void handleSubmit(v)}
        >
          <Form.Item
            name="name"
            label={t("orgWorkspace.deptName")}
            rules={[{ required: true }]}
          >
            <Input />
          </Form.Item>
          <Form.Item name="parent_id" label={t("orgWorkspace.parentDept")}>
            <TreeSelect
              allowClear
              showSearch
              treeNodeFilterProp="title"
              treeDefaultExpandAll={items.length <= 50}
              placeholder={t("orgWorkspace.rootDeptPlaceholder")}
              treeData={parentTreeSelectData}
            />
          </Form.Item>
          <Form.Item name="sort_order" label={t("orgWorkspace.sortOrder")}>
            <InputNumber min={0} style={{ width: "100%" }} />
          </Form.Item>
        </Form>
      </Modal>
    </Card>
  );
}
