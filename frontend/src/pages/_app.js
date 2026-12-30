import "../styles/globals.css";
import { AuthProvider, useAuth } from "../context/AuthContext";
import { useRouter } from "next/router";
import { useEffect } from "react";
import Navbar from "../components/layout/Navbar";
import Sidebar from "../components/layout/Sidebar";
import { SocketProvider } from "../context/SocketContext";
import dynamic from "next/dynamic";
import Head from "next/head";
import { NotificationProvider } from "../context/NotificationContext";

const DemoBar = process.env.NEXT_PUBLIC_DEMO === "1" ? dynamic(() => import("../demo/DemoBar"), { ssr: false }) : null;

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
      {DemoBar && <DemoBar />}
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
      <Head>
        <title>Social network</title>
        <link rel="icon" href={`${process.env.NEXT_PUBLIC_BASE_PATH || ""}/favicon.ico`} />
        <meta name="viewport" content="width=device-width, initial-scale=1" />
      </Head>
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
