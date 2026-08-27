import '../styles/globals.css';
import { AuthProvider, useAuth } from '../context/AuthContext';
import Navbar from '../components/layout/Navbar';
import Sidebar from '../components/layout/Sidebar';
import { SocketProvider } from '../context/SocketContext';
import { NotificationProvider } from '../context/NotificationContext';

function Layout({ children }) {
  const { loading } = useAuth();
  if (loading) return <p className="loading-screen">Loading...</p>;

  return (
    <>
      <Navbar />
      <div className="layout">
        <Sidebar />
        <div className="main-content">{children}</div>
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
