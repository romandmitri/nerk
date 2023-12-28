import { AlertDisplay } from "@/src/common/components/alert/type/AlertDisplay";
import { AlertStatus } from "@/src/common/components/alert/type/AlertStatus";
import { GUID } from "@/src/common/utility/guid/GUID";
import { ReactNode } from "react";

export interface AlertInstruction {
	guid?: GUID;
	status: AlertStatus;
	display?: AlertDisplay;
	content?: ReactNode;
}
