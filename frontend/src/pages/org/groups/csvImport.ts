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

function parseCsvRows(raw: string): string[][] {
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
      row.push(cell.trim());
      cell = "";
    } else if (ch === "\r" || ch === "\n") {
      if (ch === "\r" && text[i + 1] === "\n") {
        i++;
      }
      row.push(cell.trim());
      if (row.some((c) => c !== "")) {
        rows.push(row);
      }
      row = [];
      cell = "";
    } else {
      cell += ch;
    }
  }

  row.push(cell.trim());
  if (row.some((c) => c !== "")) {
    rows.push(row);
  }
  return rows;
}

export function parseGroupMembersCsv(csvText: string): ParsedCsvIdentifiers {
  const rows = parseCsvRows(csvText);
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
