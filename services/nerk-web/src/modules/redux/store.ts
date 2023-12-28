import { ApiCoreNetwork } from "@/src/modules/network/redux/ApiCoreNetwork";
import { MiddlewareInterceptApiResponseMessages } from "@/src/modules/redux/api/middleware/InterceptMessages";
import { MiddlewareInterceptApiResponseSession } from "@/src/modules/redux/api/middleware/InterceptSession";
import { ApiCoreUser } from "@/src/modules/user/redux/ApiCoreUser";
import { configureStore } from "@reduxjs/toolkit";

export const store = configureStore({
	reducer: {
		[ApiCoreNetwork.reducerPath]: ApiCoreNetwork.reducer,
		[ApiCoreUser.reducerPath]: ApiCoreUser.reducer,
	},
	middleware: (getDefaultMiddleware) =>
		getDefaultMiddleware()
			.concat(ApiCoreNetwork.middleware)
			.concat(ApiCoreUser.middleware)
			.concat(MiddlewareInterceptApiResponseMessages)
			.concat(MiddlewareInterceptApiResponseSession),
});

// https://redux.js.org/usage/usage-with-typescript#define-root-state-and-dispatch-types
export type RootState = ReturnType<typeof store.getState>;
export type AppDispatch = typeof store.dispatch;
