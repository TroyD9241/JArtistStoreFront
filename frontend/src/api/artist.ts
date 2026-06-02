import apiClient from './client'
import type { Artist } from '@/types/artist'
import type { Product } from '@/types/product'
import type { ApiResponse } from '@/types/api'

export interface ArtistWithProducts extends Artist {
  products: Product[]
}

export const artistApi = {
  /**
   * Get all artists (for discovery)
   */
  getArtists: async (params?: {
    limit?: number
    offset?: number
    genre?: string
  }): Promise<ApiResponse<Artist[]>> => {
    const { data } = await apiClient.get('/store/artists', { params })
    return data
  },

  /**
   * Get artist by slug
   */
  getArtistBySlug: async (slug: string): Promise<ApiResponse<ArtistWithProducts>> => {
    const { data } = await apiClient.get(`/store/artists/${slug}`)
    return data
  },

  /**
   * Get artist's products
   */
  getArtistProducts: async (
    slug: string,
    params?: { limit?: number; offset?: number }
  ): Promise<ApiResponse<Product[]>> => {
    const { data } = await apiClient.get(`/store/artists/${slug}/products`, { params })
    return data
  },
}