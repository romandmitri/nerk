import styled from "styled-components";
import { ReactNode } from "react";

const Root = styled.div<{ $ratio: number }>`
	& {
		align-items: center;
		aspect-ratio: ${(p) => p.$ratio};
		display: flex;
		flex-direction: column;
		flex: 1;
		justify-content: center;
	}
`;

interface Props {
	children: ReactNode;
	ratio: number;
}

export const Placeholder = (p: Props) => {
	return <Root $ratio={p.ratio}>{p.children}</Root>;
};
