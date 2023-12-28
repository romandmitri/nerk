import { Spacer } from "@/src/common/components/layout/Spacer";
import { StyleCommon } from "@/src/common/style/StyleCommon";
import { ReactNode } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		${StyleCommon.Header};

		display: flex;
		//min-height: 3em;
		justify-content: center;

		overflow: auto;
		scrollbar-gutter: stable both-edges;
	}
`;

const RootWidth = styled.div`
	& {
		${StyleCommon.LayoutWidth};
		//align-items: center;
		align-items: stretch;
		display: flex;
		flex-direction: row;
		gap: 8px;
	}
`;

interface Props {
	contentLeft?: ReactNode;
	contentCenter?: ReactNode;
	contentRight?: ReactNode;
}

export const LayoutHeader = (p: Props) => {
	return (
		<Root className={"LayoutHeader"}>
			<RootWidth>
				{/*<RootContent className={"LayoutHeader-RootContentLeft"}>{p.contentLeft}</RootContent>*/}
				{p.contentLeft}
				{p.contentCenter}
				<Spacer />
				{p.contentRight}
			</RootWidth>
		</Root>
	);
};
