import Link from 'next/link';
import { useAuth } from '../../context/AuthContext';

export default function Sidebar() {
  const { isAuthenticated } = useAuth();
  if (!isAuthenticated) return null;

  return (
    <aside className="sidebar">
      <nav className="sidebar-links" aria-label="Main navigation">
        <Link href="/">Feed</Link>
        <Link href="/groups">Groups</Link>
        <Link href="/chat">Chat</Link>
        <Link href="/notifications">Notifications</Link>
      </nav>
    </aside>
  );
}
