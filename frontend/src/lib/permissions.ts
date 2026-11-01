//  Copyright (C) 2026 Nethesis S.r.l.
//  SPDX-License-Identifier: GPL-3.0-or-later

import { useLoginStore } from '@/stores/login'

const READ_DISTRIBUTORS = 'read:distributors'
const MANAGE_DISTRIBUTORS = 'manage:distributors'
const READ_RESELLERS = 'read:resellers'
const MANAGE_RESELLERS = 'manage:resellers'
const READ_CUSTOMERS = 'read:customers'
const MANAGE_CUSTOMERS = 'manage:customers'
const READ_USERS = 'read:users'
const MANAGE_USERS = 'manage:users'
const IMPERSONATE_USERS = 'impersonate:users'
const READ_SYSTEMS = 'read:systems'
const MANAGE_SYSTEMS = 'manage:systems'
const READ_APPLICATIONS = 'read:applications'
const MANAGE_APPLICATIONS = 'manage:applications'
const DESTROY_DISTRIBUTORS = 'destroy:distributors'
const DESTROY_RESELLERS = 'destroy:resellers'
const DESTROY_CUSTOMERS = 'destroy:customers'
const DESTROY_USERS = 'destroy:users'
const DESTROY_SYSTEMS = 'destroy:systems'
const READ_ALERTS = 'read:alerts'
const MANAGE_ALERTS = 'manage:alerts'
// The add-on permissions are still spelled "entitlements" on the wire
const READ_ADDONS = 'read:entitlements'
const MANAGE_ADDONS = 'manage:entitlements'
const READ_REBRANDING = 'read:rebranding'
const MANAGE_REBRANDING = 'manage:rebranding'

// "Owner-level authority": any user of the Owner organization (Owner or Staff
// role). Not a permission — it is the threshold above the manage:* scopes
// every distributor already holds. Named once because several unrelated gates
// happen to sit at it; each keeps its own function so it can move alone.
const hasOwnerLevelAuthority = () => {
  const loginStore = useLoginStore()
  return loginStore.isOwner
}

// Administrative surface (catalog, manual grants, fleet view): Owner
// organization only — matches the backend isEntitlementAdmin gate.
export const isEntitlementAdmin = () => hasOwnerLevelAuthority()

// Soft-deleted objects, with their Restore and Destroy actions, are shown to
// the Owner organization only: for everyone else, Delete is final
export const canSeeDeletedObjects = () => hasOwnerLevelAuthority()

const CONNECT_SYSTEMS = 'connect:systems'

export const canReadDistributors = () => {
  const loginStore = useLoginStore()
  return loginStore.permissions.includes(READ_DISTRIBUTORS)
}

export const canManageDistributors = () => {
  const loginStore = useLoginStore()
  return loginStore.permissions.includes(MANAGE_DISTRIBUTORS)
}

export const canReadResellers = () => {
  const loginStore = useLoginStore()
  return loginStore.permissions.includes(READ_RESELLERS)
}

export const canManageResellers = () => {
  const loginStore = useLoginStore()
  return loginStore.permissions.includes(MANAGE_RESELLERS)
}

export const canReadCustomers = () => {
  const loginStore = useLoginStore()
  return loginStore.permissions.includes(READ_CUSTOMERS)
}

export const canManageCustomers = () => {
  const loginStore = useLoginStore()
  return loginStore.permissions.includes(MANAGE_CUSTOMERS)
}

// Changing a customer's manager is a decision above the reseller level: the
// Owner organization and distributors only, matching the backend transfer gate.
export const canTransferCustomers = () => {
  const loginStore = useLoginStore()
  return (
    canManageCustomers() &&
    (hasOwnerLevelAuthority() || loginStore.userInfo?.org_role?.toLowerCase() === 'distributor')
  )
}

export const canReadUsers = () => {
  const loginStore = useLoginStore()
  return loginStore.permissions.includes(READ_USERS)
}

export const canManageUsers = () => {
  const loginStore = useLoginStore()
  return loginStore.permissions.includes(MANAGE_USERS)
}

export const canImpersonateUsers = () => {
  const loginStore = useLoginStore()
  return loginStore.permissions.includes(IMPERSONATE_USERS)
}

export const canReadSystems = () => {
  const loginStore = useLoginStore()
  return loginStore.permissions.includes(READ_SYSTEMS)
}

export const canManageSystems = () => {
  const loginStore = useLoginStore()
  return loginStore.permissions.includes(MANAGE_SYSTEMS)
}

export const canReadApplications = () => {
  const loginStore = useLoginStore()
  return loginStore.permissions.includes(READ_APPLICATIONS)
}

