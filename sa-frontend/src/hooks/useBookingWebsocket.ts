import { useEffect, useRef, useState } from 'react';
import useWebSocket from 'react-use-websocket';

type WebSocketMessage = {
	type: 'processing' | 'booking_confirmed' | 'booking_failed';
	error?: string;
	booking_id?: string;
};

type ConnectionState = 'connecting' | 'connected' | 'disconnected' | 'error';

export const useBookingWebSocket = (bookingId: string | null) => {
	const [connectionState, setConnectionState] = useState<ConnectionState>('disconnected');
	const [lastMessage, setLastMessage] = useState<WebSocketMessage | null>(null);
	const reconnectAttempts = useRef(0);
	const maxReconnectAttempts = 3;

	const socketUrl = bookingId
		? `${getDefaultBaseUrl()}/api/bookings/progress?booking_id=${bookingId}`
		: null;

	const { lastJsonMessage, readyState, getWebSocket } = useWebSocket<WebSocketMessage>(
		socketUrl,
		{
			onOpen: () => {
				console.log('WebSocket connected');
				setConnectionState('connected');
				reconnectAttempts.current = 0;
			},
			onClose: (event) => {
				console.log('WebSocket disconnected:', event.code, event.reason);
				setConnectionState('disconnected');

				// auto-reconnect on unexpected disconnection
				if (event.code !== 1000 && reconnectAttempts.current < maxReconnectAttempts) {
					reconnectAttempts.current++;
					console.log(`Attempting to reconnect (${reconnectAttempts.current}/${maxReconnectAttempts})`);
					setTimeout(() => {
						setConnectionState('connecting');
					}, 2000 * reconnectAttempts.current); // exponential backoff
				}
			},
			onError: (event) => {
				console.error('WebSocket error:', event);
				setConnectionState('error');
			},
			shouldReconnect: (closeEvent) => {
				// reconnect if not a normal closure and within retry limit
				return closeEvent.code !== 1000 && reconnectAttempts.current < maxReconnectAttempts;
			},
			reconnectAttempts: maxReconnectAttempts,
			reconnectInterval: 3000,
		},
		// only connect if we have a booking id
		!!bookingId,
	);

	// update connection state based on readystate
	useEffect(() => {
		switch (readyState) {
			case 0: // CONNECTING
				setConnectionState('connecting');
				break;
			case 1: // OPEN
				setConnectionState('connected');
				break;
			case 2: // CLOSING
			case 3: // CLOSED
				setConnectionState('disconnected');
				break;
		}
	}, [readyState]);

	// process incoming messages
	useEffect(() => {
		if (lastJsonMessage) {
			console.log('Received WebSocket message:', lastJsonMessage);

			// validate message format
			if (typeof lastJsonMessage === 'object' && 'type' in lastJsonMessage) {
				setLastMessage(lastJsonMessage);
			} else {
				console.warn('Invalid WebSocket message format:', lastJsonMessage);
			}
		}
	}, [lastJsonMessage]);

	// cleanup on unmount
	useEffect(() => {
		return () => {
			const socket = getWebSocket();
			if (socket && socket.readyState === WebSocket.OPEN) {
				socket.close(1000, 'Component unmounting');
			}
		};
	}, [getWebSocket]);

	return {
		lastMessage,
		connectionState,
		isConnected: connectionState === 'connected',
		isConnecting: connectionState === 'connecting',
		hasError: connectionState === 'error',
		reconnectAttempts: reconnectAttempts.current,
		maxReconnectAttempts,
	};
};

const getDefaultBaseUrl = () => 'ws://' + window.location.hostname + ':8080';
