import React from "react";
import { Alert, Space, Table, Typography } from "antd";
import type { HelpDocItem, HelpDocsLang } from "./types";

const { Paragraph } = Typography;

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

function getZhCNOrgDocs(siteName: string): HelpDocItem[] {
  return [
    {
      id: "org-overview",
      title: "组织功能简介与账号归属",
      sections: [
        {
          id: "org-what-is",
          heading: "什么是组织与工作台",
          content: (
            <Space orientation="vertical" size={12} style={{ width: "100%" }}>
              <P>
                {siteName} 提供多租户企业组织与工作台能力，适用于企业团队、工作室或开源社区进行统一的成员管理、部门架构维护、细粒度权限分配以及 OIDC/OAuth 2.0 应用接入。
              </P>
              <UL
                items={[
                  <>独立工作台：每个组织拥有专属工作空间（<IC>/org/:orgId</IC>），集中管理组织应用、成员、部门、自定义用户组、角色权限、审计日志与安全策略。</>,
                  <>多身份无缝切换：同一个个人账号可以同时加入多个组织，登录时可在身份选择页选择要进入的个人账号或某个组织工作台，进入后也可随时通过顶部身份切换器切换。</>,
                  <>统一单点登录：支持通过 <IC>/login?org=&lt;slug&gt;</IC> 直达指定组织上下文，并可在 OIDC 令牌中按需签发组织、角色与用户组声明。</>,
                ]}
              />
            </Space>
          ),
          markdown: `${siteName} 提供多租户企业组织与工作台能力，支持统一管理成员、部门树、自定义用户组、RBAC 角色权限与 OIDC 应用接入。支持多身份切换及 \`/login?org=<slug>\` 直达指定组织。`,
        },
        {
          id: "org-account-ownership",
          heading: "账号归属模式说明",
          content: (
            <Space orientation="vertical" size={12} style={{ width: "100%" }}>
              <P>
                平台支持「个人账号」与「企业托管账号」两种归属模式，满足个人协作与企业统一管控的不同需求：
              </P>
              <Table
                size="small"
                pagination={false}
                rowKey="mode"
                columns={[
                  { title: "账号模式", dataIndex: "mode", width: 140 },
                  { title: "创建方式", dataIndex: "origin", width: 160 },
                  { title: "身份与权限说明", dataIndex: "desc" },
                ]}
                dataSource={[
                  {
                    mode: "个人账号",
                    origin: "用户自助注册",
                    desc: "归属平台个人所有。可被一个或多个企业邀请加入，同时拥有个人身份与多个企业身份；离职或退出组织后，个人账号本身不受影响。",
                  },
                  {
                    mode: "企业托管账号",
                    origin: "组织管理员创建",
                    desc: "归属指定企业组织管理，登录后直接进入该企业工作台，不可切换至个人账号中心或加入其他组织；组织管理员可重置其密码或停用其成员资格。",
                  },
                ]}
              />
            </Space>
          ),
          markdown: `平台支持「个人账号」（自助注册，可同时加入多个企业并自由切换个人与企业身份）与「企业托管账号」（由组织管理员创建，归属单一企业管控，不可切换个人身份）。`,
        },
        {
          id: "org-join-and-switch",
          heading: "如何加入、登录、退出组织与切换身份",
          content: (
            <Space orientation="vertical" size={12} style={{ width: "100%" }}>
              <UL
                items={[
                  <>接受组织邀请：当企业管理员向你的邮箱发送邀请后，登录账号进入左侧「我的组织」即可看到待处理邀请卡片，点击「接受」即刻成为该组织成员。</>,
                  <>组织登录直达：在登录页点击登录按钮下方的「组织登录」，支持「组织代码（Slug）登录」与「企业邮箱登录」两种方式。通过组织登录成功后无需经过身份选择页，直接进入对应组织工作台；纯企业托管账号仅支持通过组织登录接入。</>,
                  <>随时切换与退出组织：进入个人账号中心或组织工作台后，可通过页面顶部身份切换器自由切换身份；非组织所有者可随时在「我的组织」中点击「退出组织」自助退出，退出后该组织及其关联应用的访问权限将立即回收。</>,
                  <>修改平台邮箱同步：个人账号在「登录与安全」修改邮箱时，若已拥有或加入组织，修改后所有所属组织中的账号邮箱与登录凭证会同步更新；企业托管账号邮箱由所属组织统一管理，不支持自助修改。</>,
                ]}
              />
            </Space>
          ),
          markdown: `- 在「我的组织」中接受邀请即可加入组织，非所有者可随时自助「退出组织」。\n- 登录页支持「组织登录」（组织代码 Slug 或企业邮箱），登录成功后直达目标组织工作台，无需选择身份；纯企业托管账号仅支持组织登录。\n- 个人账号修改邮箱会自动同步至所属全部组织；企业托管账号邮箱不可自助修改。`,
        },
      ],
    },
    {
      id: "org-usage",
      title: "申请创建与使用指南",
      sections: [
        {
          id: "org-apply-create",
          heading: "一、如何申请创建组织权限",
          content: (
            <Space orientation="vertical" size={12} style={{ width: "100%" }}>
              <P>
                为保障平台合规与安全，普通用户默认不具备直接创建组织的权限。你可以按以下步骤完成申请：
              </P>
              <UL
                items={[
                  <>进入个人账号中心左侧的「我的组织」页面。</>,
                  <>若当前暂无创建权限，点击页面内的「申请创建组织权限」按钮打开申请表单。</>,
                  <>填写拟创建组织名称、主体类型（企业/工作室/社区/个人开发者）、联系人姓名、联系方式、使用场景说明以及资质证明材料说明。</>,
                  <>按需上传证明材料附件：支持 <IC>PDF</IC>、<IC>PNG</IC>、<IC>JPG</IC>、<IC>WEBP</IC>、<IC>ZIP</IC>、<IC>RAR</IC>、<IC>7Z</IC> 格式，单个文件不超过 <IC>10MB</IC>，最多上传 <IC>3</IC> 个附件。</>,
                  <>提交后等待平台管理员审批。审批通过后（或由平台管理员直接为你开启创建权限），页面右上角将出现「创建组织」按钮；若申请被驳回，页面会展示具体驳回原因，修改补充材料后可重新提交。</>,
                ]}
              />
              <Alert
                type="info"
                showIcon
                message="所有上传的证明材料附件均采用私有隔离存储，仅你本人与具备组织审核权限的平台管理员可鉴权下载，绝不会对外公开。"
              />
            </Space>
          ),
          markdown: `1. 进入「我的组织」，点击「申请创建组织权限」。\n2. 填写拟创建组织名、主体类型、联系方式、用途说明，并可上传最多 3 个附件（单文件 <= 10MB，支持 PDF/PNG/JPG/WEBP/ZIP/RAR/7Z）。\n3. 管理员审批通过后即可点击「创建组织」创建自己的组织。`,
        },
        {
          id: "org-create-slug",
          heading: "二、创建组织与企业标识（Slug）",
          content: (
            <Space orientation="vertical" size={12} style={{ width: "100%" }}>
              <P>
                获得创建权限后，点击「创建组织」填写组织名称、企业标识（Slug）与简介即可完成创建，你会自动成为该组织的「组织所有者（Organization Owner）」。
              </P>
              <UL
                items={[
                  <>企业标识（Slug）是全平台唯一的短标识（仅支持小写字母、数字和连字符，如 <IC>acme</IC>、<IC>my-team</IC>），被其他组织占用后不可重复使用。</>,
                  <>该标识用于界面上的 <IC>@slug</IC> 展示、指定组织直达登录（<IC>/login?org=slug</IC>）以及 OIDC 令牌中的 <IC>org_slug</IC> 字段。</>,
                  <>创建后，组织所有者或具备设置权限的管理员可随时在工作台「组织设置」中修改名称、Logo、简介与登录安全策略。</>,
                ]}
              />
            </Space>
          ),
          markdown: `获得权限后点击「创建组织」，填写名称与全局唯一标识（Slug，支持小写字母、数字与连字符）。创建人自动成为组织所有者。`,
        },
        {
          id: "org-workspace-guide",
          heading: "三、组织工作台核心功能使用",
          content: (
            <Space orientation="vertical" size={12} style={{ width: "100%" }}>
              <P>进入组织工作台后，左侧导航提供完整的企业级身份与应用治理能力：</P>
              <UL
                items={[
                  <>工作台概览：查看组织成员数、部门数、应用数与用户组统计信息。</>,
                  <>应用管理：创建与配置本组织的 OIDC/OAuth 2.0 应用、管理回调地址与 Client Secret、配置应用级访问控制与单应用封禁。</>,
                  <>成员管理：通过邮箱邀请平台个人账号加入，或直接为员工创建企业托管账号、分配部门与角色、重置托管账号密码及管理成员状态。</>,
                  <>部门管理：维护多级树形部门结构，支持调整上级部门并按部门筛选成员或批量授权。</>,
                  <>自定义用户组：按项目或业务线创建自定义用户组并维护成员，配合 OIDC <IC>groups</IC> 作用域下发给下游业务系统。</>,
                  <>角色与权限：除内置的「组织所有者 / 组织管理员 / 应用开发者 / 组织成员」外，还可按需创建自定义角色，并将角色绑定到个人、用户组或整个部门。</>,
                  <>组织设置：分为「基本资料」「登录与安全」「企业邮箱」「注销组织」四个子页签。在「企业邮箱」中可绑定一个或多个全局唯一的企业邮箱根域名（不支持系统黑名单中的公共邮箱域名），并可按需开启「禁止企业邮箱域名走平台注册」以强化企业账号边界。</>,
                ]}
              />
            </Space>
          ),
          markdown: `组织工作台包含：工作台概览、应用管理、网关策略、成员管理（邀请/创建托管账号）、多级部门树、自定义用户组、RBAC 角色与权限绑定、操作与访问日志及组织设置（含基本资料、登录与安全、企业邮箱域名策略与注销组织）。`,
        },
        {
          id: "org-audit-logs",
          heading: "四、操作与访问日志记录范围",
          content: (
            <Space orientation="vertical" size={12} style={{ width: "100%" }}>
              <P>
                工作台「操作与访问日志」按组织严格隔离展示当前组织内的所有关键写操作记录（按时间倒序分页、支持手动刷新），每条记录均包含时间、操作动作、操作者姓名/邮箱及可读的操作详情：
              </P>
              <UL
                items={[
                  <>组织设置与注销：修改组织设置、更新企业邮箱域名设置、平台管理员调整/解绑企业邮箱域名、申请注销组织、撤销注销组织。</>,
                  <>应用接入：创建/修改/删除应用、重置应用密钥、更新应用访问控制组。</>,
                  <>成员与邀请：发送/批量发送/撤销/删除/批量删除成员邀请、创建/批量创建企业托管账号、更新成员信息、禁用/启用组织成员、重置托管账号密码、移出组织成员、成员主动退出组织。</>,
                  <>部门与自定义用户组：新建/更新/删除部门、新建/更新/删除自定义用户组、更新/批量添加/移出/迁移用户组成员。</>,
                  <>角色权限与网关策略：新建/更新/删除自定义角色、新增/解除角色授权绑定、保存/删除网关策略、更新网关安全配置。</>,
                ]}
              />
            </Space>
          ),
          markdown: `工作台「操作与访问日志」记录当前组织内的全部关键写操作，包括组织设置与注销、应用接入、成员与邀请、部门架构、自定义用户组、角色权限以及网关策略与安全配置。`,
        },
        {
          id: "org-deletion-guide",
          heading: "五、注销组织与 7 天冷静期",
          content: (
            <Space orientation="vertical" size={12} style={{ width: "100%" }}>
              <P>
                仅「组织所有者」可在工作台「组织设置」底部发起注销组织。为防止误删，注销采用三步向导与 7 天冷静期机制：
              </P>
              <UL
                items={[
                  <>第 1 步 · 风险须知：确认了解冷静期规则与永久删除范围。</>,
                  <>第 2 步 · 系统检测：系统自动校验两项前置条件——① 该组织下不能存在任何应用（需先全部删除）；② 除组织所有者本人外，不能存在其他组织成员（需先全部移出）。</>,
                  <>第 3 步 · 确认注销：输入组织名称或标识（Slug）二次核对后，组织正式进入 7 天冷静期。</>,
                  <>冷静期与永久删除：冷静期内禁止新增应用或成员，组织所有者可随时点击「撤销注销」恢复正常。7 天到期后系统自动执行永久硬删除，彻底清除该组织的日志、自定义用户组、部门架构、成员与邀请记录、网关策略、角色权限等全部关联数据，绝不影响其他组织或个人账号配置。</>,
                ]}
              />
            </Space>
          ),
          markdown: `仅组织所有者可在「组织设置」发起注销（三步向导：风险须知 -> 系统检测[需清空应用且移出其他成员] -> 名称/Slug 确认）。进入 7 天冷静期期间可随时撤销；到期后自动永久硬删除该组织全部关联数据，不影响个人账号或其他组织。`,
        },
      ],
    },
  ];
}

