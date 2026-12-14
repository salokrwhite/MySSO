import { Suspense } from "react";
import { Spin } from "antd";
import { useLocation } from "react-router-dom";
import { lazyWithRetry } from "../utils/lazyWithRetry";

const UserAppLayout = lazyWithRetry(() =>
  import("./UserAppLayout").then((m) => ({ default: m.UserAppLayout })),
);
const ConsoleAppLayout = lazyWithRetry(() =>
  import("./ConsoleAppLayout").then((m) => ({ default: m.ConsoleAppLayout })),
);

function LayoutFallback() {
  return (
    <div
      style={{
        minHeight: "100vh",
        display: "flex",
        alignItems: "center",
        justifyContent: "center",
      }}
    >
      <Spin />
    </div>
  );
}

export function AppLayout() {
  const location = useLocation();
  const isUserCenter = location.pathname === "/me" || location.pathname.startsWith("/me/");
  return (
    <Suspense fallback={<LayoutFallback />}>
      {isUserCenter ? <UserAppLayout /> : <ConsoleAppLayout />}
    </Suspense>
  );
}
