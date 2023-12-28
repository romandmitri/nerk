import { TimeString } from "@/src/common/utility/time/TimeString";

export interface UserDetailsResponse {
	name: string;
	isDemo?: boolean;
	timeDemoEnds?: TimeString;
	timeNotifyWelcome?: TimeString;
}
