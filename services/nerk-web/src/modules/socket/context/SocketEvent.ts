// https://blog.logrocket.com/using-custom-events-react/
// https://www.falldowngoboone.com/blog/talk-to-your-react-components-with-custom-events/
// https://javascript.info/dispatch-events

import {SocketMessageReceiveData} from "@/src/modules/socket/type/SocketMessageReceiveType";

enum SocketEvent {
	MessageReceived = "socket-message-received",
}

export const SocketEventSubscribe = (listener: EventListener) => {
	document.addEventListener(SocketEvent.MessageReceived, listener);
};

export const SocketEventUnsubscribe = (listener: EventListener) => {
	document.removeEventListener(SocketEvent.MessageReceived, listener);
};

export const SocketEventDispatch = (data: SocketMessageReceiveData) => {
	document.dispatchEvent(
		new CustomEvent<SocketMessageReceiveData>(SocketEvent.MessageReceived, {
			detail: data,
		})
	);
};
