import React from "react";
import { Alert, Card, Space, Table, Typography } from "antd";
import type { TFunction } from "i18next";
import type { HelpDocItem, HelpDocsLang } from "./types";
import { getOrgHelpDocs } from "./orgDocs";

const { Text, Paragraph, Title } = Typography;

const IC = ({ children }: { children: React.ReactNode }) => (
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

const QA = ({ q, children }: { q: string; children: React.ReactNode }) => (
  <div>
    <Text strong>{q}</Text>
    <Paragraph style={{ color: "#4b5563", lineHeight: 1.8, marginTop: 4, marginBottom: 0 }}>
      {children}
    </Paragraph>
  </div>
);

const P = ({ children }: { children: React.ReactNode }) => (
  <Paragraph style={{ color: "#4b5563", lineHeight: 1.8, marginBottom: 0 }}>
    {children}
  </Paragraph>
);

const UL = ({ items }: { items: React.ReactNode[] }) => (
  <ul style={{ margin: 0, paddingLeft: 20, color: "#4b5563", lineHeight: 1.85 }}>
    {items.map((item, idx) => (
      <li key={idx}>{item}</li>
    ))}
  </ul>
);

function buildContactDoc(t: TFunction): HelpDocItem {
  const mainlandTitle = t("help.contactMainlandTitle");
  const overseasTitle = t("help.contactOverseasTitle");
  const personLabel = t("help.contactPersonLabel");
  const phoneLabel = t("help.contactPhoneLabel");
  const emailLabel = t("help.contactEmailLabel");
  const hoursLabel = t("help.contactHoursLabel");

  const mainlandPerson = t("help.contactMainlandPersonValue");
  const mainlandPhone = t("help.contactMainlandPhoneValue");
  const mainlandEmail = t("help.contactMainlandEmailValue");
  const mainlandHours = t("help.contactMainlandHoursValue");

  const overseasPerson = t("help.contactOverseasPersonValue");
  const overseasPhone = t("help.contactOverseasPhoneValue");
  const overseasEmail = t("help.contactOverseasEmailValue");
  const overseasHours = t("help.contactOverseasHoursValue");

  return {
    id: "contact",
    title: t("help.contactTitle"),
    sections: [
      {
        id: "contact-channels",
        heading: t("help.contactTitle"),
        content: (
          <Space orientation="vertical" size={16} style={{ width: "100%" }}>
            <P>{t("help.contactDesc")}</P>
            <div
              style={{
                display: "grid",
                gridTemplateColumns: "repeat(auto-fit, minmax(260px, 1fr))",
                gap: 16,
              }}
            >
              <Card size="small" style={{ borderRadius: 12 }}>
                <Title level={5} style={{ marginTop: 0, marginBottom: 12 }}>
                  {mainlandTitle}
                </Title>
                <Space orientation="vertical" size={6} style={{ width: "100%" }}>
                  <div>
                    <Text strong>{personLabel}</Text>
                    <Text>{mainlandPerson}</Text>
                  </div>
                  <div>
                    <Text strong>{phoneLabel}</Text>
                    <Text>{mainlandPhone}</Text>
                  </div>
                  <div>
                    <Text strong>{emailLabel}</Text>
                    <Text>{mainlandEmail}</Text>
                  </div>
                  <div>
                    <Text strong>{hoursLabel}</Text>
                    <Text>{mainlandHours}</Text>
                  </div>
                </Space>
              </Card>
              <Card size="small" style={{ borderRadius: 12 }}>
                <Title level={5} style={{ marginTop: 0, marginBottom: 12 }}>
                  {overseasTitle}
                </Title>
                <Space orientation="vertical" size={6} style={{ width: "100%" }}>
                  <div>
                    <Text strong>{personLabel}</Text>
                    <Text>{overseasPerson}</Text>
                  </div>
                  <div>
                    <Text strong>{phoneLabel}</Text>
                    <Text>{overseasPhone}</Text>
                  </div>
                  <div>
                    <Text strong>{emailLabel}</Text>
                    <Text>{overseasEmail}</Text>
                  </div>
                  <div>
                    <Text strong>{hoursLabel}</Text>
                    <Text>{overseasHours}</Text>
                  </div>
                </Space>
              </Card>
            </div>
          </Space>
        ),
        markdown: `${t("help.contactDesc")}

### ${mainlandTitle}
- ${personLabel}${mainlandPerson}
- ${phoneLabel}${mainlandPhone}
- ${emailLabel}${mainlandEmail}
- ${hoursLabel}${mainlandHours}

### ${overseasTitle}
- ${personLabel}${overseasPerson}
- ${phoneLabel}${overseasPhone}
- ${emailLabel}${overseasEmail}
- ${hoursLabel}${overseasHours}`,
      },
      {
        id: "contact-notes",
        heading: t("help.docsContactTipsHeading"),
        content: (
          <Space orientation="vertical" size={12} style={{ width: "100%" }}>
            <Alert
              type="info"
              showIcon
              title={t("help.contactRegionNotice")}
              description={t("help.contactNotice")}
            />
          </Space>
        ),
        markdown: `${t("help.contactRegionNotice")}\n\n${t("help.contactNotice")}`,
      },
    ],
  };
}

function getZhCNDocs(siteName: string, t: TFunction): HelpDocItem[] {
  const brand = siteName || "账号中心";
  return [
    {
      id: "overview",
      title: "账号中心简介",
      sections: [
        {
          id: "overview-what",
          heading: "什么是统一账号中心",
          content: (
            <Space orientation="vertical" size={14} style={{ width: "100%" }}>
              <P>
                <Text strong>{brand}</Text> 是基于标准 OIDC / OAuth 2.0 协议构建的统一身份认证与单点登录（SSO）平台。
                只需维护一个账号，即可安全登录已接入的各类 Web 与移动端应用，并在本页面集中管理安全凭证、个人资料、授权记录与隐私数据。
              </P>
              <Alert
                type="info"
                showIcon
                title="单浏览器单账号会话保护"
                description="为防止多账号混用导致授权错乱，同一浏览器当前仅保持一个活跃账号会话。如需切换账号，请先点击右上角「退出」后再重新登录。"
              />
            </Space>
          ),
          markdown: `${brand} 是基于标准 OIDC / OAuth 2.0 协议构建的统一身份认证与单点登录（SSO）平台。只需维护一个账号，即可安全登录已接入的各类应用，并在本页面集中管理安全凭证、个人资料、授权记录与隐私数据。

> 提示：同一浏览器当前仅保持一个活跃账号会话，如需切换账号请先退出当前账号。`,
        },
        {
          id: "overview-modules",
          heading: "功能模块一览",
          content: (
            <Table
              size="small"
              pagination={false}
              rowKey="module"
              columns={[
                { title: "功能模块", dataIndex: "module", width: 150 },
                { title: "主要用途", dataIndex: "desc" },
              ]}
              dataSource={[
                {
                  module: "登录与安全",
                  desc: "管理绑定邮箱、手机号、登录密码、双重认证（MFA）、通行密钥（Passkey）以及查看最近登录记录。",
                },
                {
                  module: "个人信息",
                  desc: "上传并裁剪圆形头像，修改昵称、性别与界面语言喜好，查看用户 ID 与注册信息。",
                },
                {
                  module: "隐私中心",
                  desc: "了解数据最小化与权限范围说明，支持验证密码后导出个人数据（CSV）或发起账号注销申请。",
                },
                {
                  module: "绑定授权",
                  desc: "查看已授权的第三方应用清单、权限范围与生效时间，支持单个或批量撤销授权。",
                },
              ]}
            />
          ),
          markdown: `| 功能模块 | 主要用途 |
| --- | --- |
| 登录与安全 | 管理绑定邮箱、手机号、登录密码、双重认证（MFA）、通行密钥（Passkey）以及查看最近登录记录。 |
| 个人信息 | 上传并裁剪圆形头像，修改昵称、性别与界面语言喜好，查看用户 ID 与注册信息。 |
| 隐私中心 | 了解数据最小化说明，支持验证密码后导出个人数据（CSV）或发起账号注销申请。 |
| 绑定授权 | 查看已授权的第三方应用清单、权限范围与生效时间，支持单个或批量撤销授权。 |`,
        },
      ],
    },
    {
      id: "login-methods",
      title: "登录方式说明",
      sections: [
        {
          id: "login-methods-list",
          heading: "支持的登录方式",
          content: (
            <Space orientation="vertical" size={14} style={{ width: "100%" }}>
              <P>
                平台支持多种登录凭证，实际可用方式以站点管理员开启的登录策略为准：
              </P>
              <Table
                size="small"
                pagination={false}
                rowKey="method"
                columns={[
                  { title: "登录方式", dataIndex: "method", width: 140 },
                  { title: "适用场景", dataIndex: "scene" },
                  { title: "前置条件", dataIndex: "req" },
                ]}
                dataSource={[
                  {
                    method: "账号密码登录",
                    scene: "通用桌面与移动端登录。",
                    req: "已注册账号并设置登录密码。",
                  },
                  {
                    method: "邮箱 / 短信验证码",
                    scene: "免记忆密码快速登录或找回访问。",
                    req: "账号已绑定有效邮箱或手机号，且站点已启用对应发信通道。",
                  },
                  {
                    method: "通行密钥（Passkey）",
                    scene: "支持指纹、面容或硬件安全密钥的无密码高安全登录。",
                    req: "浏览器支持 WebAuthn，且已在「登录与安全」中绑定至少一个 Passkey。",
                  },
                  {
                    method: "扫码登录",
                    scene: "在电脑端快速确认登录，减少公共设备输入密码的风险。",
                    req: "需在已登录的移动端或受信任设备上确认本次扫码请求。",
                  },
                ]}
              />
            </Space>
          ),
          markdown: `平台支持多种登录凭证，实际可用方式以站点管理员开启的策略为准：

| 登录方式 | 适用场景 | 前置条件 |
| --- | --- | --- |
| 账号密码登录 | 通用桌面与移动端登录 | 已设置登录密码 |
| 邮箱 / 短信验证码 | 免密码快速登录 | 已绑定有效邮箱或手机号 |
| 通行密钥（Passkey） | 指纹/面容/安全密钥无密码登录 | 浏览器支持 WebAuthn 且已绑定 Passkey |
| 扫码登录 | 电脑端快速确认登录 | 需在已登录设备上确认扫码 |`,
        },
        {
          id: "login-methods-stepup",
          heading: "风险校验与二次验证",
          content: (
            <Space orientation="vertical" size={14} style={{ width: "100%" }}>
              <P>
                当系统检测到新设备、异地登录、非常用网络环境或短时间内多次登录失败时，风控引擎可能自动触发以下安全措施：
              </P>
              <UL
                items={[
                  <>
                    <Text strong>图形/行为安全验证</Text>：用于阻断自动化撞库和批量脚本请求。
                  </>,
                  <>
                    <Text strong>二次验证（Step-Up / MFA）</Text>：要求额外输入邮箱、短信或身份验证器（TOTP）验证码确认是本人操作。
                  </>,
                  <>
                    <Text strong>冷却保护</Text>：连续输错凭证多次后，登录或发信接口会触发短暂冷却或指数退避，请稍后再试。
                  </>,
                ]}
              />
            </Space>
          ),
          markdown: `当系统检测到新设备、异地登录、非常用网络环境或短时间内多次失败时，可能触发：
- 图形/行为安全验证：阻断自动化撞库与批量请求。
- 二次验证（Step-Up / MFA）：要求额外输入邮箱、短信或身份验证器验证码。
- 冷却保护：连续失败后触发短暂冷却，请稍后再试。`,
        },
      ],
    },
    {
      id: "login-issues",
      title: "账号无法登录排查",
      sections: [
        {
          id: "login-issues-credentials",
          heading: "凭证或验证码失败",
          content: (
            <Space orientation="vertical" size={14} style={{ width: "100%" }}>
              <P>{t("help.loginIssueDesc")}</P>
              <UL
                items={[
                  <>
                    <Text strong>密码错误</Text>：请检查大小写锁定、输入法全角/半角状态；如忘记密码，请在登录页点击「忘记密码」通过邮箱验证码重置。
                  </>,
                  <>
                    <Text strong>验证码无效或已过期</Text>：验证码具有严格时效且单次有效；若连续点击多次发送，请以<Text strong>最新收到的一条</Text>为准，并检查邮箱垃圾箱。
                  </>,
                ]}
              />
            </Space>
          ),
          markdown: `${t("help.loginIssueDesc")}

- 密码错误：检查大小写与输入法，忘记密码可通过登录页「忘记密码」重置。
- 验证码无效或已过期：验证码单次有效且有有效期，多次发送请以最新一条为准并留意垃圾箱。`,
        },
        {
          id: "login-issues-oidc",
          heading: "授权页面停留过久导致回调失效",
          content: (
            <Space orientation="vertical" size={14} style={{ width: "100%" }}>
              <P>
                通过第三方应用跳转到登录页时，URL 中会携带一次性的 OIDC 授权上下文参数（包含 <IC>state</IC>、<IC>nonce</IC> 与 PKCE 挑战），有效期为 <Text strong>30 分钟</Text>。
              </P>
              <Alert
                type="warning"
                showIcon
                title="出现「登录会话已过期 / authorization context not found or expired」怎么办？"
                description="如果登录页打开后长时间未操作导致授权上下文过期，系统会自动尝试刷新或提示您点击「重新登录」。请直接点击按钮重新发起登录流程，或返回原应用再次点击登录即可。"
              />
            </Space>
          ),
          markdown: `通过第三方应用跳转到登录页时，一次性 OIDC 授权上下文参数有效期为 30 分钟。若停留过久导致失效，请点击页面上的「重新登录」按钮或返回原应用重新发起登录。`,
        },
        {
          id: "login-issues-status",
          heading: "账号冻结、待激活或注销中",
          content: (
            <Space orientation="vertical" size={14} style={{ width: "100%" }}>
              <UL
                items={[
                  <>
                    <Text strong>账号已冻结</Text>：登录页会提示冻结状态及原因，冻结期间无法登录，需联系平台管理员核实并解冻。
                  </>,
                  <>
                    <Text strong>账号注销冷静期内</Text>：提交注销申请后 7 天内再次登录，系统会引导您确认是否取消注销；取消后即可恢复正常使用。
                  </>,
                  <>
                    <Text strong>需补充绑定手机号或开启 MFA</Text>：若站点启用了强制安全策略，请按页面引导完成绑定后即可进入系统。
                  </>,
                ]}
              />
            </Space>
          ),
          markdown: `- 账号已冻结：冻结期间无法登录，需联系平台管理员核实解冻。
- 注销冷静期内：提交注销后 7 天内登录可按引导取消注销并恢复账号。
- 需补充绑定：如站点开启了强制手机号或 MFA 策略，按提示完成即可登录。`,
        },
      ],
    },
    {
      id: "account-protection",
      title: "账号安全防护指南",
      sections: [
        {
          id: "protect-overview",
          heading: "核心防护建议",
          content: (
            <Space orientation="vertical" size={14} style={{ width: "100%" }}>
              <P>{t("help.protectDesc")}</P>
            </Space>
          ),
          markdown: t("help.protectDesc"),
        },
        {
          id: "protect-mfa",
          heading: "开启双重认证（MFA）",
          content: (
            <Space orientation="vertical" size={14} style={{ width: "100%" }}>
              <P>
                前往「登录与安全」→「双重认证」，开启后即使密码不慎泄露，未经授权的人员也无法直接登录您的账号。支持以下验证方式：
              </P>
              <UL
                items={[
                  <>
                    <Text strong>身份验证器（TOTP）</Text>：推荐使用 Google Authenticator、Microsoft Authenticator、1Password 等离线动态口令应用，安全性最高且不受短信延迟影响。
                  </>,
                  <>
                    <Text strong>邮箱验证码</Text>：登录时向已绑定邮箱发送 6 位一次性验证码。
                  </>,
                  <>
                    <Text strong>短信验证码</Text>：向已绑定手机号发送短信验证码（需站点开启短信服务）。
                  </>,
                ]}
              />
              <Alert
                type="info"
                showIcon
                title="修改或关闭 MFA 需完成二次校验"
                description="为防止他人趁设备未锁屏关闭保护，关闭或切换 MFA 前需要先验证当前登录密码及当前生效的二次验证码。"
              />
            </Space>
          ),
          markdown: `前往「登录与安全」→「双重认证」即可开启，支持身份验证器（TOTP）、邮箱验证码与短信验证码。关闭或修改 MFA 前需要验证当前密码及当前二次验证码。`,
        },
        {
          id: "protect-passkey",
          heading: "使用通行密钥（Passkey）",
          content: (
            <Space orientation="vertical" size={14} style={{ width: "100%" }}>
              <P>
                Passkey 基于 FIDO2 / WebAuthn 标准，私钥安全保存在本机安全芯片或密码管理器中，天生防钓鱼且无需记忆复杂密码。
              </P>
              <UL
                items={[
                  <>在「登录与安全」→「通行密钥」中点击添加，为常用电脑、手机或硬件密钥分别命名以便识别。</>,
                  <>当设备更换、丢失或不再使用时，请及时在列表中删除对应的通行密钥。</>,
                ]}
              />
            </Space>
          ),
          markdown: `Passkey 基于 FIDO2 / WebAuthn 标准，私钥保存在本机安全芯片中，天生防钓鱼。可在「登录与安全」中为常用设备绑定并命名，设备丢失或弃用时请及时删除。`,
        },
      ],
    },
    {
      id: "profile-bindings",
      title: "个人资料与绑定管理",
      sections: [
        {
          id: "profile-basic",
          heading: "头像、昵称与语言偏好",
          content: (
            <Space orientation="vertical" size={14} style={{ width: "100%" }}>
              <UL
                items={[
                  <>
                    <Text strong>头像上传与裁剪</Text>：在「个人信息」中点击「上传头像」，选择图片后可在弹窗内自由拖动位置、滑块或滚轮缩放（100%–300%），确认后自动裁剪为圆形并转换为高清 WebP 图像。
                  </>,
                  <>
                    <Text strong>昵称与性别</Text>：修改后会同步展示在个人资料及已授权读取 <IC>profile</IC> 权限的应用中。
                  </>,
                  <>
                    <Text strong>语言喜好</Text>：支持 15 种界面语言，保存后下次登录将优先按您的语言偏好展示页面。
                  </>,
                ]}
              />
            </Space>
          ),
          markdown: `- 头像上传与裁剪：在「个人信息」中上传图片后，可拖动定位并缩放裁剪，自动转换为 WebP 格式。
- 昵称与性别：修改后同步展示在账号中心及授权读取 profile 的应用中。
- 语言喜好：支持 15 种界面语言，保存后登录优先使用所选语言。`,
        },
        {
          id: "profile-security-bindings",
          heading: "修改邮箱、手机号与密码",
          content: (
            <Space orientation="vertical" size={14} style={{ width: "100%" }}>
              <UL
                items={[
                  <>
                    <Text strong>更换绑定邮箱</Text>：需向新邮箱发送并验证 6 位验证码，且新邮箱不能已被其他账号占用。
                  </>,
                  <>
                    <Text strong>更换绑定手机号</Text>：若当前已绑定手机号，需先完成原手机号验证码校验，再验证新手机号；首次绑定则直接验证新手机号即可。
                  </>,
                  <>
                    <Text strong>修改登录密码</Text>：需验证当前登录密码，且新密码不能与旧密码相同。建议长度至少 8 位并包含字母与数字组合。
                  </>,
                ]}
              />
            </Space>
          ),
          markdown: `- 更换邮箱：需验证新邮箱收到的 6 位验证码，且新邮箱未被其他账号使用。
- 更换手机号：已绑定手机号时需先验证原手机号，再验证新手机号。
- 修改密码：需验证当前密码，新密码不可与旧密码相同。`,
        },
      ],
    },
    {
      id: "app-authorization",
      title: "第三方应用授权管理",
      sections: [
        {
          id: "auth-scopes",
          heading: "常见授权范围（Scope）说明",
          content: (
            <Space orientation="vertical" size={14} style={{ width: "100%" }}>
              <P>
                使用本账号登录第三方应用时，授权确认页会明确展示该应用申请的权限范围。各标准 Scope 含义如下：
              </P>
              <Table
                size="small"
                pagination={false}
                rowKey="scope"
                columns={[
                  { title: "权限标识", dataIndex: "scope", width: 150 },
                  { title: "权限说明", dataIndex: "desc" },
                ]}
                dataSource={[
                  { scope: <IC>openid</IC>, desc: "确认您的唯一身份标识（Subject ID），用于建立单点登录会话。" },
                  { scope: <IC>profile</IC>, desc: "读取您的公开个人资料，包括昵称与头像。" },
                  { scope: <IC>email</IC>, desc: "读取您绑定的邮箱地址。" },
                  { scope: <IC>phone</IC>, desc: "读取您绑定的手机号信息。" },
                  { scope: <IC>gateway.read</IC>, desc: "以您的身份访问受授权保护的业务接口资源。" },
                ]}
              />
            </Space>
          ),
          markdown: `| 权限标识 | 权限说明 |
| --- | --- |
| openid | 确认您的唯一身份标识，建立登录会话 |
| profile | 读取昵称、头像等公开资料 |
| email | 读取绑定的邮箱地址 |
| phone | 读取绑定的手机号信息 |
| gateway.read | 访问受保护的业务接口资源 |`,
        },
        {
          id: "auth-revoke",
          heading: "查看与撤销异常授权",
          content: (
            <Space orientation="vertical" size={14} style={{ width: "100%" }}>
              <P>{t("help.authIssueDesc")}</P>
              <Alert
                type="warning"
                showIcon
                title="发现陌生应用授权怎么办？"
                description="请立即在「绑定授权」页面勾选并撤销陌生应用的授权，随后前往「登录与安全」修改密码并开启双重认证，防止账号被持续滥用。"
              />
            </Space>
          ),
          markdown: `${t("help.authIssueDesc")}

> 如发现陌生应用授权，请立即在「绑定授权」中撤销，并前往「登录与安全」修改密码与开启双重认证。`,
        },
      ],
    },
    {
      id: "privacy-data",
      title: "隐私保护与数据管理",
      sections: [
        {
          id: "privacy-export",
          heading: "导出个人数据",
          content: (
            <Space orientation="vertical" size={14} style={{ width: "100%" }}>
              <P>
                本系统遵循数据最小化原则，仅保留注册国家、邮箱、手机号（如有）、授权记录及必要的登录安全日志。
              </P>
              <P>
                您可以随时前往「隐私中心」→「下载用户数据」，在验证当前登录密码后，将个人基本资料与未撤销的授权应用记录导出为 <IC>CSV</IC> 文件留存。
              </P>
            </Space>
          ),
          markdown: `本系统遵循数据最小化原则。可随时前往「隐私中心」→「下载用户数据」，验证当前密码后将个人资料与未撤销的授权记录导出为 CSV 文件。`,
        },
        {
          id: "privacy-deletion",
          heading: "账号注销向导与 7 天冷静期",
          content: (
            <Space orientation="vertical" size={14} style={{ width: "100%" }}>
              <P>
                如果您决定不再使用当前账号，可在「隐私中心」→「注销账号」中通过三步注销向导完成申请：
              </P>
              <UL
                items={[
                  <>第一步（风险确认）：确认账号资料、会话、MFA、通行密钥与站内通知将被永久删除，且所有已授权第三方应用将在注销后自动解绑并清理令牌数据。</>,
                  <>第二步（前置条件检测）：系统自动检查您是否仍拥有组织或加入了其他组织。若仍拥有组织，需先前往对应组织设置完成注销；若仍加入了其他组织，可在向导中一键退出并重新检测。</>,
                  <>第三步（安全验证）：依次验证当前密码与邮箱验证码；若系统管理员开启了注销短信校验且您的账号已绑定手机号，还需完成手机号验证码校验（未绑定手机号或管理员关闭该开关时自动跳过）。</>,
                ]}
              />
              <Alert
                type="warning"
                showIcon
                title="7 天冷静期与不可逆提醒"
                description="提交注销申请后进入 7 天冷静期：7 天内只要重新登录并确认，即可自动取消注销；超过 7 天未登录，系统将永久删除您的账号及全部授权数据且无法恢复。"
              />
            </Space>
          ),
          markdown: `在「隐私中心」→「注销账号」通过三步向导提交申请：1. 风险确认（自动解绑全部第三方应用）；2. 前置条件检测（须先注销拥有的组织并退出全部已加入组织）；3. 密码与邮箱验证码校验（如开启且已绑定手机号则同时校验短信验证码）。申请后有 7 天冷静期，期满永久删除。`,
        },
      ],
    },
    {
      id: "faq",
      title: "常见问题",
      sections: [
        {
          id: "faq-otp",
          heading: "验证码与发信问题",
          content: (
            <Space orientation="vertical" size={14} style={{ width: "100%" }}>
              <QA q="收不到邮箱验证码或短信验证码怎么办？">
                请先确认填写的邮箱/手机号拼写无误，并检查邮件垃圾箱或拦截列表。如果页面提示「请求过于频繁」或「发信通道进入保护状态」，请等待冷却倒计时结束后再重试。
              </QA>
              <QA q="为什么连续点了几次发送，输入验证码却提示错误？">
                系统以最新生成的验证码为准，旧验证码会被覆盖或过期。请务必使用最新收到的一条 6 位验证码。
              </QA>
            </Space>
          ),
          markdown: `**收不到邮箱验证码或短信验证码怎么办？**
请确认邮箱/手机号无误并检查垃圾箱；若触发频率限制或通道保护，请等待冷却后重试。

**为什么连续发送多次后输入仍提示错误？**
旧验证码会被覆盖或过期，请使用最新收到的一条验证码。`,
        },
        {
          id: "faq-session",
          heading: "会话与设备问题",
          content: (
            <Space orientation="vertical" size={14} style={{ width: "100%" }}>
              <QA q="为什么提示「浏览器会话冲突」？">
                您在同一个浏览器的其他标签页登录了另一个账号。为了避免误操作他人数据，系统会拦截旧标签页的请求，您只需刷新页面同步为当前账号，或退出后重新登录所需账号即可。
              </QA>
              <QA q="更换手机后，原来的 MFA 验证器或通行密钥无法使用怎么办？">
                若您仍保留其他可用登录方式（如邮箱验证码或备用 Passkey），登录后可在「登录与安全」中重新配置。若所有验证方式均已不可用，请通过「联系我们」提交账号信息联系管理员协助核验重置。
              </QA>
            </Space>
          ),
          markdown: `**为什么提示「浏览器会话冲突」？**
同一浏览器其他标签页登录了不同账号，刷新同步或退出重新登录即可。

**更换手机后原 MFA 或通行密钥无法使用怎么办？**
若有其他可用方式可登录后重设；若均不可用请通过「联系我们」联系管理员核验重置。`,
        },
      ],
    },
    buildContactDoc(t),
  ];
}

function getZhTWDocs(siteName: string, t: TFunction): HelpDocItem[] {
  const brand = siteName || "帳號中心";
  return [
    {
      id: "overview",
      title: "帳號中心簡介",
      sections: [
        {
          id: "overview-what",
          heading: "什麼是統一帳號中心",
          content: (
            <Space orientation="vertical" size={14} style={{ width: "100%" }}>
              <P>
                <Text strong>{brand}</Text> 是基於標準 OIDC / OAuth 2.0 協議建置的統一身分認證與單一登入（SSO）平台。
                只需維護一組帳號，即可安全登入已接入的各類應用，並在此集中管理安全憑證、個人資料、授權紀錄與隱私資料。
              </P>
              <Alert
                type="info"
                showIcon
                title="單瀏覽器單帳號會話保護"
                description="為避免多帳號混用造成授權錯亂，同一瀏覽器目前僅維持一個活躍帳號會話。如需切換帳號，請先點擊右上角「登出」後再重新登入。"
              />
            </Space>
          ),
          markdown: `${brand} 是基於標準 OIDC / OAuth 2.0 協議建置的統一身分認證平台。同一瀏覽器目前僅維持一個活躍帳號會話，切換帳號請先登出。`,
        },
        {
          id: "overview-modules",
          heading: "功能模組一覽",
          content: (
            <Table
              size="small"
              pagination={false}
              rowKey="module"
              columns={[
                { title: "功能模組", dataIndex: "module", width: 150 },
                { title: "主要用途", dataIndex: "desc" },
              ]}
              dataSource={[
                {
                  module: "登入與安全",
                  desc: "管理綁定信箱、手機號碼、登入密碼、雙重認證（MFA）、通行金鑰（Passkey）與最近登入紀錄。",
                },
                {
                  module: "個人資訊",
                  desc: "上傳並裁剪圓形頭像，修改暱稱、性別與介面語言偏好，查看使用者 ID 與註冊資訊。",
                },
                {
                  module: "隱私中心",
                  desc: "檢視資料最小化說明，支援驗證密碼後匯出個人資料（CSV）或提交帳號註銷申請。",
                },
                {
                  module: "綁定授權",
                  desc: "檢視已授權的第三方應用清單與權限範圍，支援單筆或批次撤銷授權。",
                },
              ]}
            />
          ),
          markdown: `| 功能模組 | 主要用途 |
| --- | --- |
| 登入與安全 | 管理信箱、手機、密碼、MFA、Passkey 與最近登入紀錄 |
| 個人資訊 | 上傳裁剪頭像、修改暱稱、性別與語言偏好 |
| 隱私中心 | 匯出個人資料（CSV）與申請帳號註銷 |
| 綁定授權 | 檢視與撤銷第三方應用授權 |`,
        },
      ],
    },
    {
      id: "login-methods",
      title: "登入方式說明",
      sections: [
        {
          id: "login-methods-list",
          heading: "支援的登入方式",
          content: (
            <Space orientation="vertical" size={14} style={{ width: "100%" }}>
              <P>平台支援多種登入憑證，實際可用方式以站點管理員啟用的策略為準：</P>
              <UL
                items={[
                  <><Text strong>帳號密碼登入</Text>：通用桌面與行動端登入方式。</>,
                  <><Text strong>信箱 / 簡訊驗證碼</Text>：免記密碼快速登入，需已綁定有效信箱或手機號碼。</>,
                  <><Text strong>通行金鑰（Passkey）</Text>：支援指紋、臉部辨識或硬體安全金鑰的無密碼高安全登入。</>,
                  <><Text strong>掃碼登入</Text>：在電腦端快速確認登入，降低公共裝置輸入密碼的風險。</>,
                ]}
              />
            </Space>
          ),
          markdown: `支援帳號密碼、信箱/簡訊驗證碼、通行金鑰（Passkey）與掃碼登入，實際以站點策略為準。`,
        },
        {
          id: "login-methods-stepup",
          heading: "風險校驗與二次驗證",
          content: (
            <P>
              當系統偵測到新裝置、異地登入或短時間內多次登入失敗時，可能自動觸發圖形驗證、二次驗證（MFA / Step-Up）或短暫冷卻保護以保障帳號安全。
            </P>
          ),
          markdown: `偵測到新裝置、異地登入或多次失敗時，系統可能觸發圖形驗證、二次驗證或冷卻保護。`,
        },
      ],
    },
    {
      id: "login-issues",
      title: "帳號無法登入排查",
      sections: [
        {
          id: "login-issues-credentials",
          heading: "憑證或驗證碼失敗",
          content: <P>{t("help.loginIssueDesc")}</P>,
          markdown: t("help.loginIssueDesc"),
        },
        {
          id: "login-issues-oidc",
          heading: "授權頁面停留過久導致回呼失效",
          content: (
            <Alert
              type="warning"
              showIcon
              title="出現「登入會話已過期 / authorization context not found or expired」怎麼辦？"
              description="透過第三方應用跳轉至登入頁時，一次性 OIDC 授權參數有效期為 30 分鐘。若停留過久導致失效，請點擊頁面上的「重新登入」或返回原應用再次發起登入。"
            />
          ),
          markdown: `一次性 OIDC 授權參數有效期為 30 分鐘，停留過久失效時請點擊「重新登入」或返回原應用重新發起。`,
        },
      ],
    },
    {
      id: "account-protection",
      title: "帳號安全防護指南",
      sections: [
        {
          id: "protect-overview",
          heading: "核心防護建議",
          content: <P>{t("help.protectDesc")}</P>,
          markdown: t("help.protectDesc"),
        },
        {
          id: "protect-mfa",
          heading: "啟用雙重認證（MFA）與通行金鑰",
          content: (
            <P>
              建議前往「登入與安全」啟用雙重認證（支援身分驗證器 TOTP、信箱或簡訊驗證碼），並為常用裝置綁定通行金鑰（Passkey）。裝置更換或遺失時請及時移除舊金鑰。
            </P>
          ),
          markdown: `建議前往「登入與安全」啟用 MFA 與 Passkey，裝置遺失或停用時請及時移除。`,
        },
      ],
    },
    {
      id: "profile-bindings",
      title: "個人資料與綁定管理",
      sections: [
        {
          id: "profile-basic",
          heading: "頭像裁剪、基本資料與安全綁定",
          content: (
            <UL
              items={[
                <><Text strong>頭像上傳與裁剪</Text>：在「個人資訊」上傳圖片後，可拖曳定位與縮放（100%–300%）裁剪為圓形頭像並自動轉為 WebP。</>,
                <><Text strong>語言偏好</Text>：支援 15 種介面語言，儲存後登入將優先套用。</>,
                <><Text strong>更換信箱 / 手機 / 密碼</Text>：均需完成對應驗證碼或目前密碼校驗，確保為本人操作。</>,
              ]}
            />
          ),
          markdown: `- 頭像上傳支援拖曳與縮放裁剪並轉為 WebP。
- 語言偏好支援 15 種介面語言。
- 更換信箱、手機與密碼均需完成身分驗證。`,
        },
      ],
    },
    {
      id: "app-authorization",
      title: "第三方應用授權管理",
      sections: [
        {
          id: "auth-revoke",
          heading: "檢視與撤銷異常授權",
          content: <P>{t("help.authIssueDesc")}</P>,
          markdown: t("help.authIssueDesc"),
        },
      ],
    },
    {
      id: "privacy-data",
      title: "隱私保護與資料管理",
      sections: [
        {
          id: "privacy-export",
          heading: "匯出個人資料與帳號註銷",
          content: (
            <Space orientation="vertical" size={14} style={{ width: "100%" }}>
              <P>
                您可隨時於「隱私中心」驗證目前密碼後匯出個人資料與授權紀錄（CSV）。
              </P>
              <Alert
                type="warning"
                showIcon
                title="帳號註銷 7 天冷靜期"
                description="提交註銷申請後 7 天內重新登入可自動取消註銷；超過 7 天未登入則系統將永久刪除帳號與授權資料且無法復原。"
              />
            </Space>
          ),
          markdown: `可於「隱私中心」匯出個人資料（CSV）或提交註銷申請；註銷有 7 天冷靜期，期間重新登入可取消。`,
        },
      ],
    },
    {
      id: "faq",
      title: "常見問題",
      sections: [
        {
          id: "faq-general",
          heading: "常見問題解答",
          content: (
            <Space orientation="vertical" size={14} style={{ width: "100%" }}>
              <QA q="收不到信箱或簡訊驗證碼怎麼辦？">
                請確認信箱或手機號碼無誤並檢查垃圾郵件匣；若觸發冷卻限制，請稍候再試，並以最新收到的一則驗證碼為準。
              </QA>
              <QA q="為什麼提示「瀏覽器會話衝突」？">
                同一瀏覽器其他分頁登入了不同帳號，重新整理頁面同步為目前帳號，或登出後重新登入即可。
              </QA>
            </Space>
          ),
          markdown: `**收不到驗證碼怎麼辦？** 請檢查垃圾郵件匣，等待冷卻後重試並以最新驗證碼為準。
**為什麼提示瀏覽器會話衝突？** 同一瀏覽器其他分頁登入了不同帳號，重新整理或登出重登即可。`,
        },
      ],
    },
    buildContactDoc(t),
  ];
}

function getEnDocs(siteName: string, t: TFunction): HelpDocItem[] {
  const brand = siteName || "Account Center";
  return [
    {
      id: "overview",
      title: "Account Center Overview",
      sections: [
        {
          id: "overview-what",
          heading: "What is the Unified Account Center",
          content: (
            <Space orientation="vertical" size={14} style={{ width: "100%" }}>
              <P>
                <Text strong>{brand}</Text> is a unified identity and Single Sign-On (SSO) platform built on OIDC / OAuth 2.0.
                With a single account, you can sign in securely to connected web and mobile applications while managing your security credentials, profile, authorized apps, and privacy data in one place.
              </P>
              <Alert
                type="info"
                showIcon
                title="Single-account browser session"
                description="To prevent cross-account authorization mix-ups, only one active account session is kept per browser at a time. To switch accounts, please sign out from the top-right menu first."
              />
            </Space>
          ),
          markdown: `${brand} is a unified identity and SSO platform built on OIDC / OAuth 2.0. Only one active account session is kept per browser; sign out before switching accounts.`,
        },
        {
          id: "overview-modules",
          heading: "Key Modules",
          content: (
            <Table
              size="small"
              pagination={false}
              rowKey="module"
              columns={[
                { title: "Module", dataIndex: "module", width: 170 },
                { title: "What You Can Do", dataIndex: "desc" },
              ]}
              dataSource={[
                {
                  module: "Sign-In & Security",
                  desc: "Manage email, phone number, password, multi-factor authentication (MFA), Passkeys, and review recent sign-in activity.",
                },
                {
                  module: "Personal Info",
                  desc: "Upload and crop your circular avatar, update nickname, gender, and preferred language, and view your User ID.",
                },
                {
                  module: "Privacy Center",
                  desc: "Review data minimization policies, export your account data (CSV), or request account deletion.",
                },
                {
                  module: "Authorizations",
                  desc: "Inspect connected third-party applications and granted scopes, and revoke individual or multiple authorizations.",
                },
              ]}
            />
          ),
          markdown: `| Module | What You Can Do |
| --- | --- |
| Sign-In & Security | Manage email, phone, password, MFA, Passkeys, and recent logins |
| Personal Info | Upload & crop avatar, update nickname, gender, and language preference |
| Privacy Center | Export account data (CSV) and request account deletion |
| Authorizations | Review and revoke third-party application permissions |`,
        },
      ],
    },
    {
      id: "login-methods",
      title: "Sign-In Methods",
      sections: [
        {
          id: "login-methods-list",
          heading: "Supported Sign-In Methods",
          content: (
            <Space orientation="vertical" size={14} style={{ width: "100%" }}>
              <P>
                Available sign-in options depend on the authentication policies enabled by your site administrator:
              </P>
              <UL
                items={[
                  <><Text strong>Password</Text>: Standard email/username and password authentication.</>,
                  <><Text strong>Email / SMS OTP</Text>: One-time 6-digit verification code sent to your bound email or phone number.</>,
                  <><Text strong>Passkey (WebAuthn)</Text>: Phishing-resistant passwordless sign-in using biometrics or security keys.</>,
                  <><Text strong>QR Code Sign-In</Text>: Scan and confirm from a trusted signed-in device.</>,
                ]}
              />
            </Space>
          ),
          markdown: `Supported sign-in methods include Password, Email/SMS OTP, Passkey (WebAuthn), and QR Code Sign-In depending on site policy.`,
        },
        {
          id: "login-methods-stepup",
          heading: "Risk Checks & Step-Up Verification",
          content: (
            <P>
              When an unusual device, location, network, or repeated failed sign-in attempt is detected, the risk engine may require a security challenge (CAPTCHA), step-up MFA verification, or a brief cooldown to protect your account.
            </P>
          ),
          markdown: `Unusual devices, locations, or repeated failures may trigger a security challenge, step-up MFA verification, or a temporary cooldown.`,
        },
      ],
    },
    {
      id: "login-issues",
      title: "Sign-In Troubleshooting",
      sections: [
        {
          id: "login-issues-credentials",
          heading: "Invalid Credentials or Expired Codes",
          content: <P>{t("help.loginIssueDesc")}</P>,
          markdown: t("help.loginIssueDesc"),
        },
        {
          id: "login-issues-oidc",
          heading: "Expired OIDC Authorization Context",
          content: (
            <Space orientation="vertical" size={14} style={{ width: "100%" }}>
              <P>
                When signing in from a connected application, the one-time OIDC authorization parameters (<IC>state</IC>, <IC>nonce</IC>, PKCE) remain valid for <Text strong>30 minutes</Text>.
              </P>
              <Alert
                type="warning"
                showIcon
                title="Seeing 'authorization context not found or expired'?"
                description="If the login page stayed open past the 30-minute window, click 'Sign In Again' on the page or return to the application and initiate sign-in once more."
              />
            </Space>
          ),
          markdown: `OIDC authorization parameters remain valid for 30 minutes. If expired, click 'Sign In Again' or restart sign-in from the target application.`,
        },
      ],
    },
    {
      id: "account-protection",
      title: "Account Security Guide",
      sections: [
        {
          id: "protect-overview",
          heading: "Best Practices",
          content: <P>{t("help.protectDesc")}</P>,
          markdown: t("help.protectDesc"),
        },
        {
          id: "protect-mfa",
          heading: "Enable MFA & Passkeys",
          content: (
            <Space orientation="vertical" size={14} style={{ width: "100%" }}>
              <P>
                Go to <Text strong>Sign-In & Security</Text> to enable Multi-Factor Authentication (Authenticator App TOTP, Email, or SMS) and register Passkeys on your trusted devices.
              </P>
              <Alert
                type="info"
                showIcon
                title="Verification required to modify MFA"
                description="Disabling or changing MFA requires verifying your current password and active second-factor code."
              />
            </Space>
          ),
          markdown: `Enable MFA (TOTP, Email, or SMS) and register Passkeys under Sign-In & Security. Modifying MFA requires verifying your current password and active MFA code.`,
        },
      ],
    },
    {
      id: "profile-bindings",
      title: "Profile & Bindings",
      sections: [
        {
          id: "profile-basic",
          heading: "Avatar Cropping, Profile & Security Bindings",
          content: (
            <UL
              items={[
                <><Text strong>Avatar Cropping</Text>: Upload an image under Personal Info, drag to position and zoom (100%–300%) inside the circular preview, and confirm to save as WebP.</>,
                <><Text strong>Language Preference</Text>: Choose from 15 supported languages; your preference is applied automatically on future sign-ins.</>,
                <><Text strong>Email, Phone & Password</Text>: Changing bound email, phone, or password requires verifying the corresponding OTP or current password.</>,
              ]}
            />
          ),
          markdown: `- Avatar Cropping: Drag and zoom before uploading; saved as WebP.
- Language Preference: 15 languages supported.
- Email, Phone & Password: Identity verification required before updating.`,
        },
      ],
    },
    {
      id: "app-authorization",
      title: "App Authorizations",
      sections: [
        {
          id: "auth-scopes",
          heading: "Permission Scopes Explained",
          content: (
            <Table
              size="small"
              pagination={false}
              rowKey="scope"
              columns={[
                { title: "Scope", dataIndex: "scope", width: 150 },
                { title: "Description", dataIndex: "desc" },
              ]}
              dataSource={[
                { scope: <IC>openid</IC>, desc: "Verifies your unique identity and establishes an SSO session." },
                { scope: <IC>profile</IC>, desc: "Grants read access to your public profile (nickname and avatar)." },
                { scope: <IC>email</IC>, desc: "Grants read access to your bound email address." },
                { scope: <IC>phone</IC>, desc: "Grants read access to your bound phone number." },
                { scope: <IC>gateway.read</IC>, desc: "Allows accessing protected API resources on your behalf." },
              ]}
            />
          ),
          markdown: `| Scope | Description |
| --- | --- |
| openid | Verifies identity and establishes SSO session |
| profile | Accesses nickname and avatar |
| email | Accesses bound email address |
| phone | Accesses bound phone number |
| gateway.read | Accesses protected API resources |`,
        },
        {
          id: "auth-revoke",
          heading: "Revoking Authorizations",
          content: <P>{t("help.authIssueDesc")}</P>,
          markdown: t("help.authIssueDesc"),
        },
      ],
    },
    {
      id: "privacy-data",
      title: "Privacy & Data",
      sections: [
        {
          id: "privacy-export",
          heading: "Data Export & Account Deletion",
          content: (
            <Space orientation="vertical" size={14} style={{ width: "100%" }}>
              <P>
                Under <Text strong>Privacy Center</Text>, you can verify your password to download your profile and active authorization records as a <IC>CSV</IC> file, or start the 3-step <Text strong>Account Deletion Wizard</Text> (1. Risk notice & automatic revocation of all authorized third-party apps → 2. Pre-flight check requiring all owned organizations to be deleted and joined organizations left → 3. Password & email verification, plus SMS verification only when enabled by platform settings and a phone is bound).
              </P>
              <Alert
                type="warning"
                showIcon
                title="7-day cooling-off period for account deletion"
                description="After requesting account deletion, signing in within 7 days automatically cancels the request. After 7 days without signing in, your account and authorization data are permanently removed."
              />
            </Space>
          ),
          markdown: `Export your data as CSV or request account deletion in Privacy Center. Deletion has a 7-day cooling-off period during which signing in cancels the deletion.`,
        },
      ],
    },
    {
      id: "faq",
      title: "FAQ",
      sections: [
        {
          id: "faq-general",
          heading: "Frequently Asked Questions",
          content: (
            <Space orientation="vertical" size={14} style={{ width: "100%" }}>
              <QA q="Not receiving email or SMS verification codes?">
                Double-check your email address or phone number and inspect your spam folder. If a cooldown or rate limit is active, wait until the timer finishes and always use the most recently received code.
              </QA>
              <QA q="Why do I see a browser session conflict page?">
                Another account signed in on a different tab in the same browser. Refresh to sync with the active account, or sign out and sign in with the account you want to use.
              </QA>
              <QA q="What if I lost access to my MFA device or Passkey?">
                Use another bound sign-in method if available to reconfigure MFA under Sign-In & Security. Otherwise, reach out to support via Contact Us for identity verification and recovery.
              </QA>
            </Space>
          ),
          markdown: `**Not receiving verification codes?** Check spam folder, wait for cooldown, and use the latest code.
**Browser session conflict?** Another account signed in on another tab; refresh or sign out and sign in again.
**Lost MFA or Passkey?** Use an alternative sign-in method or contact support for recovery.`,
        },
      ],
    },
    buildContactDoc(t),
  ];
}

export function getHelpDocs(
  lang: HelpDocsLang,
  siteName: string,
  t: TFunction,
): HelpDocItem[] {
  const baseDocs =
    lang === "zh-CN"
      ? getZhCNDocs(siteName, t)
      : lang === "zh-TW"
        ? getZhTWDocs(siteName, t)
        : getEnDocs(siteName, t);
  const orgDocs = getOrgHelpDocs(lang, siteName);
  const faqIdx = baseDocs.findIndex((item) => item.id === "faq");
  if (faqIdx === -1) {
    return [...baseDocs, ...orgDocs];
  }
  return [
    ...baseDocs.slice(0, faqIdx),
    ...orgDocs,
    ...baseDocs.slice(faqIdx),
  ];
}
