import Link from 'next/link';
import { useRouter } from 'next/router';
import { useAuth } from '../../context/AuthContext';
import NotificationBell from '../notifications/NotificationBell';

export default function Navbar() {
  const { user, logout, isAuthenticated } = useAuth();
  const router = useRouter();

  async function handleLogout() {
    await logout();
    router.push('/login');
  }

  return (
    <header className="site-nav">
      <Link className="site-brand" href="/">social-network</Link>
      <div className="site-nav-actions">
        {isAuthenticated ? (
          <>
            <NotificationBell />
            <Link href={`/profile/${user.id}`}>{user.first_name}</Link>
            <button className="button-secondary" onClick={handleLogout}>Log out</button>
          </>
        ) : (
          <>
            <Link href="/login">Log in</Link>
            <Link href="/register">Register</Link>
          </>
        )}
      </div>
    </header>
  );
}
