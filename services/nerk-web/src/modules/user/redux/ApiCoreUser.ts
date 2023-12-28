import { Method } from "@/src/common/utility/http/Method";
import { getParamString } from "@/src/common/utility/param/Param";
import { createApiFetchBaseQuery } from "@/src/modules/redux/api/headers";
import { ApiResponse } from "@/src/modules/redux/api/type/ApiResponse";
import { UserEditRequest, UserEditResponse } from "@/src/modules/user/redux/contracts/UserEdit";
import { UserLoginBasicRequest, UserLoginBasicResponse } from "@/src/modules/user/redux/contracts/UserLoginBasic";
import { UserLoginDemoRequest, UserLoginDemoResponse } from "@/src/modules/user/redux/contracts/UserLoginDemo";
import { UserLoginEmailRequest, UserLoginEmailResponse } from "@/src/modules/user/redux/contracts/UserLoginEmail";
import { UserViewCurrentRequest, UserViewCurrentResponse } from "@/src/modules/user/redux/contracts/UserViewCurrent";
import { createApi } from "@reduxjs/toolkit/query/react";

export const ApiCoreUser = createApi({
	reducerPath: "api-core-user",
	baseQuery: createApiFetchBaseQuery,
	keepUnusedDataFor: 1,
	endpoints: (build) => ({
		UserEdit: build.mutation<ApiResponse<UserEditResponse>, UserEditRequest>({
			query: (r: UserEditRequest) => ({
				method: Method.PUT,
				url: "user-edit",
				body: r,
			}),
		}),
		UserLoginBasic: build.query<ApiResponse<UserLoginBasicResponse>, UserLoginBasicRequest>({
			query: (r: UserLoginBasicRequest) => ({
				method: Method.POST,
				url: getParamString("user-login-basic", {}),
				body: r,
			}),
		}),
		UserLoginDemo: build.query<ApiResponse<UserLoginDemoResponse>, UserLoginDemoRequest>({
			query: (r: UserLoginDemoRequest) => ({
				method: Method.POST,
				url: getParamString("user-login-demo", {}),
			}),
		}),
		UserLoginEmail: build.query<ApiResponse<UserLoginEmailResponse>, UserLoginEmailRequest>({
			query: (r: UserLoginEmailRequest) => ({
				method: Method.POST,
				url: getParamString("user-login-email", {}),
				body: r,
			}),
		}),
		UserViewCurrent: build.query<ApiResponse<UserViewCurrentResponse>, UserViewCurrentRequest>({
			query: (r: UserViewCurrentRequest) => ({
				method: Method.GET,
				url: getParamString("user-view-current", {}),
			}),
		}),
	}),
});

export const {
	// Standard.
	useUserEditMutation,
	// Lazy.
	useLazyUserLoginBasicQuery,
	useLazyUserLoginDemoQuery,
	useLazyUserLoginEmailQuery,
	useLazyUserViewCurrentQuery,
} = ApiCoreUser;
