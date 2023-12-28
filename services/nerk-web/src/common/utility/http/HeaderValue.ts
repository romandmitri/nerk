import { Header } from "@/src/common/utility/http/Header";
import { HeaderMap } from "@/src/common/utility/http/HeaderMap";

export interface HttpRequestResponse {
	headers: HeaderMap;
	remoteAddress: string;
}

export interface HeaderValue {
	header: Header;
	value: string;
}
