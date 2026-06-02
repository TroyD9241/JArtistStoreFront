import apiClient from './client'
import type { Product } from '@/types/product'
import type { ApiResponse, PaginatedResponse } from '@/types/api'

export const productApi = {
  /**
   * Get product by ID
   */
  getProductById: async (id: string): Promise<ApiResponse<Product>> => {
    const { data } = await apiClient.get(`/products/${id}`)
    return data
  },

  /**
   * Get products by category
   */
  getProductsByCategory: async (
    categorySlug: string,
    params?: { limit?: number; offset?: number }
  ): Promise<PaginatedResponse<Product[]>> => {
    const { data } = await apiClient.get(`/categories/${categorySlug}/products`, { params })
    return data
  },

  /**
   * Search products
   */
  searchProducts: async (query: string): Promise<ApiResponse<Product[]>> => {
    const { data } = await apiClient.get('/products/search', { params: { q: query } })
    return data
  },
}