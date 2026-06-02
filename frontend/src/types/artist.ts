export interface Artist {
  id: string
  slug: string
  name: string
  bio?: string
  bannerUrl?: string
  socialLinks: SocialLinks
  featuredTrackUrl?: string
  featuredTrackPlatform?: 'spotify' | 'youtube'
  musicPlatformLinks: MusicPlatformLinks
  sourceLanguage: string
  podProvider: string
  payoutCurrency: string
  status: string
  createdAt: string
  updatedAt: string
}

export interface SocialLinks {
  twitter?: string
  instagram?: string
  youtube?: string
  website?: string
}

export interface MusicPlatformLinks {
  spotify?: string
  appleMusic?: string
  youtubeMusic?: string
  bandcamp?: string
  soundcloud?: string
}

export interface ArtistGenre {
  id: string
  name: string
  slug: string
}