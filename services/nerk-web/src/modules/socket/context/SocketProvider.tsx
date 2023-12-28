import { Config } from "@/src/common/config/Config";
import { consoleLog } from "@/src/common/utility/log/Log";
import { isTokenCoreUserDelta, isTokenExpired, TokenCoreString } from "@/src/modules/redux/api/type/ApiResponseSession";
import { SocketEventDispatch } from "@/src/modules/socket/context/SocketEvent";
import { SocketStatus } from "@/src/modules/socket/context/SocketStatus";
import { CurrentUserContext } from "@/src/modules/user/context/CurrentUserProvider";
import { createContext, ReactNode, useContext, useEffect, useReducer, useRef } from "react";

interface SocketContextState {
	Token?: TokenCoreString;
	Status: SocketStatus;
}

export interface SocketContextInterface {
	IsConnected: boolean;
}

export const SocketContext = createContext<SocketContextInterface>({
	IsConnected: false,
});

type StateReducer = (state: SocketContextState, action: StateActionInterface) => SocketContextState;

enum StateAction {
	Open = "open",
	Opened = "opened",
	Wait = "wait",
	Close = "close",
}

type StateActionInterface =
	| {
			type: StateAction.Open;
			token: TokenCoreString;
	  }
	| {
			type: StateAction.Opened;
	  }
	| {
			type: StateAction.Wait;
	  }
	| {
			type: StateAction.Close;
	  };

const stateReducer = (state: SocketContextState, action: StateActionInterface): SocketContextState => {
	consoleLog("SocketProvider.stateReducer", { state: state, action: action });
	switch (action.type) {
		case StateAction.Open: {
			return {
				Token: action.token,
				Status: SocketStatus.Connecting,
			};
		}
		case StateAction.Opened: {
			return {
				...state,
				Status: SocketStatus.Connected,
			};
		}
		case StateAction.Wait: {
			return {
				...state,
				Status: SocketStatus.Waiting,
			};
		}
		case StateAction.Close: {
			return {
				Token: state.Token,
				Status: SocketStatus.Blank,
			};
		}
	}
};

interface Props {
	children: ReactNode;
}

export const SocketProvider = (p: Props) => {
	const uc = useContext(CurrentUserContext);

	const ws = useRef<WebSocket>();
	const [state, stateDispatch] = useReducer<StateReducer>(stateReducer, {
		Status: SocketStatus.Booting,
	});

	const handleToken = async () => {
		consoleLog("SocketProvider.handleToken", { "u.Token": uc.Token, "state.Token": state.Token });

		if (isTokenCoreUserDelta(uc.Token, state.Token)) {
			if (uc.Token && !isTokenExpired(uc.Token)) {
				const url = `${Config.UrlBase.replace(/^http/, "ws")}/api/ws?token=${uc.Token}`;
				ws.current = new WebSocket(url);

				stateDispatch({
					type: StateAction.Open,
					token: uc.Token,
				});

				ws.current.onerror = () => {
					consoleLog("SocketProvider.wsOpen", "ERROR...");
					debugger;
				};
				ws.current.onopen = () => {
					consoleLog("SocketProvider.wsOpen", "OPEN...");
					stateDispatch({ type: StateAction.Opened });
				};
				ws.current.onclose = (e: CloseEvent) => {
					consoleLog("SocketProvider.wsOpen", "CLOSE...", e);
					if (!e.wasClean) {
						stateDispatch({ type: StateAction.Wait });
						setTimeout(handleToken, 1000);
					}
				};
				ws.current.onmessage = (e: MessageEvent<string>) => {
					consoleLog("SocketProvider.wsOpen", "MESSAGE...", e);
					SocketEventDispatch(JSON.parse(e.data));
				};
			} else {
				stateDispatch({
					type: StateAction.Close,
				});
			}
		}
	};

	useEffect(() => {
		handleToken();
		return () => {
			consoleLog("SocketProvider.useEffect[u.UserHash]", "DISPOSE", state);
			ws.current?.close();
			ws.current = undefined;
		};
	}, [uc.UserHash]);

	useEffect(() => {
		return () => {
			consoleLog("SocketProvider.useEffect", "DISPOSE", state);
			ws.current?.close();
			ws.current = undefined;
		};
	}, []);

	const context: SocketContextInterface = {
		IsConnected: state.Status == SocketStatus.Connected,
	};

	return <SocketContext.Provider value={context}>{p.children}</SocketContext.Provider>;
};
