import { ModalInstruction } from "@/src/common/components/modal/ModalInstruction";
import { StyleColor } from "@/src/common/style/StyleColor";
import { StyleCommon } from "@/src/common/style/StyleCommon";
import { GUID } from "@/src/common/utility/guid/GUID";
import React, { MouseEvent, useState } from "react";
import { createPortal } from "react-dom";
import styled, { keyframes } from "styled-components";

const RootAnimation = keyframes`
	from {
		opacity: .5;
		//top: -50%;
	}
	to {
		opacity: 1;
		//top: 0;
	}
`;

const Root = styled.div`
	& {
		align-items: center;
		animation: ${RootAnimation} 200ms ease-out both;
		position: fixed;
		background: rgba(0, 0, 0, 0.5);
		bottom: 0;
		display: flex;
		justify-content: center;
		left: 0;
		right: 0;
		top: 0;
		z-index: 1;
	}
`;

const RootWrapper = styled.div`
	& {
		${StyleCommon.LayoutWidth};
		display: flex;
		justify-content: center;
		max-height: 100vh;
	}
`;

const RootContent = styled.div`
	& {
		${StyleCommon.BoxShadow};
		background: ${StyleColor.BackgroundPaper};
		border: 1px solid ${StyleColor.Border};
		//border-radius: 4px;
		margin: 12px;
		padding: ${StyleCommon.ModalPadding}px;
		overflow: auto;
	}
`;

interface Props {
	m: ModalInstruction;
	onClose: () => void;
}

export const Modal = (p: Props) => {
	const isDismissible = p.m.isDismissible ?? true;
	const content = p.m.content;

	const handleClose = () => {
		p.onClose();
	};

	const handleDismiss = (e: MouseEvent<HTMLDivElement>) => {
		e.stopPropagation();
		if (isDismissible) {
			handleClose();
		}
	};

	return (
		<>
			{createPortal(
				<Root onClick={handleDismiss}>
					<RootWrapper>
						<RootContent onClick={(e) => e.stopPropagation()}>
							{content({
								onClose: handleClose,
							})}
						</RootContent>
					</RootWrapper>
				</Root>,
				document.body
			)}
		</>
	);
};

// TODO: reidenzon - Use this method if [context] is necessary, otherwise see ModalProvider.
export const useModal = () => {
	const [modalList, setModalList] = useState<ModalInstruction[]>([]);

	const handleClose = (guid: GUID) => {
		setModalList((modalList) => modalList.filter((p1) => p1.guid != guid));
	};

	return {
		AddModal: (m: ModalInstruction) => {
			setModalList((modalList) => [m, ...modalList]);
		},
		Outlet: (
			<>
				{modalList.map((m) => {
					return <Modal key={m.guid} m={m} onClose={() => handleClose(m.guid)} />;
				})}
			</>
		),
	};
};
