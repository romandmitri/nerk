import { StyleCommon } from "@/src/common/style/StyleCommon";
import { ReactNode } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		//min-width: ${StyleCommon.ModalPadding}px;
		padding: ${StyleCommon.ModalPadding / 4}px 0;
	}
`;

interface Props {
	children?: ReactNode;
}

export const TabSeparatorLeft = (p: Props) => {
	return <Root>{p.children}</Root>;
};
