import "../styles/globals.css";
import { AuthProvider, useAuth } from "../context/AuthContext";
import { useRouter } from "next/router";
import { useEffect } from "react";
import Navbar from "../components/layout/Navbar";
import Sidebar from "../components/layout/Sidebar";
import { SocketProvider } from "../context/SocketContext";
import { NotificationProvider } from "../context/NotificationContext";

function Layout({ children }) {
  const { loading, isAuthenticated } = useAuth();
  const router = useRouter();
  const protectedPage =
    router.pathname === "/" ||
    router.pathname === "/chat" ||
    router.pathname === "/groups" ||
    router.pathname.startsWith("/groups/") ||
    router.pathname === "/notifications";

  useEffect(() => {
    if (!loading && protectedPage && !isAuthenticated) router.replace("/login");
  }, [loading, protectedPage, isAuthenticated, router]);

  if (loading) return <p className="loading-screen">Loading...</p>;
  if (protectedPage && !isAuthenticated) return null;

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
          <Layout>
            <Component {...pageProps} />
          </Layout>
        </NotificationProvider>
      </SocketProvider>
    </AuthProvider>
  );
}
