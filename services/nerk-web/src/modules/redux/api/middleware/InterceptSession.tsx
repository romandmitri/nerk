import {LocalStorageKey} from "@/src/common/adapters/localStorage/LocalStorageKey";
import {ApiResponse} from "@/src/modules/redux/api/type/ApiResponse";
import {isFulfilled, Middleware} from "@reduxjs/toolkit";

// https://redux.js.org/tutorials/fundamentals/part-4-store#writing-custom-middleware
// https://www.toptal.com/react/redux-toolkit-and-rtk-query
export const MiddlewareInterceptApiResponseSession: Middleware = (storeAPI) => (next) => (action) => {
	if (action.type.startsWith("api-core") && isFulfilled(action)) {
		const data = action.payload as ApiResponse<any>;
		if (data.session) {
			// consoleLog("MiddlewareInterceptApiResponseSession", "Token...");
			localStorage.setItem(LocalStorageKey.UserToken, data.session.token);
		}
	}
	return next(action);
};
