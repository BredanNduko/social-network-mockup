import Link from 'next/link';
import { useRouter } from 'next/router';
import { useAuth } from '../../context/AuthContext';

export default function Navbar() {
  const { user, logout, isAuthenticated } = useAuth();
  const router = useRouter();

  const handleLogout = async () => {
    await logout();
    router.push('/login');
  };

  return (
    <nav>
      <Link href="/">social-network</Link>
      {isAuthenticated ? (
        <div>
          {/* Mount <NotificationBell /> here once notifications work exists */}
          <Link href={`/profile/${user.id}`}>{user.first_name}</Link>
          <button onClick={handleLogout}>Log out</button>
        </div>
      ) : (
        <div>
          <Link href="/login">Log in</Link>
          <Link href="/register">Register</Link>
        </div>
      )}
    </nav>
  );
}