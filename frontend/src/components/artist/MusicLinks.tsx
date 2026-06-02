import styles from './MusicLinks.module.css'
import type { MusicPlatformLinks as MusicLinksType } from '@/types/artist'

interface MusicLinksProps {
  links: MusicLinksType
  compact?: boolean
}

const platformIcons: Record<string, string> = {
  spotify: '🎧',
  appleMusic: '🍎',
  youtubeMusic: '📺',
  bandcamp: '🎸',
  soundcloud: '☁️',
}

const platformNames: Record<string, string> = {
  spotify: 'Spotify',
  appleMusic: 'Apple Music',
  youtubeMusic: 'YouTube Music',
  bandcamp: 'Bandcamp',
  soundcloud: 'SoundCloud',
}

export default function MusicLinks({ links, compact = false }: MusicLinksProps) {
  const activeLinks = Object.entries(links).filter(
    ([_, url]) => url && url.trim() !== ''
  )

  if (activeLinks.length === 0) {
    return null
  }

  return (
    <div className={`${styles.container} ${compact ? styles.compact : ''}`}>
      {!compact && <span className={styles.label}>Listen on</span>}
      <div className={styles.links}>
        {activeLinks.map(([platform, url]) => (
          <a
            key={platform}
            href={url}
            target="_blank"
            rel="noopener noreferrer"
            className={styles.link}
            title={platformNames[platform]}
          >
            <span className={styles.icon}>{platformIcons[platform]}</span>
            {!compact && <span className={styles.name}>{platformNames[platform]}</span>}
          </a>
        ))}
      </div>
    </div>
  )
}