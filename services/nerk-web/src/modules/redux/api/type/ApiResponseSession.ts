import { GUID } from "@/src/common/utility/guid/GUID";
import { Parse } from "@/src/common/utility/jwt/JWT";

export interface ApiResponseSession {
	token: TokenCoreString;
}

export type TokenCoreString = string;

export interface TokenCoreInterface {
	// Expiry unix timestamp, in seconds.
	exp: number;
	content: {
		guidUser: GUID;
	};
}

/**
 * Compares if given tokens are relevant to a different user.
 */
export const isTokenCoreUserDelta = (from: TokenCoreString | null | undefined, to: TokenCoreString | null | undefined): boolean => {
	if (!from && !to) {
		return false;
	} else if ((from && !to) || (!from && to)) {
		return true;
	}

	const f = Parse(from!) as TokenCoreInterface;
	const t = Parse(to!) as TokenCoreInterface;

	return t.content.guidUser != f.content.guidUser;
};

export const isTokenExpired = (s: TokenCoreString, threshold: number = 0): boolean => {
	const now = new Date().getTime();
	const token = Parse(s) as TokenCoreInterface;
	return token.exp * 1000 < now + threshold;
};
