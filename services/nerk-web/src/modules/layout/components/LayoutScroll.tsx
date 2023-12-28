import { ReactNode } from "react";
import styled, { css } from "styled-components";

const Root = styled.div`
	& {
		flex: 1;
		position: relative;
	}
`;

const RootScroll = styled.div<{
	$isStable?: boolean;
}>`
	& {
		display: flex;
		flex-direction: column;

		position: absolute;
		overflow: auto;

		bottom: 0;
		left: 0;
		right: 0;
		top: 0;

		${(p) =>
			p.$isStable &&
			css`
				scrollbar-gutter: stable;
			`}
	}
`;

interface Props {
	children: ReactNode;
	isScroll?: boolean;
	isStable?: boolean;
}

export const LayoutScroll = (p: Props) => {
	const isScroll = p.isScroll ?? true;
	return (
		<Root>
			{!isScroll && p.children}
			{isScroll && <RootScroll $isStable={p.isStable}>{p.children}</RootScroll>}
		</Root>
	);
};
