import { lazy, Suspense } from "react";
import { Spin } from "antd";
import { readUserRole } from "../authSession";

const UserAppLayout = lazy(() =>
  import("./UserAppLayout").then((m) => ({ default: m.UserAppLayout })),
);
const ConsoleAppLayout = lazy(() =>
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
  const currentRole = readUserRole();
  return (
    <Suspense fallback={<LayoutFallback />}>
      {currentRole === "user" ? <UserAppLayout /> : <ConsoleAppLayout />}
    </Suspense>
  );
}
