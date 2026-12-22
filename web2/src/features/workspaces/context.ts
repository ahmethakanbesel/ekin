import { getContext, setContext } from "svelte"

import type { Role, Workspace } from "@/api/client"

const KEY = Symbol("workspace")

/**
 * What a role allows beyond reading. edit: pipelines, runs and job
 * cancellation. manage: also workspace settings, members and invitations.
 * The server enforces the same rules; this only decides what to offer.
 */
export type Permission = "edit" | "manage"
const rank: Record<Role, number> = { viewer: 0, editor: 1, owner: 2 }
const needed: Record<Permission, number> = { edit: 1, manage: 2 }
export const can = (role: Role, permission: Permission) => rank[role] >= needed[permission]

export interface WorkspaceScope {
  readonly ws: Workspace
  readonly id: string
  /** The address of a page in this workspace: href("jobs") → /w/…/jobs. */
  href(page: string): string
  readonly canEdit: boolean
  readonly canManage: boolean
}
export function provideWorkspace(current: () => Workspace) {
  setContext<WorkspaceScope>(KEY, {
    get ws() { return current() },
    get id() { return current().id },
    href: (page) => `/w/${encodeURIComponent(current().id)}/${page}`,
    get canEdit() { return can(current().role, "edit") },
    get canManage() { return can(current().role, "manage") },
  })
}
/** The workspace selected in the URL. Only valid under /w/:ws. */
export const useWorkspace = () => getContext<WorkspaceScope>(KEY)
