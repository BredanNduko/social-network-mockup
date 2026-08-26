import { createContext, useCallback, useContext, useEffect, useRef, useState } from 'react';
import { useAuth } from './AuthContext';
import { createSocket } from '../lib/socket';

const SocketContext = createContext(null);

export function SocketProvider({ children }) {
	const { isAuthenticated } = useAuth();
	const socketRef = useRef(null);
	const listenersRef = useRef(new Set());
	const [connected, setConnected] = useState(false);

	useEffect(() => {
		if (!isAuthenticated || typeof window === 'undefined') return undefined;
		const socket = createSocket({
			onOpen: () => setConnected(true),
			onClose: () => setConnected(false),
			onError: () => setConnected(false),
			onMessage: (message) => listenersRef.current.forEach((listener) => listener(message)),
		});
		socketRef.current = socket;
		return () => {
			socket.close();
			socketRef.current = null;
			setConnected(false);
		};
	}, [isAuthenticated]);

	const sendMessage = useCallback((message) => {
		if (!socketRef.current || socketRef.current.readyState !== WebSocket.OPEN) {
			throw new Error('Chat connection is not ready.');
		}
		socketRef.current.send(JSON.stringify(message));
	}, []);

	const subscribe = useCallback((listener) => {
		listenersRef.current.add(listener);
		return () => listenersRef.current.delete(listener);
	}, []);

	return <SocketContext.Provider value={{ connected, sendMessage, subscribe }}>{children}</SocketContext.Provider>;
}

export function useSocket() {
	const context = useContext(SocketContext);
	if (!context) throw new Error('useSocket must be used within SocketProvider');
	return context;
}
