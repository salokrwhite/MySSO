export type SessionViewItem = {
  session_id: string;
  user_id: string;
  user_email?: string;
  user_display_name?: string;
  user_account_type?: "personal" | "managed";
  role: string;
  active_org_id?: string;
  ip_address?: string;
  user_agent?: string;
  client_type?: string;
  acr?: string;
  authenticated_at: string;
  last_seen_at?: string;
  expires_at: string;
  is_current?: boolean;
};
