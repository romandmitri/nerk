import { Modal } from "@/src/common/components/modal/Modal";
import { ModalInstruction } from "@/src/common/components/modal/ModalInstruction";
import { GUID } from "@/src/common/utility/guid/GUID";
import React from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
	}
`;

interface Props {
	modalList: ModalInstruction[];
	onClose: (guid: GUID) => void;
}

export const ModalList = (p: Props) => {
	return (
		<Root>
			{p.modalList.map((m) => {
				return <Modal key={m.guid} m={m} onClose={() => p.onClose(m.guid)} />;
			})}
		</Root>
	);
};
