//  Copyright (C) 2026 Nethesis S.r.l.
//  SPDX-License-Identifier: GPL-3.0-or-later

import type { RouteLocationRaw } from 'vue-router'
import { canReadApplications, canReadSystems } from '@/lib/permissions'

// One count per product, as the backend returns them: licenses for the systems
// and applications managed here, installed products for the legacy ones.
export interface ProductCounts {
  nethservice: number
  nethsecurity: number
  nethvoice: number
}

export type LicensedProduct = keyof ProductCounts

export const LICENSED_PRODUCTS: LicensedProduct[] = ['nethvoice', 'nethsecurity', 'nethservice']

export const LICENSED_PRODUCT_NAMES: Record<LicensedProduct, string> = {
  nethvoice: 'NethVoice',
  nethsecurity: 'NethSecurity',
  nethservice: 'NethService',
}

// The organization the counts belong to, for the links to the lists: just
// its own systems and applications, or its whole subtree.
export interface LicensesScope {
  organizationId: string
  organizationName: string
  hierarchy: boolean
}

export const getLicenseTotal = (
  product: LicensedProduct,
  products?: ProductCounts,
  legacyProducts?: ProductCounts,
) => (products?.[product] ?? 0) + (legacyProducts?.[product] ?? 0)

export const hasLicenses = (products?: ProductCounts, legacyProducts?: ProductCounts) =>
  LICENSED_PRODUCTS.some((product) => getLicenseTotal(product, products, legacyProducts) > 0)

// The list holding what the current licenses of a product count. NethService
// has none: its licenses are user domains, which no list shows.
export const getLicensesListRoute = (
  product: LicensedProduct,
  scope?: LicensesScope,
): RouteLocationRaw | undefined => {
  const scopeQuery: Record<string, string> = {}

  if (scope) {
    const prefix = scope.hierarchy ? 'parent_organization' : 'organization'
    scopeQuery[`${prefix}_id`] = scope.organizationId
    scopeQuery[`${prefix}_name`] = scope.organizationName
  }

  if (product === 'nethsecurity' && canReadSystems()) {
    return { name: 'systems', query: { ...scopeQuery, product: 'nsec' } }
  }

  if (product === 'nethvoice' && canReadApplications()) {
    return {
      name: 'applications',
      query: { ...scopeQuery, type: 'nethvoice', type_name: LICENSED_PRODUCT_NAMES.nethvoice },
    }
  }
  return undefined
}
