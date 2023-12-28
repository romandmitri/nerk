import { GUID } from "@/src/common/utility/guid/GUID";
import { UserDetailsResponse } from "@/src/modules/user/type/UserDetails";

export interface UserEditRequest {
	guid: GUID;
	details: UserDetailsResponse;
}

export interface UserEditResponse {}
