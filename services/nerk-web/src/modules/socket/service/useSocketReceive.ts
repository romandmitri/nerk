import { useContext, useEffect } from "react";
import { SocketContext } from "@/src/modules/socket/context/SocketProvider";
import { SocketMessageReceiveData } from "@/src/modules/socket/type/SocketMessageReceiveType";
import { SocketEventSubscribe, SocketEventUnsubscribe } from "@/src/modules/socket/context/SocketEvent";

interface Props {
	(d: SocketMessageReceiveData): void;
}

export const useSocketReceive = (p: Props) => {
	const s = useContext(SocketContext);

	const handleEvent = (e: CustomEvent<SocketMessageReceiveData>) => {
		p(e.detail);
	};

	useEffect(() => {
		SocketEventSubscribe(handleEvent);
		return () => {
			SocketEventUnsubscribe(handleEvent);
		};
	}, [s.IsConnected]);
};
