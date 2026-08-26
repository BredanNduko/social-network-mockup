import '../styles/globals.css';
import { AuthProvider, useAuth } from '../context/AuthContext';
import Navbar from '../components/layout/Navbar';
import Sidebar from '../components/layout/Sidebar';
import { SocketProvider } from '../context/SocketContext';
import { NotificationProvider } from '../context/NotificationContext';

function Layout({ children }) {
  const { loading } = useAuth();
  if (loading) return <p>Loading...</p>;

  return (
    <>
      <Navbar />
      <div style={{ display: 'flex' }}>
        <Sidebar />
        <main style={{ flex: 1 }}>{children}</main>
      </div>
    </>
  );
}

export default function App({ Component, pageProps }) {
  return (
    <AuthProvider>
      <SocketProvider>
        <NotificationProvider>
          <Layout><Component {...pageProps} /></Layout>
        </NotificationProvider>
      </SocketProvider>
    </AuthProvider>
  );
}