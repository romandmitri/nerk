import { StyleCommon } from "@/src/common/style/StyleCommon";
import React, { ReactNode } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		display: flex;
		flex-direction: column;
		//gap: 4px;
		gap: ${StyleCommon.ModalPadding}px;
		white-space: pre-wrap;
	}

	& p {
		margin: 0;
		padding: 0;
	}
`;

interface Props {
	children?: ReactNode;
}

export const ModalContent = (p: Props) => {
	return <Root>{p.children}</Root>;
};
