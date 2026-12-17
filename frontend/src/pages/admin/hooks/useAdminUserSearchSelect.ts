import { useCallback, useEffect, useRef, useState } from "react";
import { fetchAdminUsers } from "../services/usersApi";

export type AdminUserSelectOptionItem = {
  id: string;
  email: string;
  display_name?: string;
};

export function useAdminUserSearchSelect(open?: boolean) {
  const [users, setUsers] = useState<AdminUserSelectOptionItem[]>([]);
  const [searchingUsers, setSearchingUsers] = useState(false);
  const timerRef = useRef<number | null>(null);
  const requestSeqRef = useRef(0);

  const searchUsers = useCallback((keyword: string) => {
    if (timerRef.current !== null) {
      window.clearTimeout(timerRef.current);
    }
    const nextSeq = ++requestSeqRef.current;
    timerRef.current = window.setTimeout(() => {
      setSearchingUsers(true);
      void fetchAdminUsers({
        page: 1,
        pageSize: 20,
        emailKeyword: keyword,
      })
        .then((res) => {
          if (requestSeqRef.current === nextSeq) {
            setUsers(res.items || []);
          }
        })
        .catch(() => {
          if (requestSeqRef.current === nextSeq) {
            setUsers([]);
          }
        })
        .finally(() => {
          if (requestSeqRef.current === nextSeq) {
            setSearchingUsers(false);
          }
        });
    }, 300);
  }, []);

  useEffect(() => {
    if (open) {
      searchUsers("");
    }
    return () => {
      if (timerRef.current !== null) {
        window.clearTimeout(timerRef.current);
      }
      requestSeqRef.current += 1;
    };
  }, [open, searchUsers]);

  return { users, searchingUsers, searchUsers };
}
