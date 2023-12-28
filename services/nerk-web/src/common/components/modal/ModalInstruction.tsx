import { GUID } from "@/src/common/utility/guid/GUID";
import { ReactNode } from "react";

export interface ModalInstruction {
	guid: GUID;
	isDismissible?: boolean;
	content: ModalContentFunction;
}

export interface ModalContentFunction {
	(m: ModalContentFunctionProps): ReactNode;
}

export interface ModalContentFunctionProps {
	onClose: () => void;
}
