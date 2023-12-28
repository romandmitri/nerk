import { LayoutDivider } from "@/src/modules/layout/components/LayoutDivider";
import { LayoutToolbar, LayoutToolbarWithHover } from "@/src/modules/layout/components/LayoutToolbar";
import { ReactNode } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
	}
`;

const RootHeader = styled.div`
	& {
		align-items: center;
		display: flex;
		flex-direction: row;
		justify-content: space-between;
	}
`;

const RootTitle = styled.h3`
	& {
		font-weight: lighter;
	}
`;

const RootToolbar = LayoutToolbarWithHover(RootHeader);

interface Props {
	title?: ReactNode;
	toolbar?: ReactNode;
}

export const CardListHeader = (p: Props) => {
	const isEmpty = !p.title && !p.toolbar;
	if (isEmpty) {
		return null;
	}
	return (
		<Root>
			<RootHeader>
				{p.title && <RootTitle>{p.title}</RootTitle>}
				{p.toolbar && <LayoutToolbar>{p.toolbar}</LayoutToolbar>}
			</RootHeader>
			<LayoutDivider />
			{/*<LayoutDividerStripes />*/}
		</Root>
	);
};
