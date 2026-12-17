import { useEffect, useMemo, useState } from "react";
import { Typography } from "antd";
import { fetchPublicSettings } from "../publicSettings";
import { SITE_BRANDING_UPDATED_EVENT } from "../siteBranding";

type AuthPageFooterProps = {
  text?: string;
};

export function AuthPageFooter({ text }: AuthPageFooterProps) {
  const [icpRecordNumber, setIcpRecordNumber] = useState(
    () => (localStorage.getItem("site_icp_record_number") || "").trim(),
  );
  const [publicSecurityRecordNumber, setPublicSecurityRecordNumber] = useState(
    () => (localStorage.getItem("site_public_security_record_number") || "").trim(),
  );

  useEffect(() => {
    let active = true;
    void fetchPublicSettings()
      .then((settings) => {
        if (!active) return;
        const nextICP = (settings.site_icp_record_number || "").trim();
        const nextMPS = (settings.site_public_security_record_number || "").trim();
        setIcpRecordNumber(nextICP);
        setPublicSecurityRecordNumber(nextMPS);
        localStorage.setItem("site_icp_record_number", nextICP);
        localStorage.setItem("site_public_security_record_number", nextMPS);
      })
      .catch(() => undefined);

    function handleSiteUpdated(event: Event) {
      const detail = (
        event as CustomEvent<{
          siteICPRecordNumber?: string;
          sitePublicSecurityRecordNumber?: string;
        }>
      ).detail;
      if (typeof detail?.siteICPRecordNumber === "string") {
        setIcpRecordNumber(detail.siteICPRecordNumber.trim());
      }
      if (typeof detail?.sitePublicSecurityRecordNumber === "string") {
        setPublicSecurityRecordNumber(
          detail.sitePublicSecurityRecordNumber.trim(),
        );
      }
    }

    window.addEventListener(SITE_BRANDING_UPDATED_EVENT, handleSiteUpdated);
    return () => {
      active = false;
      window.removeEventListener(SITE_BRANDING_UPDATED_EVENT, handleSiteUpdated);
    };
  }, []);

  const publicSecurityQueryCode = useMemo(
    () => publicSecurityRecordNumber.replace(/\D/g, ""),
    [publicSecurityRecordNumber],
  );

  const content = text?.trim();
  const hasRecords = Boolean(icpRecordNumber || publicSecurityRecordNumber);

  if (!content && !hasRecords) {
    return null;
  }

  return (
    <div className="auth-page-footer">
      {content ? (
        <Typography.Paragraph className="auth-page-footer-text">
          {content}
        </Typography.Paragraph>
      ) : null}
      {hasRecords ? (
        <div className="auth-page-footer-records">
          {icpRecordNumber ? (
            <a
              href="https://beian.miit.gov.cn/"
              target="_blank"
              rel="noreferrer"
              className="account-footer-link"
            >
              {icpRecordNumber}
            </a>
          ) : null}
          {publicSecurityRecordNumber ? (
            <a
              href={`https://beian.mps.gov.cn/#/query/webSearch?code=${publicSecurityQueryCode}`}
              target="_blank"
              rel="noreferrer"
              className="account-footer-link"
            >
              {publicSecurityRecordNumber}
            </a>
          ) : null}
        </div>
      ) : null}
    </div>
  );
}
