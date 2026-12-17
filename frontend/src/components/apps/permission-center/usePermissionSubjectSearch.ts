import { useCallback, useEffect, useRef, useState } from "react";
import { api } from "../../../api/client";
import { useDebouncedValue } from "../../../hooks/useDebouncedValue";

export type PermissionSubjectOption = {
  value: string;
  label: string;
};

type PermissionSubjectsResponse = {
  users?: Array<{ id: string; name: string; email?: string }>;
  groups?: Array<{ id: string; name: string }>;
  departments?: Array<{ id: string; name: string }>;
};

export function usePermissionSubjectSearch(
  endpointBase: string,
  open = true,
) {
  const [searchKeyword, setSearchKeyword] = useState("");
  const debouncedKeyword = useDebouncedValue(searchKeyword.trim(), 300);
  const [appliedBase, setAppliedBase] = useState(endpointBase);
  const [userOptions, setUserOptions] = useState<PermissionSubjectOption[]>([]);
  const [groupOptions, setGroupOptions] = useState<PermissionSubjectOption[]>(
    [],
  );
  const [deptOptions, setDeptOptions] = useState<PermissionSubjectOption[]>([]);
  const [fetching, setFetching] = useState(false);
  const reqSeqRef = useRef(0);

  if (endpointBase !== appliedBase) {
    setAppliedBase(endpointBase);
    setSearchKeyword("");
    setUserOptions([]);
    setGroupOptions([]);
    setDeptOptions([]);
  }

  const fetchSubjects = useCallback(
    async (keyword: string) => {
      if (!open || !endpointBase) {
        return;
      }
      const seq = ++reqSeqRef.current;
      setFetching(true);
      try {
        const res = await api<PermissionSubjectsResponse>(
          `${endpointBase}/permission-subjects?keyword=${encodeURIComponent(keyword)}`,
        );
        if (seq !== reqSeqRef.current) return;
        setUserOptions(
          (res.users || []).map((u) => ({
            value: u.id,
            label:
              u.email && u.name !== u.email
                ? `${u.name} (${u.email})`
                : u.name || u.id,
          })),
        );
        if (!keyword) {
          setGroupOptions(
            (res.groups || []).map((g) => ({ value: g.id, label: g.name })),
          );
          setDeptOptions(
            (res.departments || []).map((d) => ({
              value: d.id,
              label: d.name,
            })),
          );
        }
      } catch {
        if (seq !== reqSeqRef.current) return;
        setUserOptions([]);
      } finally {
        if (seq === reqSeqRef.current) {
          setFetching(false);
        }
      }
    },
    [endpointBase, open],
  );

  useEffect(() => {
    if (!open || !endpointBase) {
      reqSeqRef.current += 1;
      setFetching(false);
      return;
    }
    void fetchSubjects(debouncedKeyword);
  }, [debouncedKeyword, endpointBase, fetchSubjects, open]);

  const searchingUsers =
    fetching || (open && Boolean(endpointBase) && searchKeyword.trim() !== debouncedKeyword);

  return {
    userOptions,
    groupOptions,
    deptOptions,
    searchingUsers,
    searchUsers: setSearchKeyword,
  };
}