function getZhTWOrgDocs(siteName: string): HelpDocItem[] {
  return [
    {
      id: "org-overview",
      title: "組織功能簡介與帳號歸屬",
      sections: [
        {
          id: "org-what-is",
          heading: "什麼是組織與工作台",
          content: (
            <Space orientation="vertical" size={12} style={{ width: "100%" }}>
              <P>
                {siteName} 提供多租戶企業組織與工作台能力，協助企業團隊、工作室與開源社群統一管理成員、部門樹、自訂使用者群組、RBAC 細粒度權限與 OIDC/OAuth 2.0 應用接入。
              </P>
              <UL
                items={[
                  <>獨立工作台：每個組織擁有專屬空間（<IC>/org/:orgId</IC>），集中治理應用、成員、部門、群組、角色權限與稽核日誌。</>,
                  <>多身分切換：個人帳號可同時加入多個組織，登入時可在身分選擇頁挑選入口，亦可隨時由頂部切換器無縫切換。</>,
                  <>指定組織登入：支援透過 <IC>/login?org=&lt;slug&gt;</IC> 直達指定組織上下文。</>,
                ]}
              />
            </Space>
          ),
          markdown: `${siteName} 提供多租戶組織與工作台能力，支援統一管理成員、部門、群組、角色權限與 OIDC 應用，並支援多身分無縫切換。`,
        },
        {
          id: "org-account-ownership",
          heading: "帳號歸屬模式說明",
          content: (
            <Space orientation="vertical" size={12} style={{ width: "100%" }}>
              <UL
                items={[
                  <>個人帳號：由使用者自助註冊，可受邀加入一個或多個組織，同時保留個人身分與多個組織身分；退出組織不影響個人帳號本身。</>,
                  <>企業託管帳號：由組織管理員直接建立，歸屬單一企業管控，登入後直接進入該組織工作台，無法切換至個人帳號中心或加入其他組織。</>,
                ]}
              />
            </Space>
          ),
          markdown: `支援「個人帳號」（自助註冊，可跨多組織切換）與「企業託管帳號」（由組織建立並統一管控）兩種模式。`,
        },
      ],
    },
    {
      id: "org-usage",
      title: "申請建立與使用指南",
      sections: [
        {
          id: "org-apply-create",
          heading: "一、申請建立組織權限",
          content: (
            <Space orientation="vertical" size={12} style={{ width: "100%" }}>
              <UL
                items={[
                  <>前往個人帳號中心左側「我的組織」，點擊「申請建立組織權限」。</>,
                  <>填寫擬建立組織名稱、主體類型、聯絡人、聯絡方式、使用情境與資質證明說明。</>,
                  <>可上傳最多 <IC>3</IC> 個證明材料附件（單個檔案 ≤ <IC>10MB</IC>，支援 <IC>PDF / PNG / JPG / WEBP / ZIP / RAR / 7Z</IC>）。</>,
                  <>管理員審批通過（或由管理員直接開啟權限）後，即可建立並管理自己的組織工作台。</>,
                ]}
              />
            </Space>
          ),
          markdown: `在「我的組織」點擊「申請建立組織權限」，填寫主體與用途資訊並可上傳最多 3 個附件（<= 10MB，支援 PDF/PNG/JPG/WEBP/ZIP/RAR/7Z），管理員通過後即可建立組織。`,
        },
        {
          id: "org-workspace-guide",
          heading: "二、組織工作台功能導覽",
          content: (
            <Space orientation="vertical" size={12} style={{ width: "100%" }}>
              <UL
                items={[
                  <>組織識別碼（Slug）：全平台唯一，用於 <IC>@slug</IC> 顯示、直達登入與 OIDC <IC>org_slug</IC> 欄位。</>,
                  <>工作台模組：涵蓋工作台概覽、應用接入管理、閘道策略、成員與託管帳號、多級部門樹、自訂群組、RBAC 角色綁定、操作與存取日誌及組織設定。</>,
                  <>操作與存取日誌：嚴格依組織隔離記錄目前組織內的所有關鍵寫入操作（組織設定與註銷、應用接入、成員與邀請、部門架構、自訂群組、角色權限與閘道策略），顯示操作者姓名/信箱與可讀詳情。</>,
                  <>註銷組織與 7 天冷靜期：僅組織擁有者可在「組織設定」發起三步註銷精靈（風險須知 → 系統檢測[須清空應用並移出除擁有者外全部成員] → 名稱/Slug 二次確認）。冷靜期內可隨時撤銷，7 天到期後系統自動執行永久硬刪除，徹底清除該組織全部關聯資料且不影響個人帳號或其他組織。</>,
                ]}
              />
            </Space>
          ),
          markdown: `工作台提供應用管理、閘道策略、成員與託管帳號、部門樹、自訂群組、RBAC 角色與權限綁定、操作與存取日誌（完整記錄組織寫入操作）及組織設定（支援三步檢測與 7 天冷靜期註銷組織）。`,
        },
      ],
    },
  ];
}

