import {doAlert, doAlertError} from "@/src/common/components/alert/AlertService";
import {AlertDisplay} from "@/src/common/components/alert/type/AlertDisplay";
import {consoleLog} from "@/src/common/utility/log/Log";
import {ApiUrlErrorContent} from "@/src/modules/redux/api/component/ApiUrlErrorContent";
import {ApiResponseMessage, ApiResponseMessageDisplay} from "@/src/modules/redux/api/type/ApiResponseMessage";
import {isFulfilled, isRejectedWithValue, Middleware} from "@reduxjs/toolkit";

// https://redux.js.org/tutorials/fundamentals/part-4-store#writing-custom-middleware
// https://www.toptal.com/react/redux-toolkit-and-rtk-query
export const MiddlewareInterceptApiResponseMessages: Middleware = (storeAPI) => (next) => (action) => {
	if (action.type.startsWith("api-core")) {
		if (isFulfilled(action) || action.type.endsWith("fulfilled")) {
			const messages = action.payload?.messages as ApiResponseMessage[] | undefined;
			messages?.forEach((m) => {
				switch (m.display) {
					case ApiResponseMessageDisplay.Blocker: {
						handleMessageBlocker(m);
						break;
					}
					case ApiResponseMessageDisplay.Passive: {
						handleMessageAlert(m);
						break;
					}
					case ApiResponseMessageDisplay.Silent: {
						// TODO: reidenzon - Control with ENVs
						// handleMessageAlert(m, AlertDisplay.Muted);
						break;
					}
				}
			});
		}

		// Display ALL messages if rejected... for now.
		if (isRejectedWithValue(action) || action.type.endsWith("rejected")) {
			const meta = action.meta.baseQueryMeta;
			const messages = action.payload?.data?.messages as ApiResponseMessage[] | undefined;
			if (meta) {
				consoleLog("MiddlewareInterceptApiResponseMessages", meta);
				doAlertError(
					<ApiUrlErrorContent
						//
						request={meta.request}
						response={meta.response}
						messages={messages}
					/>
				);
			} else {
				// TODO: reidenzon - Do not worry about condition rejects, that's normal.
				// https://stackoverflow.com/questions/69789058/what-does-this-error-mean-in-redux-toolkit
			}
		}
	}
	return next(action);
};

const handleMessageAlert = (m: ApiResponseMessage, d?: AlertDisplay) => {
	doAlert({
		content: m.content,
		display: d,
		status: m.status,
	});
};

const handleMessageBlocker = (m: ApiResponseMessage) => {
	alert(`
${m.status}
${m.content}
`);
};
