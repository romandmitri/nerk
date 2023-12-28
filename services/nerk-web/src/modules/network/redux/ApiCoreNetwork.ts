import { Method } from "@/src/common/utility/http/Method";
import { getParamString } from "@/src/common/utility/param/Param";
import { NetworkClassifyRequest, NetworkClassifyResponse } from "@/src/modules/network/redux/contracts/NetworkClassify";
import { createApiFetchBaseQuery } from "@/src/modules/redux/api/headers";
import { ApiResponse } from "@/src/modules/redux/api/type/ApiResponse";
import { createApi } from "@reduxjs/toolkit/query/react";

export const ApiCoreNetwork = createApi({
	reducerPath: "api-core-network",
	baseQuery: createApiFetchBaseQuery,
	keepUnusedDataFor: 1,
	endpoints: (build) => ({
		NetworkClassify: build.query<ApiResponse<NetworkClassifyResponse>, NetworkClassifyRequest>({
			query: (r: NetworkClassifyRequest) => ({
				method: Method.GET,
				url: getParamString("network-classify", {
					runner: r.runner,
					input: r.input,
				}),
			}),
		}),
	}),
});

export const {
	// Standard.
	useNetworkClassifyQuery,
	// Lazy.
	useLazyNetworkClassifyQuery,
} = ApiCoreNetwork;
