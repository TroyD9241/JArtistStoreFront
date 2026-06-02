import styles from './FeaturedTrack.module.css'

interface FeaturedTrackProps {
  trackUrl?: string
  platform?: 'spotify' | 'youtube'
  artistName?: string
  trackTitle?: string
}

export default function FeaturedTrack({
  trackUrl,
  platform = 'spotify',
  artistName,
  trackTitle,
}: FeaturedTrackProps) {
  if (!trackUrl) {
    return null
  }

  // Convert Spotify share URL to embed URL
  const getEmbedUrl = (url: string, plt: string): string => {
    if (plt === 'spotify') {
      // Handle both open.spotify.com and spotify.com share URLs
      return url.replace('open.spotify.com/', 'open.spotify.com/embed/')
    }
    if (plt === 'youtube') {
      // Extract video ID from various YouTube URL formats
      const videoId = extractYouTubeId(url)
      return videoId ? `https://www.youtube.com/embed/${videoId}` : url
    }
    return url
  }

  const embedUrl = getEmbedUrl(trackUrl, platform)

  return (
    <div className={styles.container}>
      <div className={styles.header}>
        <span className={styles.icon}>🎵</span>
        <span className={styles.label}>Featured Track</span>
        <a
          href={trackUrl}
          target="_blank"
          rel="noopener noreferrer"
          className={styles.platformBadge}
        >
          {platform === 'spotify' ? 'Spotify' : 'YouTube'}
        </a>
      </div>
      <div className={styles.playerWrapper}>
        <iframe
          src={embedUrl}
          width="100%"
          height="80"
          frameBorder="0"
          allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture"
          allowFullScreen
          title={`${artistName || 'Artist'} - ${trackTitle || 'Track'}`}
        />
      </div>
    </div>
  )
}

/**
 * Extract YouTube video ID from various URL formats
 */
function extractYouTubeId(url: string): string | null {
  const patterns = [
    /(?:youtube\.com\/watch\?v=|youtu\.be\/|youtube\.com\/embed\/)([a-zA-Z0-9_-]{11})/,
    /youtube\.com\/shorts\/([a-zA-Z0-9_-]{11})/,
  ]

  for (const pattern of patterns) {
    const match = url.match(pattern)
    if (match) {
      return match[1]
    }
  }
  return null
}