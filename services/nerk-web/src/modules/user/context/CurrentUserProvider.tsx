import { LocalStorageKey } from "@/src/common/adapters/localStorage/LocalStorageKey";
import { doAlertError } from "@/src/common/components/alert/AlertService";
import { LoaderProvider } from "@/src/common/components/loader/LoaderProvider";
import { Parse } from "@/src/common/utility/jwt/JWT";
import { consoleCatch, consoleLog } from "@/src/common/utility/log/Log";
import { TimeMillisecond } from "@/src/common/utility/time/TimeMillisecond";
import { TranslationContext } from "@/src/common/utility/translation/TranslationProvider";
import { ApiResponse } from "@/src/modules/redux/api/type/ApiResponse";
import { isTokenCoreUserDelta, isTokenExpired, TokenCoreInterface, TokenCoreString } from "@/src/modules/redux/api/type/ApiResponseSession";
import { CurrentUserResponse } from "@/src/modules/user/context/CurrentUser";
import { CurrentUserState } from "@/src/modules/user/context/CurrentUserState";
import { useLazyUserLoginBasicQuery, useLazyUserLoginDemoQuery, useLazyUserViewCurrentQuery, useUserEditMutation } from "@/src/modules/user/redux/ApiCoreUser";
import { UserEditRequest } from "@/src/modules/user/redux/contracts/UserEdit";
import { UserLoginBasicRequest, UserLoginBasicResponse } from "@/src/modules/user/redux/contracts/UserLoginBasic";
import { UserViewCurrentResponse } from "@/src/modules/user/redux/contracts/UserViewCurrent";
import { createContext, ReactNode, useContext, useEffect, useReducer } from "react";
import { useNavigate } from "react-router";

interface CurrentUserContextState {
	Token?: TokenCoreString;
	UserState: CurrentUserState;
	User?: CurrentUserResponse;
}

export interface CurrentUserContextInterface {
	IsAuthenticated: boolean;
	Token?: TokenCoreString;
	TokenParse?: TokenCoreInterface;
	UserHash: string;
	UserState: CurrentUserState;
	User?: CurrentUserResponse;
	DoEdit: (r: UserEditRequest) => Promise<boolean>;
	DoLoginBasic: (r: UserLoginBasicRequest) => Promise<boolean>;
	DoLoginToken: (t: TokenCoreString) => Promise<boolean>;
	DoLogout: () => Promise<void>;
}

export const CurrentUserContext = createContext<CurrentUserContextInterface>({
	IsAuthenticated: false,
	Token: undefined,
	TokenParse: undefined,
	UserHash: "",
	UserState: CurrentUserState.Booting,
	User: undefined,
	DoEdit: async () => false,
	DoLoginBasic: async () => false,
	DoLoginToken: async () => false,
	DoLogout: async () => undefined,
});

type StateReducer = (state: CurrentUserContextState, action: StateActionInterface) => CurrentUserContextState;

enum StateAction {
	LoadingWithCredentials = "loading-with-credentials",
	LoadingWithToken = "loading-with-token",
	Loaded = "loaded",
	Logout = "logout",
}

type StateActionInterface =
	| { type: StateAction.LoadingWithCredentials }
	| { type: StateAction.LoadingWithToken; token: TokenCoreString }
	| { type: StateAction.Loaded; token: TokenCoreString; user: CurrentUserResponse }
	| { type: StateAction.Logout };

const stateReducer = (state: CurrentUserContextState, action: StateActionInterface): CurrentUserContextState => {
	consoleLog("CurrentUserProvider.stateReducer", action.type, { state: state, action: action });
	switch (action.type) {
		case StateAction.LoadingWithCredentials: {
			return {
				...state,
				Token: undefined,
				UserState: CurrentUserState.Fetching,
				User: undefined,
			};
		}
		case StateAction.LoadingWithToken: {
			return {
				...state,
				Token: action.token,
				UserState: CurrentUserState.Fetching,
			};
		}
		case StateAction.Loaded: {
			localStorage.setItem(LocalStorageKey.UserToken, action.token);
			if (!action.user.details.isDemo) {
				localStorage.setItem(LocalStorageKey.UserEmail, action.user.email);
			}
			return {
				...state,
				Token: action.token,
				UserState: CurrentUserState.Loaded,
				User: action.user,
			};
		}
		case StateAction.Logout: {
			// TODO: reidenzon - Consider removal of other items?!
			localStorage.removeItem(LocalStorageKey.UserToken);
			return {
				UserState: CurrentUserState.Blank,
			};
		}
	}
};

interface Props {
	children: ReactNode;
}

