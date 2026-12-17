import {
  LogToolbarBatchActions,
  type LogToolbarBatchActionsProps,
} from "../common/LogToolbarBatchActions";

type BatchActionsProps = Pick<
  LogToolbarBatchActionsProps,
  | "selectedCount"
  | "loading"
  | "refreshing"
  | "onRefresh"
  | "onDelete"
  | "totalCount"
  | "deletingAll"
  | "onDeleteAll"
  | "align"
>;

export function BatchActions(props: BatchActionsProps) {
  return (
    <LogToolbarBatchActions
      {...props}
      selectedLabelKey="admin.recordsSelected"
    />
  );
}
