import React from "react";
import ReactDOM from "react-dom/client";
import { BrowserRouter } from "react-router-dom";
import "antd/dist/reset.css";
import "./styles.css";
import { App } from "./App";
import { waitForAccountLocaleReady } from "./i18n/accountLocale";
import { prefetchSiteBranding } from "./siteBranding";
import { installVitePreloadErrorHandler } from "./utils/lazyWithRetry";

installVitePreloadErrorHandler();

void Promise.allSettled([waitForAccountLocaleReady(), prefetchSiteBranding()]).finally(() => {
  ReactDOM.createRoot(document.getElementById("root")!).render(
    <React.StrictMode>
      <BrowserRouter>
        <App />
      </BrowserRouter>
    </React.StrictMode>
  );
});
