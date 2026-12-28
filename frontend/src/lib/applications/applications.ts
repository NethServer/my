//  Copyright (C) 2026 Nethesis S.r.l.
//  SPDX-License-Identifier: GPL-3.0-or-later

import axios from 'axios'
import { API_URL } from '../config'
import { useLoginStore } from '@/stores/login'
import * as v from 'valibot'
import { type Pagination } from '../common'
import { OrganizationSchema } from '../organizations/organizations'
import { savePreference } from '@nethesis/vue-components'

export const APPLICATIONS_KEY = 'applications'
export const APPLICATIONS_TOTAL_KEY = 'applicationsTotal'
export const APPLICATIONS_TABLE_ID = 'applicationsTable'
export const SHOW_UNASSIGNED_APPS_NOTIFICATION = 'showUnassignedAppsNotification'

const applicationLogos = import.meta.glob('../../assets/application_logos/*.svg', {
  eager: true,
  import: 'default',
}) as Record<string, string>

// Customer an unassigned application is probably meant for, inferred by the
// backend from its hostnames, label or user domain (include_suggestions=true)
export const SuggestedOrganizationSchema = v.object({
  logto_id: v.string(),
  name: v.string(),
  type: v.string(),
  source: v.string(),
  matched: v.string(),
})

export const ApplicationSchema = v.object({
  id: v.string(),
  module_id: v.string(),
  instance_of: v.string(),
  name: v.string(),
  display_name: v.string(),
  version: v.string(),
  // image the module runs, e.g. ghcr.io/nethesis/nethvoice
  source: v.nullish(v.string()),
  certification: v.optional(
    v.picklist(['certified', 'unofficial_image', 'unofficial_repository', 'other']),
  ),
  // NethServer 8 certification level, 0 to 5; 0 when unknown
  certification_level: v.optional(v.number()),
  status: v.string(),
  node_id: v.number(),
  node_label: v.optional(v.string()),
  url: v.optional(v.string()),
  notes: v.optional(v.string()),
  rebranding_enabled: v.optional(v.boolean()),
  has_errors: v.boolean(),
  inventory_data: v.record(v.string(), v.any()),
  system: v.object({
    id: v.string(),
    name: v.string(),
  }),
  system_restricted: v.optional(v.boolean()),
  organization: v.optional(OrganizationSchema),
  suggested_organization: v.optional(SuggestedOrganizationSchema),
  created_at: v.string(),
  last_inventory_at: v.string(),
})

export type Application = v.InferOutput<typeof ApplicationSchema>

// FQDNs the module publishes, as reported by the NS8 inventory
// (inventory_data.fqdns). Empty when the module has no HTTP route.
export function getFqdns(application: Pick<Application, 'inventory_data'>): string[] {
  const fqdns = application.inventory_data?.fqdns
  return Array.isArray(fqdns)
    ? fqdns.filter((fqdn): fqdn is string => typeof fqdn === 'string' && fqdn !== '')
    : []
}

export function isCertified(application: Pick<Application, 'certification'>): boolean {
  return getCertificationIssue(application) === undefined
}

// Why an application is not certified, as classified by the backend; undefined
// for certified ones.
export function getCertificationIssue(
  application: Pick<Application, 'certification'>,
): CertificationIssue | undefined {
  return application.certification && application.certification !== 'certified'
    ? application.certification
    : undefined
}

// NethServer 8 certification level of the application, 0 to 5: 0 when unknown
export function getCertificationLevel(
  application: Pick<Application, 'certification_level'>,
): number {
  const level = application.certification_level ?? 0
  return Number.isInteger(level) && level >= 0 && level <= 5 ? level : 0
}

// Whether the NS8 inventory reports a newer version of the module
// (inventory_data.update_available). False when it was never reported.
export function isUpdateAvailable(application: Pick<Application, 'inventory_data'>): boolean {
  return application.inventory_data?.update_available === true
}

interface ApplicationsResponse {
  code: number
  message: string
  data: {
    applications: Application[]
    pagination: Pagination
  }
}

interface ApplicationsTotalResponse {
  code: number
  message: string
  data: {
    total: number
    unassigned: number
    assigned: number
    with_errors: number
    by_type: {
      mail: number
      webtop: number
      nethvoice: number
      nextcloud: number
    }
    by_status: {
      assigned: number
      unassigned: number
    }
  }
}

