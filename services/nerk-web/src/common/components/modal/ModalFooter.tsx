import { StyleCommon } from "@/src/common/style/StyleCommon";
import React, { ReactNode } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		display: flex;
		flex-direction: row;
		gap: 4px;
		justify-content: right;
		margin-top: ${StyleCommon.ModalPadding}px;
	}
`;

interface Props {
	children?: ReactNode;
}

export const ModalFooter = (p: Props) => {
	return <Root>{p.children}</Root>;
};
