import {
  LogToolbarBatchActions,
  type LogToolbarBatchActionsProps,
} from "../common/LogToolbarBatchActions";

type BatchActionsProps = Pick<
  LogToolbarBatchActionsProps,
  | "selectedCount"
  | "loading"
  | "onDelete"
  | "totalCount"
  | "deletingAll"
  | "onDeleteAll"
>;

export function BatchActions(props: BatchActionsProps) {
  return (
    <div style={{ display: "flex", justifyContent: "flex-end" }}>
      <LogToolbarBatchActions {...props} selectedLabelKey="admin.logsSelected" />
    </div>
  );
}