export const CurrentUserProvider = (p: Props) => {
	const tc = useContext(TranslationContext);

	const [state, stateDispatch] = useReducer<StateReducer>(stateReducer, {
		Token: localStorage.getItem(LocalStorageKey.UserToken) as TokenCoreString,
		UserState: CurrentUserState.Booting,
		User: undefined,
	} as CurrentUserContextState);

	const navigate = useNavigate();

	const [apiEdit, apiEditState] = useUserEditMutation();
	const [apiLoginBasic, apiLoginBasicState] = useLazyUserLoginBasicQuery();
	const [apiLoginDemo, apiLoginDemoState] = useLazyUserLoginDemoQuery();
	const [apiViewCurrent, apiViewCurrentState] = useLazyUserViewCurrentQuery();

	consoleLog("CurrentUserProvider.render.START", { state: state });

	const handleToken = async (token?: TokenCoreString) => {
		consoleLog("CurrentUserProvider.handleToken", token);
		if (token && !isTokenExpired(token)) {
			if (apiViewCurrentState.isLoading) {
				return;
			}
			stateDispatch({ type: StateAction.LoadingWithToken, token: token });
			try {
				const response = (await apiViewCurrent({}).unwrap()) as ApiResponse<UserViewCurrentResponse>;
				stateDispatch({
					type: StateAction.Loaded,
					token: response.session!.token,
					user: response.data.user,
				});
			} catch (err) {
				stateDispatch({ type: StateAction.Logout });
			}
		} else {
			if (token && isTokenExpired(token)) {
				doAlertError(tc.Translate("user_token_expired"));
			}
			stateDispatch({ type: StateAction.Logout });
		}
	};

	useEffect(() => {
		handleToken(state.Token);
	}, []);

	useEffect(() => {
		/**
		 * REMINDER:
		 * Storage events ONLY occur in a different window... so this
		 * code run in another window.
		 */
		const onStorageEvent = (e: StorageEvent) => {
			consoleLog("CurrentUserProvider.onStorageEvent");
			if (e.key == LocalStorageKey.UserToken) {
				if (isTokenCoreUserDelta(e.oldValue, e.newValue)) {
					handleToken(e.newValue as TokenCoreString);
				}
			}
		};
		window.addEventListener("storage", onStorageEvent);
		return () => {
			window.removeEventListener("storage", onStorageEvent);
		};
	}, []);

	useEffect(() => {
		if (state.Token) {
			const token = Parse(state.Token) as TokenCoreInterface;
			const timeNow = new Date().getTime();
			const timeBuffer = 10 * 1000;
			const timeRemaining = Math.max(0, token.exp * 1000 - timeNow - timeBuffer);
			// https://developer.mozilla.org/en-US/docs/Web/API/setTimeout#maximum_delay_value
			const timeTimer = Math.min(timeRemaining, TimeMillisecond.Day * 21);
			const t = setTimeout(() => {
				handleToken(state.Token).catch(consoleCatch);
			}, timeTimer);
			return () => clearTimeout(t);
		}
	}, [state.Token]);

	if ([CurrentUserState.Booting, CurrentUserState.Fetching].includes(state.UserState) && !state.User) {
		return <LoaderProvider note={"CurrentUserProvider"} />;
	}

	const isAuthenticated = Boolean(state.User) && [CurrentUserState.Fetching, CurrentUserState.Loaded].includes(state.UserState);
	const context: CurrentUserContextInterface = {
		IsAuthenticated: isAuthenticated,
		Token: state.Token,
		TokenParse: Parse(state.Token),
		UserHash: isAuthenticated + "-" + state.User?.guid,
		UserState: state.UserState,
		User: state.User,
		DoEdit: async (r: UserEditRequest) => {
			console.log("CurrentUserProvider.DoEdit");
			const response = await apiEdit(r).unwrap();
			await handleToken(state.Token).catch(consoleCatch);
			return true;
		},
		DoLoginBasic: async (r: UserLoginBasicRequest) => {
			stateDispatch({ type: StateAction.LoadingWithCredentials });
			try {
				const response = (await apiLoginBasic(r).unwrap()) as ApiResponse<UserLoginBasicResponse>;
				const token = response.session!.token;
				await handleToken(token);
				return true;
			} catch (e) {
				stateDispatch({ type: StateAction.Logout });
				return false;
			}
		},
		DoLoginToken: async (token: TokenCoreString) => {
			localStorage.setItem(LocalStorageKey.UserToken, token);
			await handleToken(token).catch(consoleCatch);
			return true;
		},
		DoLogout: async () => {
			stateDispatch({
				type: StateAction.Logout,
			});
			// navigate(getPathTo(RouteKey.UserLogin));
		},
	};

	return <CurrentUserContext.Provider value={context}>{p.children}</CurrentUserContext.Provider>;
};
