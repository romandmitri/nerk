import { StyleCommon } from "@/src/common/style/StyleCommon";
import { ReactNode } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		align-items: center;
		display: flex;
		flex-direction: row;
		gap: 4px;
		padding: ${StyleCommon.ModalPadding / 4}px 0;
	}
`;

interface Props {
	children?: ReactNode;
}

export const ButtonRow = (p: Props) => {
	if (!p.children) {
		return null;
	}
	return <Root className={"ButtonRow"}>{p.children}</Root>;
};
