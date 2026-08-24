import {
  createContext,
  useContext,
  useEffect,
  useState,
  useCallback,
} from 'react';
import { useAuth } from './AuthContext';
import { createSocket } from '../lib/socket';

const SocketContext = createContext(null);

export function SocketProvider({ children }) {
  const { isAuthenticated } = useAuth();
  const [connected, setConnected] = useState(false);
  const [lastMessage, setLastMessage] = useState(null);
  const [socketInstance, setSocketInstance] = useState(null);

  useEffect(() => {
    if (!isAuthenticated) {
      setConnected(false);
      setSocketInstance(null);
      return;
    }

    const socket = createSocket({
      onOpen: () => {
        setConnected(true);
      },

      onMessage: (message) => {
        setLastMessage(message);
      },

      onClose: () => {
        setConnected(false);
      },

      onError: () => {
        setConnected(false);
      },
    });

    setSocketInstance(socket);

    return () => {
      socket.close();
      setSocketInstance(null);
      setConnected(false);
    };
  }, [isAuthenticated]);

  const sendMessage = useCallback(
    (message) => {
      if (!socketInstance) return false;
      return socketInstance.send(message);
    },
    [socketInstance]
  );

  const value = {
    connected,
    lastMessage,
    sendMessage,
  };

  return (
    <SocketContext.Provider value={value}>
      {children}
    </SocketContext.Provider>
  );
}

export function useSocket() {
  const context = useContext(SocketContext);

  if (!context) {
    throw new Error('useSocket must be used within SocketProvider');
  }

  return context;
}