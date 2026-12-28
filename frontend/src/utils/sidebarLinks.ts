import { getters, state } from "@/store/index.ts";
import type { SidebarLink } from "@/store/types.ts";
import { baseSidebarCategory, isRootOnlySidebarCategory, isSourceSidebarCategory } from "@/utils/sidebarCategory.ts";
import { getObjectProperty } from "@/utils/object.js";
import { availableTools, hasToolAccess, toolIdFromPath } from "@/utils/toolAccess.js";

/** What /api/settings/sources says about one source */
export interface SourceUsage {
  name?: string;
  status?: string;
  complexity?: number;
  used?: number;
  usedAlt?: number;
  usedAltRoot?: number;
  total?: number;
  totalRoot?: number;
  usageScopeMismatch?: boolean;
  scopeQuota?: { limitBytes?: number; usedBytes?: number; reservedBytes?: number };
}

export interface UsageBar {
  /** Filled part of the bar */
  value: number;
  /** Lighter part behind it */
  background: number;
  /** The amount written below the bar */
  used: number;
  max: number;
  status: "indexing" | "conflict" | "default";
}

export function sourceInfoOf(sourceName?: string): SourceUsage | undefined {
  if (!sourceName) return undefined;
  return getObjectProperty(state.sources.info, sourceName) as SourceUsage | undefined;
}

/** One link for every source the user can access */
function defaultLinks(): SidebarLink[] {
  const scopes = ((state.user?.scopes ?? []) as { name?: string }[]).map((scope) => scope?.name).filter(Boolean);
  return Object.keys(state.sources.info ?? {})
    .filter((name) => scopes.length === 0 || scopes.includes(name))
    .map((name) => ({ name, category: "source", target: "/", icon: "", sourceName: name }));
}

/** The links of the open share, the ones the user chose, or all sources */
export function displayedSidebarLinks(): SidebarLink[] {
  const shareLinks = state.shareInfo?.sidebarLinks;
  if (getters.isShare() && shareLinks?.length) return shareLinks;
  const userLinks = state.user?.sidebarLinks as SidebarLink[] | undefined;
  return userLinks?.length ? userLinks : defaultLinks();
}

export function isLinkAccessible(link: SidebarLink): boolean {
  if (isSourceSidebarCategory(link.category)) return sourceInfoOf(link.sourceName) !== undefined;
  if (link.category !== "tool") return true;
  const path = String(link.target || "").split(/[?#]/)[0];
  if (path === "/tools") return availableTools().length > 0;
  const toolId = toolIdFromPath(path);
  return toolId ? hasToolAccess(toolId) : false;
}

/** The numbers of the usage bar, or null when the link has none to show */
export function sourceUsage(link: SidebarLink): UsageBar | null {
  const base = baseSidebarCategory(link.category);
  const info = sourceInfoOf(link.sourceName);
  if (!isSourceSidebarCategory(base) || base === "source-minimal" || !info || !state.sources.hasSourceInfo) return null;

  const indexed = info.used || 0;
  const quota = info.scopeQuota;
  const hasQuota = (quota?.limitBytes ?? 0) > 0;
  if (!hasQuota && indexed <= 0 && (info.usedAlt || 0) <= 0) return null;

  const rootOnly = isRootOnlySidebarCategory(link.category);
  const disk = (rootOnly ? info.usedAltRoot : info.usedAlt) || 0;
  const total = (rootOnly && info.totalRoot) || info.total || 1;
  const isHybrid = base === "source-hybrid" || base === "source-hybrid-2";

  let status: UsageBar["status"] = "default";
  if (info.status === "indexing" && info.complexity === 0) status = "indexing";
  else if (base !== "source-alt" && ((info.usageScopeMismatch && !rootOnly) || indexed > total)) status = "conflict";

  if (isHybrid) {
    return { value: indexed, background: disk, used: base === "source-hybrid-2" ? disk : indexed, max: total, status };
  }
  if (hasQuota) {
    const used = quota?.usedBytes || 0;
    return { value: used, background: quota?.reservedBytes || 0, used, max: quota?.limitBytes || 1, status };
  }
  const used = base === "source-alt" ? disk : indexed;
  return { value: used, background: 0, used, max: total, status };
}
