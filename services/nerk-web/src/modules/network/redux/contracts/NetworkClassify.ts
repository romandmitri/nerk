import { RunnerType } from "@/src/modules/network/type/RunnerType";

export interface NetworkClassifyRequest {
	runner: RunnerType;
	input: string; // base64 image/png
}

export interface NetworkClassifyResponse {
	label: string;
}
