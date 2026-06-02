import styles from './Footer.module.css'

export default function Footer() {
  return (
    <footer className={styles.footer}>
      <div className={styles.container}>
        <p>&copy; {new Date().getFullYear()} Artist Store. All rights reserved.</p>
        <p className={styles.secondary}>
          Built for Japanese artists selling to North American fans.
        </p>
      </div>
    </footer>
  )
}