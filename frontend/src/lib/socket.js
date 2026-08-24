const WS_URL = process.env.NEXT_PUBLIC_WS_URL || 'ws://localhost:8080/ws';

export function createSocket({
  onOpen,
  onMessage,
  onClose,
  onError,
}) {
  let socket = null;
  let reconnectTimer = null;
  let shouldReconnect = true;

  const connect = () => {
    socket = new WebSocket(WS_URL);

    socket.onopen = () => {
      if (onOpen) onOpen(socket);
    };

    socket.onmessage = (event) => {
      try {
        const data = JSON.parse(event.data);
        if (onMessage) onMessage(data);
      } catch (error) {
        console.error('Invalid websocket message:', error);
      }
    };

    socket.onerror = (error) => {
      if (onError) onError(error);
    };

    socket.onclose = () => {
      if (onClose) onClose();

      if (shouldReconnect) {
        reconnectTimer = setTimeout(connect, 3000);
      }
    };
  };

  const send = (message) => {
    if (!socket || socket.readyState !== WebSocket.OPEN) {
      return false;
    }

    socket.send(JSON.stringify(message));
    return true;
  };

  const close = () => {
    shouldReconnect = false;

    if (reconnectTimer) {
      clearTimeout(reconnectTimer);
    }

    if (socket) {
      socket.close();
    }
  };

  connect();

  return {
    send,
    close,
    getSocket: () => socket,
  };
}