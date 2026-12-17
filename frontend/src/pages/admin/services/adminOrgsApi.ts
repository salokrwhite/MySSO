import { api, apiBlob } from "../../../api/client";
import type { OrgCreationApplication } from "../../../identitySession";
import {
  parseFilenameFromContentDisposition,
  triggerBlobDownload,
} from "../../../utils/fileDownload";

export type AdminOrganizationItem = {
  id: string;
  slug: string;
  name: string;
  logo_url: string;
  description: string;
  org_type: "enterprise";
  status: "active" | "disabled";
  owner_user_id: string;
  settings: Record<string, unknown>;
  deletion_requested_at?: string;
  deletion_scheduled_at?: string;
  created_at: string;
  updated_at: string;
};

export type AdminOrgCreationApplicationItem = {
  user_id: string;
  email: string;
  display_name: string;
  can_create_org: boolean;
  application: OrgCreationApplication;
};

export type AdminDomainRecord = {
  domain: string;
  status: "pending" | "verified";
};

export type AdminOrgEmailDomainItem = {
  org_id: string;
  org_name: string;
  org_slug: string;
  org_status: string;
  allowed_email_domains: string[];
  domain_records?: AdminDomainRecord[];
  restrict_email_domain_platform_register: boolean;
  updated_at: string;
};

export type AdminOrgEmailDomainListResponse = {
  items: AdminOrgEmailDomainItem[];
  total: number;
  blocked_domains: string[];
};

export async function fetchAdminOrganizations(query: {
  page: number;
  pageSize?: number;
  keyword?: string;
}) {
  const qs = new URLSearchParams({
    page: String(query.page),
    page_size: String(query.pageSize ?? 20),
    keyword: query.keyword ?? "",
  });
  return api<{ items: AdminOrganizationItem[]; total: number }>(
    `/admin/organizations?${qs.toString()}`,
  );
}

export async function createAdminOrganization(input: {
  name: string;
  slug?: string;
  description?: string;
  owner_user_id?: string;
}) {
  return api("/admin/organizations", {
    method: "POST",
    body: JSON.stringify(input),
  });
}

export async function updateAdminOrganization(
  orgId: string,
  input: {
    name: string;
    slug: string;
    description?: string;
    status: "active" | "disabled";
  },
) {
  return api(`/admin/organizations/${encodeURIComponent(orgId)}`, {
    method: "PUT",
    body: JSON.stringify(input),
  });
}

export async function deleteAdminOrganization(orgId: string) {
  return api(`/admin/organizations/${encodeURIComponent(orgId)}`, {
    method: "DELETE",
  });
}

export async function fetchAdminOrgCreationApplications(status: string) {
  return api<{ items: AdminOrgCreationApplicationItem[] }>(
    `/admin/org-creation-applications?status=${encodeURIComponent(status)}`,
  );
}

export async function reviewAdminOrgCreationApplication(
  userId: string,
  input: { decision: "approve" | "reject"; comment: string },
) {
  return api(
    `/admin/org-creation-applications/${encodeURIComponent(userId)}/review`,
    {
      method: "POST",
      body: JSON.stringify(input),
    },
  );
}

export async function deleteAdminOrgCreationApplication(userId: string) {
  return api(`/admin/org-creation-applications/${encodeURIComponent(userId)}`, {
    method: "DELETE",
  });
}

export async function downloadAdminOrgCreationAttachment(
  attachmentId: string,
  fallbackName: string,
) {
  const safeFallback = fallbackName || "attachment";
  const { blob, contentDisposition } = await apiBlob(
    `/org-creation-applications/attachments/${encodeURIComponent(attachmentId)}?name=${encodeURIComponent(fallbackName)}`,
    { timeout_ms: 30000 },
  );
  const filename = parseFilenameFromContentDisposition(
    contentDisposition,
    safeFallback,
  );
  triggerBlobDownload(blob, filename);
}

export async function fetchAdminOrgEmailDomains(query: {
  page: number;
  pageSize: number;
  keyword?: string;
  onlyBound?: boolean;
}) {
  const qs = new URLSearchParams({
    page: String(query.page),
    page_size: String(query.pageSize),
  });
  if (query.keyword?.trim()) {
    qs.set("keyword", query.keyword.trim());
  }
  if (query.onlyBound) {
    qs.set("only_bound", "true");
  }
  return api<AdminOrgEmailDomainListResponse>(
    `/admin/org-email-domains?${qs.toString()}`,
  );
}

export async function updateAdminOrgEmailDomains(
  orgId: string,
  input: {
    allowed_email_domains: string[];
    restrict_email_domain_platform_register: boolean;
  },
) {
  return api(`/admin/org-email-domains/${encodeURIComponent(orgId)}`, {
    method: "PUT",
    body: JSON.stringify(input),
  });
}

export async function unbindAdminOrgEmailDomain(
  orgId: string,
  domainName: string,
) {
  return api(
    `/admin/org-email-domains/${encodeURIComponent(orgId)}/domains/${encodeURIComponent(domainName)}`,
    { method: "DELETE" },
  );
}
