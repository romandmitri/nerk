import { Spacer } from "@/src/common/components/layout/Spacer";
import { LayoutToolbar } from "@/src/modules/layout/components/LayoutToolbar";
import { ReactNode } from "react";
import styled from "styled-components";

const Root = styled.header`
	& {
		display: flex;
		flex-direction: column;
		//margin: 12px 0;
		padding: 4px 0;
	}
`;

const RootHeader = styled.div`
	& {
		align-items: start;
		display: flex;
		flex-direction: row;
		gap: 4px;
	}
`;

const RootTitle = styled.h1`
	& {
	}
`;
const RootDescription = styled.p`
	& {
	}
`;

interface Props {
	title?: ReactNode;
	description?: ReactNode;
	toolbar?: ReactNode;
}

export const LayoutTitle = (p: Props) => {
	const isHeader = Boolean(p.title) || Boolean(p.description) || Boolean(p.toolbar);
	if (!isHeader) {
		return null;
	}
	return (
		<Root>
			<RootHeader>
				{p.title && <RootTitle>{p.title}</RootTitle>}
				<Spacer />
				{p.toolbar && <LayoutToolbar>{p.toolbar}</LayoutToolbar>}
			</RootHeader>
			{p.description && <RootDescription>{p.description}</RootDescription>}
		</Root>
	);
};
