import type { CartItem, Order } from '@/types/order'
import type { ApiResponse } from '@/types/api'

import apiClient from './client'

export const cartApi = {
  /**
   * Get current cart
   */
  getCart: async (): Promise<ApiResponse<CartItem[]>> => {
    const { data } = await apiClient.get('/cart')
    return data
  },

  /**
   * Add item to cart
   */
  addToCart: async (productId: string, quantity: number): Promise<ApiResponse<CartItem>> => {
    const { data } = await apiClient.post('/cart/items', { productId, quantity })
    return data
  },

  /**
   * Update cart item quantity
   */
  updateCartItem: async (
    itemId: string,
    quantity: number
  ): Promise<ApiResponse<CartItem>> => {
    const { data } = await apiClient.put(`/cart/items/${itemId}`, { quantity })
    return data
  },

  /**
   * Remove item from cart
   */
  removeFromCart: async (itemId: string): Promise<void> => {
    await apiClient.delete(`/cart/items/${itemId}`)
  },

  /**
   * Create checkout session
   */
  createCheckoutSession: async (): Promise<ApiResponse<{ sessionId: string; url: string }>> => {
    const { data } = await apiClient.post('/checkout/session')
    return data
  },
}