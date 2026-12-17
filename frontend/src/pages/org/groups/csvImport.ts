export const MAX_CSV_FILE_BYTES = 2 * 1024 * 1024; // 2 MB

export type ParsedCsvIdentifiers = {
  identifiers: string[];
  rowCount: number;
};

const EMAIL_HEADERS = new Set([
  "email",
  "mail",
  "e-mail",
  "邮箱",
  "电子邮箱",
  "信箱",
]);

const EMP_NO_HEADERS = new Set([
  "employee_no",
  "employeeno",
  "employee_id",
  "employeeid",
  "emp_no",
  "empno",
  "工号",
  "工號",
  "员工工号",
  "員工工號",
]);

const GENERIC_HEADERS = new Set([
  "identifier",
  "account",
  "user",
  "账号",
  "帳號",
]);

function parseCsvRows(raw: string, maxRows = 1200, maxCols = 32): string[][] {
  const text = raw.replace(/^\uFEFF/, "");
  const rows: string[][] = [];
  let row: string[] = [];
  let cell = "";
  let inQuotes = false;

  for (let i = 0; i < text.length; i++) {
    const ch = text[i];
    if (inQuotes) {
      if (ch === '"') {
        if (text[i + 1] === '"') {
          cell += '"';
          i++;
        } else {
          inQuotes = false;
        }
      } else {
        cell += ch;
      }
      continue;
    }

    if (ch === '"') {
      inQuotes = true;
    } else if (ch === ",") {
      if (row.length < maxCols) {
        row.push(cell.trim());
      }
      cell = "";
    } else if (ch === "\r" || ch === "\n") {
      if (ch === "\r" && text[i + 1] === "\n") {
        i++;
      }
      if (row.length < maxCols) {
        row.push(cell.trim());
      }
      if (row.some((c) => c !== "")) {
        rows.push(row);
        if (rows.length >= maxRows) {
          return rows;
        }
      }
      row = [];
      cell = "";
    } else {
      cell += ch;
    }
  }

  if (row.length < maxCols) {
    row.push(cell.trim());
  }
  if (rows.length < maxRows && row.some((c) => c !== "")) {
    rows.push(row);
  }
  return rows;
}

export function parseGroupMembersCsv(csvText: string): ParsedCsvIdentifiers {
  const rows = parseCsvRows(csvText, 1005);
  if (rows.length === 0) {
    return { identifiers: [], rowCount: 0 };
  }

  const firstRowLower = rows[0].map((c) => c.toLowerCase().trim());
  const emailCol = firstRowLower.findIndex((c) => EMAIL_HEADERS.has(c));
  const empCol = firstRowLower.findIndex((c) => EMP_NO_HEADERS.has(c));
  const genericCol = firstRowLower.findIndex((c) => GENERIC_HEADERS.has(c));
  const hasHeader = emailCol >= 0 || empCol >= 0 || genericCol >= 0;

  const dataRows = hasHeader ? rows.slice(1) : rows;
  const seen = new Set<string>();
  const identifiers: string[] = [];

  for (const row of dataRows) {
    let picked = "";
    if (hasHeader) {
      if (emailCol >= 0 && row[emailCol]) {
        picked = row[emailCol];
      } else if (empCol >= 0 && row[empCol]) {
        picked = row[empCol];
      } else if (genericCol >= 0 && row[genericCol]) {
        picked = row[genericCol];
      }
    } else {
      picked = row.find((c) => c !== "") || "";
    }

    const cleaned = picked.trim();
    if (!cleaned) continue;
    const key = cleaned.toLowerCase();
    if (!seen.has(key)) {
      seen.add(key);
      identifiers.push(cleaned);
    }
  }

  return {
    identifiers,
    rowCount: dataRows.length,
  };
}

export const CSV_TEMPLATE_URL = "/templates/org-group-members-template.csv";
export const CSV_TEMPLATE_FILENAME = "org-group-members-template.csv";

export const INVITE_CSV_TEMPLATE_URL = "/templates/org-invitations-template.csv";
export const INVITE_CSV_TEMPLATE_FILENAME = "org-invitations-template.csv";

export const MANAGED_CSV_TEMPLATE_URL =
  "/templates/org-managed-members-template.csv";
