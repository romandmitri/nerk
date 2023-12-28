import { ApiResponseMessage } from "@/src/modules/redux/api/type/ApiResponseMessage";
import { ApiResponseSession } from "@/src/modules/redux/api/type/ApiResponseSession";

export interface ApiResponse<ApiResponseData> {
	code: number;
	status: string;
	data: ApiResponseData;
	messages?: ApiResponseMessage[];
	session?: ApiResponseSession;
}
