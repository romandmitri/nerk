import { AlertStatus } from "@/src/common/components/alert/type/AlertStatus";

export interface ApiResponseMessage {
	caption: string;
	content: string;
	display: ApiResponseMessageDisplay;
	status: AlertStatus;
}

export enum ApiResponseMessageDisplay {
	Blocker = "blocker",
	Passive = "passive",
	Silent = "silent",
}
