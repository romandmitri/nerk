import { ReactNode } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		align-items: center;
		display: flex;
		flex-direction: column;
		justify-content: center;
		gap: 4px;
	}
`;

interface Props {
	children: ReactNode;
}

export const GridCenter = (p: Props) => {
	return <Root>{p.children}</Root>;
};
