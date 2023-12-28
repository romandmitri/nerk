import { GUID } from "@/src/common/utility/guid/GUID";

export enum SocketMessageReceiveType {
	Connected = "connected",
}

export type SocketMessageReceiveData<T = any> = {
	guid: GUID;
	time: string;
	type: SocketMessageReceiveType;
	details: T;
} & (
	| {
			type: SocketMessageReceiveType.Connected;
			details: SocketMessageReceiveDataDetailsConnected;
	  }
);

export interface SocketMessageReceiveDataDetailsConnected {}

