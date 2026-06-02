import styles from './ArtistProfile.module.css'
import type { Artist } from '@/types/artist'
import type { MusicPlatformLinks } from '@/types/artist'
import FeaturedTrack from './FeaturedTrack'
import MusicLinks from './MusicLinks'
import Card from '@/components/common/Card'

interface ArtistProfileProps {
  artist: Artist
}

export default function ArtistProfile({ artist }: ArtistProfileProps) {
  const musicLinks: MusicPlatformLinks = artist.musicPlatformLinks || {}

  return (
    <div className={styles.container}>
      {/* Banner Image */}
      {artist.bannerUrl && (
        <div className={styles.banner}>
          <img src={artist.bannerUrl} alt={`${artist.name} banner`} />
        </div>
      )}

      {/* Artist Info */}
      <div className={styles.info}>
        <h1 className={styles.name}>{artist.name}</h1>
        {artist.bio && <p className={styles.bio}>{artist.bio}</p>}

        {/* Featured Track */}
        <FeaturedTrack
          trackUrl={artist.featuredTrackUrl}
          platform={artist.featuredTrackPlatform}
          artistName={artist.name}
        />

        {/* Music Platform Links */}
        <MusicLinks links={musicLinks} />
      </div>
    </div>
  )
}