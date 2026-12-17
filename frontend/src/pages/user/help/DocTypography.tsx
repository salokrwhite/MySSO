import type { ReactNode } from "react";
import { Typography } from "antd";

const { Paragraph, Text } = Typography;

export function IC({ children }: { children: ReactNode }) {
  return (
    <span
      style={{
        fontFamily: "Consolas, Menlo, Monaco, monospace",
        background: "#f0f0f0",
        padding: "1px 5px",
        borderRadius: 3,
        fontSize: "0.92em",
      }}
    >
      {children}
    </span>
  );
}

export function QA({ q, children }: { q: string; children: ReactNode }) {
  return (
    <div>
      <Text strong>{q}</Text>
      <Paragraph style={{ color: "#4b5563", lineHeight: 1.8, marginTop: 4, marginBottom: 0 }}>
        {children}
      </Paragraph>
    </div>
  );
}

export function P({ children }: { children: ReactNode }) {
  return (
    <Paragraph style={{ color: "#4b5563", lineHeight: 1.8, marginBottom: 0 }}>
      {children}
    </Paragraph>
  );
}

export function UL({ items }: { items: ReactNode[] }) {
  return (
    <ul style={{ margin: 0, paddingLeft: 20, color: "#4b5563", lineHeight: 1.85 }}>
      {items.map((item, idx) => (
        <li key={idx}>{item}</li>
      ))}
    </ul>
  );
}
