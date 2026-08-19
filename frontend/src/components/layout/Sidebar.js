import Link from 'next/link';
import { useAuth } from '../../context/AuthContext';

export default function Sidebar() {
  const { isAuthenticated } = useAuth();

  if (!isAuthenticated) return null;

  return (
    <aside>
      <nav>
        <Link href="/">Feed</Link>
        <Link href="/groups">Groups</Link>
        <Link href="/chat">Chat</Link>
        <Link href="/notifications">Notifications</Link>
      </nav>
    </aside>
  );
}