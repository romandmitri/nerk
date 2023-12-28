import { StyleCommon } from "@/src/common/style/StyleCommon";
import { ReactNode } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		align-items: stretch;
		display: flex;
		flex: 1;
		flex-direction: row;
		gap: ${StyleCommon.ModalPadding / 2}px;
	}
`;

interface Props {
	children: ReactNode;
}

export const CardPanel = (p: Props) => {
	return <Root>{p.children}</Root>;
};
