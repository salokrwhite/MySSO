import type { DataNode } from "antd/es/tree";
import type { AppResourceNode } from "./types";

export function toTreeData(
  nodes: AppResourceNode[],
  options?: { includePath?: boolean },
): DataNode[] {
  const includePath = Boolean(options?.includePath);
  return nodes.map((node) => ({
    key: node.id,
    title: `${node.name} (${node.code})${includePath && node.path ? ` - ${node.path}` : ""}`,
    children: node.children ? toTreeData(node.children, options) : undefined,
  }));
}
