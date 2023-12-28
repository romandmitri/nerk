import { ModalInstruction } from "@/src/common/components/modal/ModalInstruction";
import { ModalList } from "@/src/common/components/modal/ModalList";
import { GUID } from "@/src/common/utility/guid/GUID";
import { createContext, ReactNode, useState } from "react";

export interface ModalContextInterface {
	AddModal: (p: ModalInstruction) => void;
}

export const ModalContext = createContext<ModalContextInterface>({
	AddModal: () => null,
});

interface Props {
	children: ReactNode;
}

/**
 * TODO: reidenzon - See {@link usePopup} concept instead... although need parent if using portals!
 */
export const ModalProvider = (p: Props) => {
	// TODO: reidenzon - Find higher context, if available... and use that instead!
	// const mc = useContext(ModalContext)

	const [modalList, setModalList] = useState<ModalInstruction[]>([]);

	const handleClose = (guid: GUID) => {
		setModalList((modalList) => modalList.filter((m) => m.guid != guid));
	};

	const context: ModalContextInterface = {
		AddModal: (p: ModalInstruction) => {
			setModalList((modalList) => [p, ...modalList]);
		},
	};

	return (
		<ModalContext.Provider value={context}>
			{p.children}
			<ModalList modalList={modalList} onClose={handleClose} />
		</ModalContext.Provider>
	);
};
