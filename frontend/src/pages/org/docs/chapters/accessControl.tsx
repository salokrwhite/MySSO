import { Space } from "antd";
import type { HelpDocItem } from "../../../user/help/types";
import {
  DocBullets,
  DocCallout,
  DocParagraphs,
  DocSubHeading,
  DocTable,
  mdCallout,
  mdList,
  mdTable,
  type ManualContext,
  type SimpleTableColumn,
} from "./shared";

export function buildAccessControlDoc(ctx: ManualContext): HelpDocItem {
  const { t } = ctx;

  const priorityCols: SimpleTableColumn[] = [
    {
      key: "order",
      title: t("docsManual.accessControl.priorityColOrder"),
      width: 140,
    },
    {
      key: "layer",
      title: t("docsManual.accessControl.priorityColLayer"),
      width: 230,
    },
    {
      key: "console",
      title: t("docsManual.accessControl.priorityColConsole"),
      width: 220,
    },
    {
      key: "behavior",
      title: t("docsManual.accessControl.priorityColBehavior"),
    },
  ];
  const priorityRows = [
    {
      order: t("docsManual.accessControl.priorityRow1Order"),
      layer: t("docsManual.accessControl.priorityRow1Layer"),
      console: t("docsManual.accessControl.priorityRow1Console"),
      behavior: t("docsManual.accessControl.priorityRow1Behavior"),
    },
    {
      order: t("docsManual.accessControl.priorityRow2Order"),
      layer: t("docsManual.accessControl.priorityRow2Layer"),
      console: t("docsManual.accessControl.priorityRow2Console"),
      behavior: t("docsManual.accessControl.priorityRow2Behavior"),
    },
    {
      order: t("docsManual.accessControl.priorityRow3Order"),
      layer: t("docsManual.accessControl.priorityRow3Layer"),
      console: t("docsManual.accessControl.priorityRow3Console"),
      behavior: t("docsManual.accessControl.priorityRow3Behavior"),
    },
    {
      order: t("docsManual.accessControl.priorityRow4Order"),
      layer: t("docsManual.accessControl.priorityRow4Layer"),
      console: t("docsManual.accessControl.priorityRow4Console"),
      behavior: t("docsManual.accessControl.priorityRow4Behavior"),
    },
    {
      order: t("docsManual.accessControl.priorityRow5Order"),
      layer: t("docsManual.accessControl.priorityRow5Layer"),
      console: t("docsManual.accessControl.priorityRow5Console"),
      behavior: t("docsManual.accessControl.priorityRow5Behavior"),
    },
  ];

  const policyCols: SimpleTableColumn[] = [
    {
      key: "item",
      title: t("docsManual.accessControl.policiesColItem"),
      width: 200,
    },
    {
      key: "authorize",
      title: t("docsManual.accessControl.policiesColAuthorize"),
      width: 270,
    },
    {
      key: "refresh",
      title: t("docsManual.accessControl.policiesColRefresh"),
      width: 250,
    },
    {
      key: "gateway",
      title: t("docsManual.accessControl.policiesColGateway"),
    },
  ];
  const policyRows = [
    {
      item: t("docsManual.accessControl.policiesRowMfaItem"),
      authorize: t("docsManual.accessControl.policiesRowMfaAuthorize"),
      refresh: t("docsManual.accessControl.policiesRowMfaRefresh"),
      gateway: t("docsManual.accessControl.policiesRowMfaGateway"),
    },
    {
      item: t("docsManual.accessControl.policiesRowMethodsItem"),
      authorize: t("docsManual.accessControl.policiesRowMethodsAuthorize"),
      refresh: t("docsManual.accessControl.policiesRowMethodsRefresh"),
      gateway: t("docsManual.accessControl.policiesRowMethodsGateway"),
    },
    {
      item: t("docsManual.accessControl.policiesRowIpItem"),
      authorize: t("docsManual.accessControl.policiesRowIpAuthorize"),
      refresh: t("docsManual.accessControl.policiesRowIpRefresh"),
      gateway: t("docsManual.accessControl.policiesRowIpGateway"),
    },
    {
      item: t("docsManual.accessControl.policiesRowTimeItem"),
      authorize: t("docsManual.accessControl.policiesRowTimeAuthorize"),
      refresh: t("docsManual.accessControl.policiesRowTimeRefresh"),
      gateway: t("docsManual.accessControl.policiesRowTimeGateway"),
    },
    {
      item: t("docsManual.accessControl.policiesRowManagedItem"),
      authorize: t("docsManual.accessControl.policiesRowManagedAuthorize"),
      refresh: t("docsManual.accessControl.policiesRowManagedRefresh"),
      gateway: t("docsManual.accessControl.policiesRowManagedGateway"),
    },
    {
      item: t("docsManual.accessControl.policiesRowRestrictItem"),
      authorize: t("docsManual.accessControl.policiesRowRestrictAuthorize"),
      refresh: t("docsManual.accessControl.policiesRowRestrictRefresh"),
      gateway: t("docsManual.accessControl.policiesRowRestrictGateway"),
    },
  ];

  const lifecycleCols: SimpleTableColumn[] = [
    {
      key: "status",
      title: t("docsManual.accessControl.lifecycleColStatus"),
      width: 150,
      code: true,
    },
    {
      key: "meaning",
      title: t("docsManual.accessControl.lifecycleColMeaning"),
      width: 210,
    },
    {
      key: "effect",
      title: t("docsManual.accessControl.lifecycleColEffect"),
      width: 300,
    },
    {
      key: "action",
      title: t("docsManual.accessControl.lifecycleColAction"),
    },
  ];
  const lifecycleRows = [
    {
      status: t("docsManual.accessControl.lifecycleRowPendingStatus"),
      meaning: t("docsManual.accessControl.lifecycleRowPendingMeaning"),
      effect: t("docsManual.accessControl.lifecycleRowPendingEffect"),
      action: t("docsManual.accessControl.lifecycleRowPendingAction"),
    },
    {
      status: t("docsManual.accessControl.lifecycleRowApprovedStatus"),
      meaning: t("docsManual.accessControl.lifecycleRowApprovedMeaning"),
      effect: t("docsManual.accessControl.lifecycleRowApprovedEffect"),
      action: t("docsManual.accessControl.lifecycleRowApprovedAction"),
    },
    {
      status: t("docsManual.accessControl.lifecycleRowRejectedStatus"),
      meaning: t("docsManual.accessControl.lifecycleRowRejectedMeaning"),
      effect: t("docsManual.accessControl.lifecycleRowRejectedEffect"),
      action: t("docsManual.accessControl.lifecycleRowRejectedAction"),
    },
    {
      status: t("docsManual.accessControl.lifecycleRowDisabledStatus"),
      meaning: t("docsManual.accessControl.lifecycleRowDisabledMeaning"),
      effect: t("docsManual.accessControl.lifecycleRowDisabledEffect"),
      action: t("docsManual.accessControl.lifecycleRowDisabledAction"),
    },
  ];

  const lifecycleNonRevertBullets = t(
    "docsManual.accessControl.lifecycleNonRevertBullets",
    { returnObjects: true },
  ) as string[];
  const lifecycleDelegateBullets = t(
    "docsManual.accessControl.lifecycleDelegateBullets",
    { returnObjects: true },
  ) as string[];
  const spaParagraphs = t("docsManual.accessControl.spaParagraphs", {
    returnObjects: true,
  }) as string[];
  const spaBullets = t("docsManual.accessControl.spaBullets", {
    returnObjects: true,
  }) as string[];
  const consentParagraphs = t("docsManual.accessControl.consentParagraphs", {
    returnObjects: true,
  }) as string[];
  const consentBullets = t("docsManual.accessControl.consentBullets", {
    returnObjects: true,
  }) as string[];

  return {
    id: "access-control",
    title: t("menu.docsAccessControl"),
    sections: [
      {
        id: "priority-chain",
        heading: t("docsManual.accessControl.priorityHeading"),
        content: (
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <DocParagraphs
              items={[t("docsManual.accessControl.priorityIntro")]}
            />
            <DocTable columns={priorityCols} rows={priorityRows} />
            <DocCallout
              type="info"
              title={t("docsManual.accessControl.priorityCalloutTitle")}
              description={t("docsManual.accessControl.priorityCalloutDesc")}
            />
          </Space>
        ),
        markdown: [
          t("docsManual.accessControl.priorityIntro"),
          "",
          mdTable(priorityCols, priorityRows),
          "",
          mdCallout(
            t("docsManual.accessControl.priorityCalloutTitle"),
            t("docsManual.accessControl.priorityCalloutDesc"),
          ),
        ].join("\n"),
      },
      {
        id: "org-policies",
        heading: t("docsManual.accessControl.policiesHeading"),
        content: (
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <DocParagraphs
              items={[t("docsManual.accessControl.policiesIntro")]}
            />
            <DocTable columns={policyCols} rows={policyRows} />
            <DocCallout
              type="info"
              title={t("docsManual.accessControl.policiesNoteTitle")}
              description={t("docsManual.accessControl.policiesNoteDesc")}
            />
          </Space>
        ),
        markdown: [
          t("docsManual.accessControl.policiesIntro"),
          "",
          mdTable(policyCols, policyRows),
          "",
          mdCallout(
            t("docsManual.accessControl.policiesNoteTitle"),
            t("docsManual.accessControl.policiesNoteDesc"),
          ),
        ].join("\n"),
      },
      {
        id: "review-lifecycle",
        heading: t("docsManual.accessControl.lifecycleHeading"),
        content: (
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <DocParagraphs
              items={[t("docsManual.accessControl.lifecycleIntro")]}
            />
            <DocTable columns={lifecycleCols} rows={lifecycleRows} />
            <DocCallout
              type="warning"
              title={t("docsManual.accessControl.lifecycleWarningTitle")}
              description={t("docsManual.accessControl.lifecycleWarningDesc")}
            />
            <DocSubHeading>
              {t("docsManual.accessControl.lifecycleNonRevertSubHeading")}
            </DocSubHeading>
            <DocBullets items={lifecycleNonRevertBullets} />
            <DocSubHeading>
              {t("docsManual.accessControl.lifecycleDelegateSubHeading")}
            </DocSubHeading>
            <DocBullets items={lifecycleDelegateBullets} />
            <DocCallout
              type="info"
              title={t("docsManual.accessControl.lifecycleAuditTitle")}
              description={t("docsManual.accessControl.lifecycleAuditDesc")}
            />
          </Space>
        ),
        markdown: [
          t("docsManual.accessControl.lifecycleIntro"),
          "",
          mdTable(lifecycleCols, lifecycleRows),
          "",
          mdCallout(
            t("docsManual.accessControl.lifecycleWarningTitle"),
            t("docsManual.accessControl.lifecycleWarningDesc"),
          ),
          "",
          `### ${t("docsManual.accessControl.lifecycleNonRevertSubHeading")}`,
          "",
          mdList(lifecycleNonRevertBullets),
          "",
          `### ${t("docsManual.accessControl.lifecycleDelegateSubHeading")}`,
          "",
          mdList(lifecycleDelegateBullets),
          "",
          mdCallout(
            t("docsManual.accessControl.lifecycleAuditTitle"),
            t("docsManual.accessControl.lifecycleAuditDesc"),
          ),
        ].join("\n"),
      },
      {
        id: "spa-cors-ux",
        heading: t("docsManual.accessControl.spaCorsHeading"),
        content: (
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <DocSubHeading>
              {t("docsManual.accessControl.spaSubHeading")}
            </DocSubHeading>
            <DocParagraphs items={spaParagraphs} />
            <DocBullets items={spaBullets} />
            <DocSubHeading>
              {t("docsManual.accessControl.consentSubHeading")}
            </DocSubHeading>
            <DocParagraphs items={consentParagraphs} />
            <DocBullets items={consentBullets} />
          </Space>
        ),
        markdown: [
          `### ${t("docsManual.accessControl.spaSubHeading")}`,
          "",
          ...spaParagraphs,
          "",
          mdList(spaBullets),
          "",
          `### ${t("docsManual.accessControl.consentSubHeading")}`,
          "",
          ...consentParagraphs,
          "",
          mdList(consentBullets),
        ].join("\n"),
      },
    ],
  };
}
