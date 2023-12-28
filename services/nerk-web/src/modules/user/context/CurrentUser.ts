import { GUID } from "@/src/common/utility/guid/GUID";
import { UserDetailsResponse } from "@/src/modules/user/type/UserDetails";
import { UserRole } from "@/src/modules/user/type/UserRole";

export interface CurrentUserResponse {
	guid: GUID;
	guidSchool?: GUID;
	email: string;
	role: UserRole;
	details: UserDetailsResponse;
}