// Certifications the list can be filtered on, combined freely. certified: level
// 4 or 5; uncertified: every other application, level 0 to 3, our products on
// another image or repository included. None or both selected means every
// application.
export type ApplicationCertification = 'certified' | 'uncertified'

export const DEFAULT_CERTIFICATIONS: ApplicationCertification[] = ['certified']

// other: any application that is neither certified nor one of our products;
// its NethServer 8 level tells who certified it
export type CertificationIssue = 'unofficial_image' | 'unofficial_repository' | 'other'

// Whether the application is bound to a user domain. None or both selected,
// the default, means every application.
export type ApplicationUserDomain = 'bound' | 'unbound'

export const DEFAULT_USER_DOMAINS: ApplicationUserDomain[] = []

export const isApplicationCertification = (value: unknown): value is ApplicationCertification =>
  value === 'certified' || value === 'uncertified'

export const isDefaultCertifications = (certifications: ApplicationCertification[]) =>
  certifications.length === 1 && certifications[0] === 'certified'

// no certification filter: none or both selected show every level
export const isEveryCertification = (certifications: ApplicationCertification[]) =>
  certifications.length !== 1

// Query-string values of the certification filter: nothing for the default,
// which the server applies, and `all` when no certification is selected.
export const getCertificationParams = (certifications: ApplicationCertification[]) => {
  if (isDefaultCertifications(certifications)) {
    return []
  }
  return certifications.length ? certifications : ['all']
}

export const isApplicationUserDomain = (value: unknown): value is ApplicationUserDomain =>
  value === 'bound' || value === 'unbound'

// no user domain filter: none or both selected
export const isDefaultUserDomains = (userDomains: ApplicationUserDomain[]) =>
  userDomains.length !== 1

export const getQueryStringParams = (
  pageNum: number,
  pageSize: number,
  textFilter: string | null,
  typeFilter: string[],
  versionFilter: string[],
  systemFilter: string[],
  organizationFilter: string[],
  sortBy: string | null,
  sortDescending: boolean,
  parentOrganizationFilter: string[] = [],
  certifications: ApplicationCertification[] = DEFAULT_CERTIFICATIONS,
  userDomains: ApplicationUserDomain[] = [],
) => {
  const searchParams = new URLSearchParams({
    // the list shows who an unassigned application is probably meant for
    include_suggestions: 'true',
    page: pageNum.toString(),
    page_size: pageSize.toString(),
    sort_by: sortBy || '',
    sort_direction: sortDescending ? 'desc' : 'asc',
  })
  appendFilterParams(
    searchParams,
    textFilter,
    typeFilter,
    versionFilter,
    systemFilter,
    organizationFilter,
    parentOrganizationFilter,
    certifications,
    userDomains,
  )
  return searchParams.toString()
}

// the export takes the same filters as the list, so the file carries exactly
// the rows shown on screen
export const getQueryStringParamsForExport = (
  format: 'csv' | 'pdf',
  textFilter: string,
  typeFilter: string[],
  versionFilter: string[],
  systemFilter: string[],
  organizationFilter: string[],
  sortBy: string,
  sortDescending: boolean,
  parentOrganizationFilter: string[] = [],
  certifications: ApplicationCertification[] = DEFAULT_CERTIFICATIONS,
  userDomains: ApplicationUserDomain[] = [],
) => {
  const searchParams = new URLSearchParams({
    format,
    sort_by: sortBy,
    sort_direction: sortDescending ? 'desc' : 'asc',
  })
  appendFilterParams(
    searchParams,
    textFilter,
    typeFilter,
    versionFilter,
    systemFilter,
    organizationFilter,
    parentOrganizationFilter,
    certifications,
    userDomains,
  )
  return searchParams.toString()
}