export const MANAGED_CSV_TEMPLATE_FILENAME = "org-managed-members-template.csv";

export type ParsedManagedMemberRow = {
  rowNumber: number;
  email: string;
  display_name: string;
  password: string;
  employee_no: string;
  title: string;
  error?: string;
};

const DISPLAY_NAME_HEADERS = new Set([
  "display_name",
  "displayname",
  "name",
  "nickname",
  "姓名",
  "昵称",
  "暱稱",
]);

const PASSWORD_HEADERS = new Set([
  "password",
  "initial_password",
  "pwd",
  "密码",
  "密碼",
  "初始密码",
  "初始密碼",
]);

const TITLE_HEADERS = new Set([
  "title",
  "job_title",
  "position",
  "职位",
  "職位",
  "岗位",
]);

export const EMAIL_REGEX = /^[^\s@]+@[^\s@.]+(?:\.[^\s@.]+)+$/;

export function isValidBasicEmail(email: string): boolean {
  return email.length > 0 && email.length <= 254 && EMAIL_REGEX.test(email);
}

export function parseInviteEmailsCsv(csvText: string): string[] {
  const rows = parseCsvRows(csvText, 505);
  if (rows.length === 0) return [];
  const firstLower = rows[0].map((c) => c.toLowerCase().trim());
  const emailCol = firstLower.findIndex((c) => EMAIL_HEADERS.has(c));
  const hasHeader = emailCol >= 0;
  const dataRows = hasHeader ? rows.slice(1) : rows;
  const seen = new Set<string>();
  const out: string[] = [];
  for (const row of dataRows) {
    const raw = (hasHeader ? row[emailCol] : row[0]) || "";
    const email = raw.trim().toLowerCase();
    if (!email || seen.has(email)) continue;
    seen.add(email);
    out.push(email);
  }
  return out;
}

export function parseManagedMembersCsv(csvText: string): ParsedManagedMemberRow[] {
  const rows = parseCsvRows(csvText, 205);
  if (rows.length === 0) return [];
  const firstLower = rows[0].map((c) => c.toLowerCase().trim());
  const emailCol = firstLower.findIndex((c) => EMAIL_HEADERS.has(c));
  const nameCol = firstLower.findIndex((c) => DISPLAY_NAME_HEADERS.has(c));
  const pwdCol = firstLower.findIndex((c) => PASSWORD_HEADERS.has(c));
  const empCol = firstLower.findIndex((c) => EMP_NO_HEADERS.has(c));
  const titleCol = firstLower.findIndex((c) => TITLE_HEADERS.has(c));
  const hasHeader = emailCol >= 0 || nameCol >= 0 || pwdCol >= 0;

  const dataRows = hasHeader ? rows.slice(1) : rows;
  const seenEmails = new Set<string>();
  const out: ParsedManagedMemberRow[] = [];

  for (let i = 0; i < dataRows.length; i++) {
    const row = dataRows[i];
    const email = (
      (hasHeader ? (emailCol >= 0 ? row[emailCol] : "") : row[0]) || ""
    )
      .trim()
      .toLowerCase();
    const display_name = (
      (hasHeader ? (nameCol >= 0 ? row[nameCol] : "") : row[1]) || ""
    ).trim();
    const password = (
      (hasHeader ? (pwdCol >= 0 ? row[pwdCol] : "") : row[2]) || ""
    ).trim();
    const employee_no = (
      (hasHeader ? (empCol >= 0 ? row[empCol] : "") : row[3]) || ""
    ).trim();
    const title = (
      (hasHeader ? (titleCol >= 0 ? row[titleCol] : "") : row[4]) || ""
    ).trim();

    let error: string | undefined;
    if (!isValidBasicEmail(email)) {
      error = "invalid_email";
    } else if (seenEmails.has(email)) {
      error = "duplicate_email";
    } else if (!display_name) {
      error = "missing_name";
    } else if (password.length < 8) {
      error = "password_too_short";
    }
    if (email) {
      seenEmails.add(email);
    }

    out.push({
      rowNumber: i + 1,
      email,
      display_name,
      password,
      employee_no,
      title,
      error,
    });
  }
  return out;
}
