import { useQuery } from '@tanstack/react-query'
import { artistApi } from '@/api/artist'

export function useArtist(slug: string) {
  return useQuery({
    queryKey: ['artist', slug],
    queryFn: () => artistApi.getArtistBySlug(slug),
    enabled: !!slug,
  })
}

export function useArtists(params?: { limit?: number; offset?: number; genre?: string }) {
  return useQuery({
    queryKey: ['artists', params],
    queryFn: () => artistApi.getArtists(params),
  })
}