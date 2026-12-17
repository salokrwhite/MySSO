import { ReloadOutlined } from "@ant-design/icons";
import { Button, Input, Select, Space } from "antd";
import type { ReactNode } from "react";
import { useEffect, useRef, useState } from "react";
import { useDebouncedValue } from "../../hooks/useDebouncedValue";

export type ToolbarSelectOption = {
  label: string;
  value: string;
};

type SharedAppToolbarProps = {
  isMobile?: boolean;
  statusValue: string;
  onStatusChange: (value: string) => void;
  statusOptions: ToolbarSelectOption[];
  categoryValue?: string;
  onCategoryChange?: (value: string) => void;
  categoryOptions?: ToolbarSelectOption[];
  searchValue: string;
  onSearchChange: (value: string) => void;
  searchPlaceholder: string;
  onRefresh?: () => void;
  refreshing?: boolean;
  refreshLabel?: string;
  onCreate?: () => void;
  createLabel?: string;
  createIcon?: ReactNode;
  extraActions?: ReactNode;
};

export function SharedAppToolbar({
  isMobile = false,
  statusValue,
  onStatusChange,
  statusOptions,
  categoryValue,
  onCategoryChange,
  categoryOptions,
  searchValue,
  onSearchChange,
  searchPlaceholder,
  onRefresh,
  refreshing = false,
  refreshLabel,
  onCreate,
  createLabel,
  createIcon,
  extraActions,
}: SharedAppToolbarProps) {
  const [draftSearch, setDraftSearch] = useState(searchValue);
  const debouncedSearch = useDebouncedValue(draftSearch, 300);
  const lastEmittedRef = useRef(searchValue);
  const onSearchChangeRef = useRef(onSearchChange);
  onSearchChangeRef.current = onSearchChange;

  useEffect(() => {
    if (searchValue !== lastEmittedRef.current) {
      lastEmittedRef.current = searchValue;
      setDraftSearch(searchValue);
    }
  }, [searchValue]);

  useEffect(() => {
    if (
      debouncedSearch === draftSearch &&
      debouncedSearch !== lastEmittedRef.current
    ) {
      lastEmittedRef.current = debouncedSearch;
      onSearchChangeRef.current(debouncedSearch);
    }
  }, [debouncedSearch, draftSearch]);

  return (
    <div
      style={{
        display: "flex",
        justifyContent: "space-between",
        alignItems: isMobile ? "stretch" : "center",
        flexDirection: isMobile ? "column" : "row",
        gap: 16,
        marginBottom: 16,
        flexWrap: "wrap",
      }}
    >
      <Space
        wrap
        direction={isMobile ? "vertical" : "horizontal"}
        style={{ width: isMobile ? "100%" : undefined }}
      >
        <Select
          value={statusValue}
          onChange={onStatusChange}
          style={{ width: isMobile ? "100%" : 160 }}
          options={statusOptions}
        />
        {categoryOptions && onCategoryChange ? (
          <Select
            value={categoryValue ?? "all"}
            onChange={onCategoryChange}
            style={{ width: isMobile ? "100%" : 170 }}
            options={categoryOptions}
          />
        ) : null}
        <Input
          allowClear
          placeholder={searchPlaceholder}
          style={{ width: isMobile ? "100%" : 240 }}
          value={draftSearch}
          onChange={(event) => {
            const next = event.target.value;
            setDraftSearch(next);
            if (next === "" && lastEmittedRef.current !== "") {
              lastEmittedRef.current = "";
              onSearchChangeRef.current("");
            }
          }}
        />
      </Space>
      <div style={{ width: isMobile ? "100%" : "auto" }}>
        {extraActions && !onCreate && !onRefresh ? (
          extraActions
        ) : (
          <Space wrap style={{ width: isMobile ? "100%" : undefined }}>
            {onCreate && createLabel ? (
              <Button
                type="primary"
                icon={createIcon}
                block={isMobile}
                onClick={onCreate}
              >
                {createLabel}
              </Button>
            ) : null}
            {onRefresh && refreshLabel ? (
              <Button
                icon={<ReloadOutlined />}
                loading={refreshing}
                block={isMobile}
                onClick={onRefresh}
              >
                {refreshLabel}
              </Button>
            ) : null}
            {extraActions}
          </Space>
        )}
      </div>
    </div>
  );
}
