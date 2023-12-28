import styled from "styled-components";
import { ReactNode } from "react";

const Root = styled.div`
	& {
		align-items: center;
		display: flex;
		flex-direction: row;
		gap: 4px;
		justify-content: end;
	}
`;

interface Props {
	children: ReactNode;
}

export const GridRight = (p: Props) => {
	return <Root>{p.children}</Root>;
};