const appendFilterParams = (
  searchParams: URLSearchParams,
  textFilter: string | null,
  typeFilter: string[],
  versionFilter: string[],
  systemFilter: string[],
  organizationFilter: string[],
  parentOrganizationFilter: string[],
  certifications: ApplicationCertification[],
  userDomains: ApplicationUserDomain[],
) => {
  if (textFilter?.trim()) {
    searchParams.append('search', textFilter)
  }

  typeFilter.forEach((product) => {
    searchParams.append('type', product)
  })

  versionFilter.forEach((version) => {
    searchParams.append('version', version)
  })

  systemFilter.forEach((systemId) => {
    searchParams.append('system_id', systemId)
  })

  organizationFilter.forEach((orgId) => {
    searchParams.append('organization_id', orgId)
  })

  // "Managed by": the applications whose company (or, unassigned, their
  // system's company) sits anywhere in the subtree of these organizations
  parentOrganizationFilter.forEach((orgId) => {
    searchParams.append('parent_organization_id', orgId)
  })

  getCertificationParams(certifications).forEach((certification) => {
    searchParams.append('certification', certification)
  })

  // none or both selected: no filter
  if (userDomains.length === 1) {
    searchParams.append('user_domain', userDomains[0])
  }
}

export const getDisplayName = (app: Application) => {
  if (app.display_name) {
    return `${app.display_name} (${app.module_id})`
  } else {
    return app.module_id
  }
}

export const getApplicationLogo = (appId: string) => {
  return (
    applicationLogos[`../../assets/application_logos/${appId}.svg`] ??
    new URL(`../../assets/system_logos/nethserver.svg`, import.meta.url).href
  )
}

export const saveShowUnassignedAppsNotificationToStorage = (show: boolean) => {
  const loginStore = useLoginStore()
  const username = loginStore.userInfo?.email

  if (username) {
    savePreference(SHOW_UNASSIGNED_APPS_NOTIFICATION, show, username)
  }
}

export const getApplications = (
  pageNum: number,
  pageSize: number,
  textFilter: string,
  typeFilter: string[],
  versionFilter: string[],
  systemFilter: string[],
  organizationFilter: string[],
  sortBy: string,
  sortDescending: boolean,
  parentOrganizationFilter: string[] = [],
  certifications: ApplicationCertification[] = DEFAULT_CERTIFICATIONS,
  userDomains: ApplicationUserDomain[] = [],
) => {
  const loginStore = useLoginStore()
  const params = getQueryStringParams(
    pageNum,
    pageSize,
    textFilter,
    typeFilter,
    versionFilter,
    systemFilter,
    organizationFilter,
    sortBy,
    sortDescending,
    parentOrganizationFilter,
    certifications,
    userDomains,
  )

  return axios
    .get<ApplicationsResponse>(`${API_URL}/applications?${params}`, {
      headers: { Authorization: `Bearer ${loginStore.jwtToken}` },
    })
    .then((res) => res.data.data)
}

export const getExport = (
  format: 'csv' | 'pdf',
  textFilter: string,
  typeFilter: string[],
  versionFilter: string[],
  systemFilter: string[],
  organizationFilter: string[],
  sortBy: string,
  sortDescending: boolean,
  parentOrganizationFilter: string[] = [],
  certifications: ApplicationCertification[] = DEFAULT_CERTIFICATIONS,
  userDomains: ApplicationUserDomain[] = [],
) => {
  const loginStore = useLoginStore()
  const params = getQueryStringParamsForExport(
    format,
    textFilter,
    typeFilter,
    versionFilter,
    systemFilter,
    organizationFilter,
    sortBy,
    sortDescending,
    parentOrganizationFilter,
    certifications,
    userDomains,
  )

  return axios
    .get<Blob>(`${API_URL}/applications/export?${params}`, {
      headers: { Authorization: `Bearer ${loginStore.jwtToken}` },
      // binary body: reading it as text would corrupt the PDF
      responseType: 'blob',
    })
    .then((res) => res.data)
}

export const assignOrganization = (organizationId: string, applicationId: string) => {
  const loginStore = useLoginStore()

  return axios.patch<Application>(
    `${API_URL}/applications/${applicationId}/assign`,
    { organization_id: organizationId },
    {
      headers: { Authorization: `Bearer ${loginStore.jwtToken}` },
    },
  )
}

export const putApplication = (application: Application) => {
  const loginStore = useLoginStore()

  return axios.put<Application>(`${API_URL}/applications/${application.id}`, application, {
    headers: { Authorization: `Bearer ${loginStore.jwtToken}` },
  })
}

export const getApplicationsTotal = () => {
  const loginStore = useLoginStore()

  return axios
    .get<ApplicationsTotalResponse>(`${API_URL}/applications/totals`, {
      headers: { Authorization: `Bearer ${loginStore.jwtToken}` },
    })
    .then((res) => res.data.data)
}
