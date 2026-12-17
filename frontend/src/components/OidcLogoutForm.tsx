import type { RefObject } from "react";
import { getPreferredBackendOrigin } from "../api/client";

export type OidcLogoutFormProps = {
  formRef: RefObject<HTMLFormElement | null>;
  clientId: string;
  postLogoutRedirectUri: string;
};

export function OidcLogoutForm({
  formRef,
  clientId,
  postLogoutRedirectUri,
}: OidcLogoutFormProps) {
  const backendOrigin = getPreferredBackendOrigin();
  return (
    <form
      ref={formRef}
      method="POST"
      action={`${backendOrigin}/oauth2/logout`}
      style={{ display: "none" }}
    >
      <input type="hidden" name="client_id" value={clientId} />
      <input
        type="hidden"
        name="post_logout_redirect_uri"
        value={postLogoutRedirectUri}
      />
    </form>
  );
}
