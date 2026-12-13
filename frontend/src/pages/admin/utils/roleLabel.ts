const roleLabelMap: Record<string, string> = {
  user: "account.role.user",
  developer: "account.role.developer",
  admin: "account.role.admin"
};

export function getRoleLabel(role?: string, t: (key: string) => string = (key) => key) {
  if (!role) {
    return "-";
  }

  return t(roleLabelMap[role] || role);
}
