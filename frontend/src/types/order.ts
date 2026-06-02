import { Product } from './product'

export interface Order {
  id: string
  orderNumber: string
  customerId?: string
  customerEmail: string
  status: OrderStatus
  subtotalCents: number
  shippingCents: number
  taxCents: number
  totalCents: number
  currency: string
  shippingAddress: ShippingAddress
  stripePaymentIntent?: string
  stripeSessionId?: string
  podOrderId?: string
  podTrackingNumber?: string
  podTrackingUrl?: string
  refundAmountCents: number
  refundedAt?: string
  createdAt: string
  updatedAt: string
  items?: OrderItem[]
}

export type OrderStatus =
  | 'pending'
  | 'paid'
  | 'processing'
  | 'shipped'
  | 'delivered'
  | 'cancelled'
  | 'failed'

export interface OrderItem {
  id: string
  orderId: string
  productId: string
  artistId: string
  quantity: number
  unitPriceCents: number
  podItemId?: string
  product?: Product
}

export interface ShippingAddress {
  name: string
  line1: string
  line2?: string
  city: string
  state: string
  postalCode: string
  country: string
}

export interface CartItem {
  id: string
  product: Product
  quantity: number
  unitPriceCents: number
}