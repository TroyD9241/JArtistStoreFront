export interface Product {
  id: string
  artistId: string
  categoryId: string
  name: string
  description?: string
  priceCents: number
  images: ProductImage[]
  sizeChart?: SizeChart
  fulfillmentType: 'pod' | 'small_batch' | 'artist_inventory'
  podProductId?: string
  podVariantId?: string
  inventoryCount: number
  lowStockThreshold: number
  status: 'draft' | 'active' | 'archived'
  publishAt?: string
  createdAt: string
  updatedAt: string
}

export interface ProductImage {
  url: string
  alt?: string
}

export interface SizeChart {
  sizes: string[]
}

export interface Category {
  id: string
  name: string
  slug: string
  description?: string
  sortOrder: number
}

export interface Genre {
  id: string
  parentId?: string
  name: string
  slug: string
  description?: string
  sortOrder: number
  children?: Genre[]
}