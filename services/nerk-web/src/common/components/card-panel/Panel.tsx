import { StyleColor } from "@/src/common/style/StyleColor";
import { StyleCommon } from "@/src/common/style/StyleCommon";
import { ReactNode } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		background: ${StyleColor.BackgroundPaper};
		//border: 1px solid ${StyleColor.Border};
		//border-radius: 4px;
		display: flex;
		flex: 4;
		//padding: ${StyleCommon.ModalPadding}px;
		position: relative;
	}
`;

interface Props {
	children?: ReactNode;
}

export const Panel = (p: Props) => {
	return <Root>{p.children}</Root>;
};