export const canManageApplications = () => {
  const loginStore = useLoginStore()
  return loginStore.permissions.includes(MANAGE_APPLICATIONS)
}

export const canDestroyDistributors = () => {
  const loginStore = useLoginStore()
  return loginStore.permissions.includes(DESTROY_DISTRIBUTORS)
}

export const canDestroyResellers = () => {
  const loginStore = useLoginStore()
  return loginStore.permissions.includes(DESTROY_RESELLERS)
}

export const canDestroyCustomers = () => {
  const loginStore = useLoginStore()
  return loginStore.permissions.includes(DESTROY_CUSTOMERS)
}

export const canDestroyUsers = () => {
  const loginStore = useLoginStore()
  return loginStore.permissions.includes(DESTROY_USERS)
}

export const canDestroySystems = () => {
  const loginStore = useLoginStore()
  return loginStore.permissions.includes(DESTROY_SYSTEMS)
}

export const canManageAlerts = () => {
  const loginStore = useLoginStore()
  return loginStore.permissions.includes(MANAGE_ALERTS)
}

export const canReadAlerts = () => {
  const loginStore = useLoginStore()
  return loginStore.permissions.includes(READ_ALERTS)
}

// Moving an organization between hierarchy levels takes it out of the scope of
// the company that manages it, so it answers to owner-level authority rather
// than to a manage:* permission every distributor holds. Coarse pre-filter for
// the button: the backend gate on PATCH /resellers/:id/promote enforces the
// same Owner-organization threshold.
export const canPromoteOrganizations = () => hasOwnerLevelAuthority()

// Moving a reseller under another distributor reshapes the distributor level:
// the Owner organization only, matching the backend transfer gate.
export const canTransferResellers = () => canManageResellers() && hasOwnerLevelAuthority()

export const canReadAddons = () => {
  const loginStore = useLoginStore()
  return loginStore.permissions.includes(READ_ADDONS)
}

export const canManageAddons = () => {
  const loginStore = useLoginStore()
  return loginStore.permissions.includes(MANAGE_ADDONS)
}

// The add-on catalog is a licensing back-office duty, not something every
// distributor takes part in: Owner organization only. Mirrors
// the backend isEntitlementAdmin gate on the catalog write endpoints.
export const isAddonAdmin = () => hasOwnerLevelAuthority()

// Buying an add-on on NethShop is what a distributor, reseller or customer
// does; owner-level users grant it outright instead, so offering them the shop
// on top would be a second way to do a thing they already did better.
export const canBuyAddons = () => canManageAddons() && !isAddonAdmin()

export const canReadRebranding = () => {
  const loginStore = useLoginStore()
  return loginStore.permissions.includes(READ_REBRANDING)
}

export const canManageRebranding = () => {
  const loginStore = useLoginStore()
  return loginStore.permissions.includes(MANAGE_REBRANDING)
}

// Deciding which companies may rebrand is an administrative duty, not something
// every distributor takes part in: owner organization or Super Admin, the same
// population the add-on catalog answers to. This answers "which page do I get",
// and the fleet list behind it needs read:rebranding alone, so a read-only
// owner-org role still belongs here rather than on the per-company page, which
// has nothing to show it — the owner organization can never rebrand itself.
export const isRebrandingAdmin = () => hasOwnerLevelAuthority()

// Enabling or removing a company is what the read-only roles cannot do: the
// routes sit behind manage:rebranding, so offering the action would be offering
// a button the API refuses.
export const canManageRebrandingOrganizations = () => isRebrandingAdmin() && canManageRebranding()

// Whether the organization detail page of the given company is reachable for
// the current user. The three detail routes sit behind read:distributors /
// read:resellers / read:customers, which org roles only carry for downstream
// levels. The caller's own company is the exception: the API answers the self
// GET (RequireResourcePermissionOrSelf), so it is reachable whatever the level.
// Pass the company's Logto id to let that exception apply.
export const canReadOrganizationDetail = (organizationType: string, logtoId?: string) => {
  const loginStore = useLoginStore()
  if (logtoId && logtoId === loginStore.userInfo?.organization_id) {
    // the Owner organization has no detail page, own or not
    return organizationType.toLowerCase() !== 'owner'
  }

  switch (organizationType.toLowerCase()) {
    case 'distributor':
      return canReadDistributors()
    case 'reseller':
      return canReadResellers()
    case 'customer':
      return canReadCustomers()
    default:
      return false
  }
}

// Remote support is Nethesis staff only: the backend also requires the Owner
// organization on top of connect:systems
export const canConnectSystems = () => {
  const loginStore = useLoginStore()
  return loginStore.isOwner && loginStore.permissions.includes(CONNECT_SYSTEMS)
}
