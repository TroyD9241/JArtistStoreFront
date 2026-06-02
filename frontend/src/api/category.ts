import type { Category, Genre } from '@/types/product'
import type { ApiResponse } from '@/types/api'

// Re-export for convenience
export { Category, Genre } from '@/types/product'

import apiClient from './client'

export const categoryApi = {
  /**
   * Get all categories
   */
  getCategories: async (): Promise<ApiResponse<Category[]>> => {
    const { data } = await apiClient.get('/categories')
    return data
  },

  /**
   * Get category by slug
   */
  getCategoryBySlug: async (slug: string): Promise<ApiResponse<Category>> => {
    const { data } = await apiClient.get(`/categories/${slug}`)
    return data
  },
}

export const genreApi = {
  /**
   * Get genre tree
   */
  getGenreTree: async (): Promise<ApiResponse<Genre[]>> => {
    const { data } = await apiClient.get('/genres')
    return data
  },

  /**
   * Get genre by slug
   */
  getGenreBySlug: async (slug: string): Promise<ApiResponse<Genre>> => {
    const { data } = await apiClient.get(`/genres/${slug}`)
    return data
  },

  /**
   * Get artists by genre
   */
  getArtistsByGenre: async (slug: string): Promise<ApiResponse<Genre>> => {
    const { data } = await apiClient.get(`/genres/${slug}/artists`)
    return data
  },
}