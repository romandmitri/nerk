import { StyleColor } from "@/src/common/style/StyleColor";
import { StyleCommon } from "@/src/common/style/StyleCommon";
import { ReactNode } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		background: ${StyleColor.TabBackground};
		//border: 1px solid ${StyleColor.Border};
		//border-radius: 4px;
		border-top-right-radius: ${StyleCommon.ModalPadding}px;
		display: flex;
		flex: 1;
		padding: ${StyleCommon.ModalPadding}px;
		position: relative;
		z-index: 1;
	}
`;

interface Props {
	children?: ReactNode;
}

export const TabContent = (p: Props) => {
	return <Root className={"TabContent"}>{p.children}</Root>;
};
