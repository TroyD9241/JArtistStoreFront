import { Link } from 'react-router-dom'
import styles from './Header.module.css'

export default function Header() {
  return (
    <header className={styles.header}>
      <div className={styles.container}>
        <Link to="/" className={styles.logo}>
          Artist Store
        </Link>
        <nav className={styles.nav}>
          <Link to="/" className={styles.link}>
            Home
          </Link>
          <Link to="/cart" className={styles.link}>
            Cart
          </Link>
          <Link to="/account" className={styles.link}>
            Account
          </Link>
        </nav>
      </div>
    </header>
  )
}