export type SaveEmailValues = {
  email: string;
  code: string;
  current_password: string;
  current_mfa_code?: string;
};

export type SavePhoneValues = {
  current_phone_code?: string;
  phone: string;
  code: string;
  current_password: string;
  current_mfa_code?: string;
};

export type SavePasswordValues = {
  current_password: string;
  new_password: string;
  current_mfa_code?: string;
};

export type SaveMFAValues = {
  method?: "email" | "sms" | "totp";
  current_password: string;
  current_mfa_code?: string;
  target_mfa_code?: string;
  totp_setup_token?: string;
};

export type PasskeyValues = {
  name: string;
  current_password: string;
  current_mfa_code?: string;
};

export type DeletePasskeyValues = {
  current_password: string;
  current_mfa_code?: string;
};

export type DeleteAccountValues = {
  current_password: string;
  email_code: string;
  phone_code?: string;
};

export type ExportUserDataValues = {
  current_password: string;
};
