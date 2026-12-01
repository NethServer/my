//  Copyright (C) 2026 Nethesis S.r.l.
//  SPDX-License-Identifier: GPL-3.0-or-later

import axios from 'axios'
import type { ProductCounts } from '@/lib/licenses'
import { API_URL } from '../config'
import { useLoginStore } from '@/stores/login'
import type { Distributor } from './distributors'

interface DistributorDetailResponse {
  code: number
  message: string
  data: Distributor
}

export interface DistributorStats {
  users_count: number
  systems_count: number
  resellers_count: number
  customers_count: number
  applications_count: number
  applications_hierarchy_count: number
  systems_hierarchy_count: number
  legacy_systems_hierarchy_count: number
  legacy_products_hierarchy: ProductCounts
  products_hierarchy: ProductCounts
}

interface DistributorStatsResponse {
  code: number
  message: string
  data: DistributorStats
}

export const getDistributorDetail = (distributorId: string) => {
  const loginStore = useLoginStore()

  return axios
    .get<DistributorDetailResponse>(`${API_URL}/distributors/${distributorId}`, {
      headers: { Authorization: `Bearer ${loginStore.jwtToken}` },
    })
    .then((res) => res.data.data)
}

export const getDistributorStats = (distributorId: string) => {
  const loginStore = useLoginStore()

  return axios
    .get<DistributorStatsResponse>(`${API_URL}/distributors/${distributorId}/stats`, {
      headers: { Authorization: `Bearer ${loginStore.jwtToken}` },
    })
    .then((res) => res.data.data)
}
