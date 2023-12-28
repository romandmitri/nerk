import { CurrentUserResponse } from "@/src/modules/user/context/CurrentUser";

export interface UserViewCurrentRequest {}

export interface UserViewCurrentResponse {
	user: CurrentUserResponse;
}
