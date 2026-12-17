import { useEffect, useState } from "react";

function isEmptySearchString(value: unknown): boolean {
  return typeof value === "string" && value.trim() === "";
}

export function useDebouncedValue<T>(value: T, delayMs = 300): T {
  const [debounced, setDebounced] = useState<T>(value);

  useEffect(() => {
    if (delayMs <= 0 || isEmptySearchString(value)) {
      setDebounced(value);
      return;
    }
    const timer = window.setTimeout(() => {
      setDebounced(value);
    }, delayMs);
    return () => {
      window.clearTimeout(timer);
    };
  }, [delayMs, value]);

  if (delayMs <= 0 || isEmptySearchString(value)) {
    return value;
  }

  return debounced;
}
