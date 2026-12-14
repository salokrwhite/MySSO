import type { OrgDepartmentItem } from "../types";

export type DeptTreeSelectNode = {
  value: string;
  title: string;
  key: string;
  children?: DeptTreeSelectNode[];
};

export function collectDescendantDeptIds(
  departments: OrgDepartmentItem[],
  rootId: string,
): Set<string> {
  const byParent = new Map<string, string[]>();
  for (const d of departments) {
    const p = d.parent_id || "";
    const list = byParent.get(p) || [];
    list.push(d.id);
    byParent.set(p, list);
  }
  const result = new Set<string>([rootId]);
  const stack = [rootId];
  while (stack.length > 0) {
    const current = stack.pop()!;
    const children = byParent.get(current) || [];
    for (const childId of children) {
      if (!result.has(childId)) {
        result.add(childId);
        stack.push(childId);
      }
    }
  }
  return result;
}

export function buildDeptPathMap(
  departments: OrgDepartmentItem[],
): Map<string, string> {
  const byId = new Map(departments.map((d) => [d.id, d]));
  const cache = new Map<string, string>();
  const resolve = (id: string, visiting = new Set<string>()): string => {
    if (cache.has(id)) return cache.get(id)!;
    const dept = byId.get(id);
    if (!dept) return id;
    if (visiting.has(id)) return dept.name;
    visiting.add(id);
    const full =
      dept.parent_id && byId.has(dept.parent_id)
        ? `${resolve(dept.parent_id, visiting)} / ${dept.name}`
        : dept.name;
    cache.set(id, full);
    return full;
  };
  for (const d of departments) {
    resolve(d.id);
  }
  return cache;
}

export function buildDeptTreeSelectData(
  departments: OrgDepartmentItem[],
  excludeIds?: Set<string>,
): DeptTreeSelectNode[] {
  const filtered = excludeIds
    ? departments.filter((d) => !excludeIds.has(d.id))
    : departments;
  const byId = new Map(filtered.map((d) => [d.id, d]));
  const byParent = new Map<string, OrgDepartmentItem[]>();
  for (const d of filtered) {
    const p = d.parent_id && byId.has(d.parent_id) ? d.parent_id : "";
    const list = byParent.get(p) || [];
    list.push(d);
    byParent.set(p, list);
  }
  for (const list of byParent.values()) {
    list.sort((a, b) => (a.sort_order ?? 0) - (b.sort_order ?? 0) || a.name.localeCompare(b.name));
  }
  const visited = new Set<string>();
  const build = (parentId: string): DeptTreeSelectNode[] => {
    const nodes: DeptTreeSelectNode[] = [];
    for (const dept of byParent.get(parentId) || []) {
      if (visited.has(dept.id)) continue;
      visited.add(dept.id);
      const children = build(dept.id);
      nodes.push({
        value: dept.id,
        key: dept.id,
        title: dept.name,
        ...(children.length > 0 ? { children } : {}),
      });
    }
    return nodes;
  };
  return build("");
}
