export function createSocket({ onMessage, onOpen, onClose, onError }) {
	const url = process.env.NEXT_PUBLIC_WS_URL || 'ws://localhost:8080/ws';
	const socket = new WebSocket(url);
	socket.onopen = onOpen;
	socket.onclose = onClose;
	socket.onerror = onError;
	socket.onmessage = (event) => {
		try {
			onMessage(JSON.parse(event.data));
		} catch {
			onMessage({ type: 'error', data: { message: 'Invalid server message.' } });
		}
	};
	return socket;
}