function getEnOrgDocs(siteName: string): HelpDocItem[] {
  return [
    {
      id: "org-overview",
      title: "Organizations & Account Ownership",
      sections: [
        {
          id: "org-what-is",
          heading: "What Are Organizations & Workspaces",
          content: (
            <Space orientation="vertical" size={12} style={{ width: "100%" }}>
              <P>
                {siteName} provides multi-tenant organization workspaces for enterprises, teams, and communities to manage members, department trees, custom groups, fine-grained RBAC roles, and OIDC/OAuth 2.0 applications in one place.
              </P>
              <UL
                items={[
                  <>Dedicated Workspace: Each organization has its own workspace (<IC>/org/:orgId</IC>) for apps, members, departments, custom groups, roles, audit logs, and security policies.</>,
                  <>Multi-Identity Switching: A personal account can belong to multiple organizations. Choose your active identity at sign-in or switch anytime from the header identity switcher.</>,
                  <>Direct Org Sign-In: Use <IC>/login?org=&lt;slug&gt;</IC> to sign directly into a specific organization context.</>,
                ]}
              />
            </Space>
          ),
          markdown: `${siteName} offers multi-tenant organization workspaces for managing members, departments, custom groups, RBAC roles, and OIDC apps, with seamless multi-identity switching.`,
        },
        {
          id: "org-account-ownership",
          heading: "Account Ownership Modes",
          content: (
            <Space orientation="vertical" size={12} style={{ width: "100%" }}>
              <UL
                items={[
                  <>Personal Account: Self-registered by the user. Can join one or more organizations via invitation while keeping personal identity intact.</>,
                  <>Enterprise-Managed Account: Provisioned by an organization administrator. Bound exclusively to that organization and signs directly into its workspace.</>,
                ]}
              />
            </Space>
          ),
          markdown: `Supports Personal Accounts (self-registered, multi-org capable) and Enterprise-Managed Accounts (provisioned and controlled by a single organization).`,
        },
      ],
    },
    {
      id: "org-usage",
      title: "Applying & Using Organizations",
      sections: [
        {
          id: "org-apply-create",
          heading: "1. Applying for Organization Creation Permission",
          content: (
            <Space orientation="vertical" size={12} style={{ width: "100%" }}>
              <UL
                items={[
                  <>Open "My Organizations" in the left navigation of the Account Center.</>,
                  <>If you do not yet have creation permission, click "Apply to Create Organization" and fill in the proposed organization name, entity type, contact details, intended use, and supporting materials.</>,
                  <>Optional attachments: up to <IC>3</IC> files, max <IC>10MB</IC> per file, supporting <IC>PDF, PNG, JPG, WEBP, ZIP, RAR, 7Z</IC>. Attachments are stored privately and accessible only to you and authorized platform reviewers.</>,
                  <>Once approved by a platform administrator (or directly enabled by an administrator), you can create and manage your own organizations.</>,
                ]}
              />
            </Space>
          ),
          markdown: `Go to My Organizations -> Apply to Create Organization. Submit details and up to 3 attachments (<= 10MB each; PDF/PNG/JPG/WEBP/ZIP/RAR/7Z). Once approved, you can create organizations directly.`,
        },
        {
          id: "org-workspace-guide",
          heading: "2. Creating & Managing Your Workspace",
          content: (
            <Space orientation="vertical" size={12} style={{ width: "100%" }}>
              <UL
                items={[
                  <>Unique Organization Slug: Globally unique lowercase identifier used for <IC>@slug</IC>, <IC>/login?org=slug</IC>, and OIDC <IC>org_slug</IC> claims.</>,
                  <>Workspace Modules: Overview, OIDC Applications, Gateway Policies, Members & Managed Accounts, Department Tree, Custom Groups, RBAC Roles & Bindings, Audit & Access Logs, and Organization Settings.</>,
                  <>Organization Sign-In & Enterprise Email Domains: Click "Organization Sign-in" below the Login button to sign directly into an organization via Organization Slug or Enterprise Email (skipping identity selection even for multi-identity accounts). Under Organization Settings → Enterprise Email, admins can bind unique root domains and optionally block those domains from self-service platform registration.</>,
                  <>Self-Service Leave & Email Sync: Non-owner members can leave an organization anytime from "My Organizations". Updating a personal account's email automatically syncs across all joined/owned organizations; enterprise-managed account emails are immutable.</>,
                  <>Audit & Access Logs: Strictly scoped to the active organization, recording all write operations (organization settings, enterprise email domain changes, org deletion, apps, members/suspend/enable/leave & invitations, departments, custom groups, RBAC roles/bindings, and gateway policies/config) with localized action labels and readable details.</>,
                  <>Organization Deletion & 7-Day Cooling-Off: Only the Organization Owner can initiate deletion in Organization Settings via a 3-step wizard (Risk Notice → System Check requiring 0 remaining apps and 0 other members → Name/Slug confirmation). Deletion can be cancelled anytime during the 7-day cooling-off period; once elapsed, all data belonging to that organization is permanently hard-deleted without affecting other organizations or personal accounts.</>,
                ]}
              />
            </Space>
          ),
          markdown: `Workspace includes Overview, OIDC Apps, Gateway Policies, Members, Department Tree, Custom Groups, RBAC Roles, Audit & Access Logs (recording all org write operations), and Organization Settings (including 3-step pre-checked deletion with a 7-day cooling-off period).`,
        },
      ],
    },
  ];
}

export function getOrgHelpDocs(
  lang: HelpDocsLang,
  siteName: string,
): HelpDocItem[] {
  if (lang === "zh-CN") {
    return getZhCNOrgDocs(siteName);
  }
  if (lang === "zh-TW") {
    return getZhTWOrgDocs(siteName);
  }
  return getEnOrgDocs(siteName);
}
