import { ApartmentOutlined, PlusOutlined } from "@ant-design/icons";
import {
  Button,
  Card,
  Empty,
  Form,
  Input,
  InputNumber,
  Modal,
  Popconfirm,
  Select,
  Space,
  Tree,
  Typography,
  message,
} from "antd";
import type { DataNode } from "antd/es/tree";
import { useCallback, useEffect, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { orgApi, type OrgDepartmentItem } from "./orgApi";
import { formatOrgApiError } from "../../utils/orgErrorMessage";

type OrgDepartmentsPanelProps = {
  orgId: string;
  canWrite: boolean;
};

export function OrgDepartmentsPanel({
  orgId,
  canWrite,
}: OrgDepartmentsPanelProps) {
  const { t } = useTranslation();
  const [messageApi, contextHolder] = message.useMessage();
  const [items, setItems] = useState<OrgDepartmentItem[]>([]);
  const [loading, setLoading] = useState(false);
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
      setItems(res.items || []);
    } catch (err) {
      messageApi.error(
        formatOrgApiError(t, err, t("common.loadingFailed")),
      );
    } finally {
      setLoading(false);
    }
  }, [messageApi, orgId, t]);

  useEffect(() => {
    void load();
  }, [load]);

  const treeData = useMemo<DataNode[]>(() => {
    const byParent = new Map<string, OrgDepartmentItem[]>();
    for (const d of items) {
      const p = d.parent_id || "";
      const list = byParent.get(p) || [];
      list.push(d);
      byParent.set(p, list);
    }
    const buildNodes = (parentId: string): DataNode[] =>
      (byParent.get(parentId) || []).map((dept) => ({
        key: dept.id,
        title: (
          <div
            style={{
              display: "flex",
              alignItems: "center",
              justifyContent: "space-between",
              gap: 16,
              minWidth: 280,
            }}
          >
            <Space>
              <ApartmentOutlined />
              <Typography.Text strong>{dept.name}</Typography.Text>
            </Space>
            {canWrite ? (
              <Space size={4} onClick={(e) => e.stopPropagation()}>
                <Button
                  size="small"
                  type="link"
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
                  type="link"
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
                    void orgApi
                      .deleteDepartment(orgId, dept.id)
                      .then(() => {
                        messageApi.success(t("orgWorkspace.deleted"));
                        return load();
                      })
                      .catch((e) =>
                        messageApi.error(
                          formatOrgApiError(t, e, t("common.loadingFailed")),
                        ),
                      )
                  }
                >
                  <Button size="small" type="link" danger>
                    {t("orgWorkspace.delete")}
                  </Button>
                </Popconfirm>
              </Space>
            ) : null}
          </div>
        ),
        children: buildNodes(dept.id),
      }));
    return buildNodes("");
  }, [canWrite, form, items, load, messageApi, orgId, t]);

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
    <Card variant="borderless" style={{ borderRadius: 16 }} loading={loading}>
      {contextHolder}
      <div
        style={{
          display: "flex",
          justifyContent: "space-between",
          alignItems: "center",
          marginBottom: 16,
        }}
      >
        <Typography.Title level={4} style={{ margin: 0 }}>
          {t("orgWorkspace.departmentsTitle")}
        </Typography.Title>
        {canWrite ? (
          <Button
            type="primary"
            icon={<PlusOutlined />}
            onClick={() => {
              setEditing(null);
              form.setFieldsValue({ parent_id: undefined, name: "", sort_order: 0 });
              setModalOpen(true);
            }}
          >
            {t("orgWorkspace.createDept")}
          </Button>
        ) : null}
      </div>

      {treeData.length === 0 ? (
        <Empty description={t("orgWorkspace.emptyDepartments")} />
      ) : (
        <Tree defaultExpandAll blockNode selectable={false} treeData={treeData} />
      )}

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
        <Form form={form} layout="vertical" onFinish={(v) => void handleSubmit(v)}>
          <Form.Item name="name" label={t("orgWorkspace.deptName")} rules={[{ required: true }]}>
            <Input />
          </Form.Item>
          <Form.Item name="parent_id" label={t("orgWorkspace.parentDept")}>
            <Select
              allowClear
              placeholder={t("orgWorkspace.rootDeptPlaceholder")}
              options={items
                .filter((d) => !editing || d.id !== editing.id)
                .map((d) => ({ value: d.id, label: d.name }))}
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
