import type { Order } from '@/types/order'
import type { ApiResponse, PaginatedResponse } from '@/types/api'

import apiClient from './client'

export const orderApi = {
  /**
   * Get orders for current user
   */
  getOrders: async (params?: {
    limit?: number
    offset?: number
  }): Promise<PaginatedResponse<Order[]>> => {
    const { data } = await apiClient.get('/orders', { params })
    return data
  },

  /**
   * Get order by ID
   */
  getOrderById: async (id: string): Promise<ApiResponse<Order>> => {
    const { data } = await apiClient.get(`/orders/${id}`)
    return data
  },
}