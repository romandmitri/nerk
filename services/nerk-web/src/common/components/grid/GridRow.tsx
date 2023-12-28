import { ReactNode } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		align-items: center;
		display: flex;
		flex-direction: row;
		gap: 4px;
	}
`;

interface Props {
	children?: ReactNode;
}

export const GridRow = (p: Props) => {
	if (!p.children) {
		return null;
	}
	return <Root>{p.children}</Root>;
};
