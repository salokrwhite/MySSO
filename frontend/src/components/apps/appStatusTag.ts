export function getAppStatusTagColor(rawStatus?: string | null): string {
  switch ((rawStatus || "").trim().toLowerCase()) {
    case "approved":
      return "green";
    case "rejected":
      return "volcano";
    case "disabled":
      return "red";
    case "draft":
      return "default";
    case "pending":
    default:
      return "gold";
  }
}

export function normalizeAppStatusKey(
  rawStatus?: string | null,
): "approved" | "rejected" | "disabled" | "draft" | "pending" {
  switch ((rawStatus || "").trim().toLowerCase()) {
    case "approved":
      return "approved";
    case "rejected":
      return "rejected";
    case "disabled":
      return "disabled";
    case "draft":
      return "draft";
    case "pending":
    default:
      return "pending";
  }
}
