import { Spacer } from "@/src/common/components/layout/Spacer";
import { StyleColor } from "@/src/common/style/StyleColor";
import { StyleCommon } from "@/src/common/style/StyleCommon";
import { ButtonLanguage } from "@/src/modules/layout/components/header/button/ButtonLanguage";
import { ButtonListNavigation } from "@/src/modules/layout/components/header/button/ButtonListNavigation";
import { ButtonLogo } from "@/src/modules/layout/components/header/button/ButtonLogo";
import { ReactNode } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		//border-bottom: 1px solid ${StyleColor.Border};
		display: flex;
		justify-content: center;

		overflow: auto;
		scrollbar-gutter: stable both-edges;

		padding: 4px 0;
	}
`;

const RootWidth = styled.div`
	& {
		${StyleCommon.LayoutWidth};
		align-items: center;
		//border: 1px solid gray;
		//border-bottom: none;
		display: flex;
		flex-direction: row;
		//justify-content: right;
		gap: 8px;
	}
`;

interface Props {
	contentLeft?: ReactNode;
	contentCenter?: ReactNode;
	contentRight?: ReactNode;
}

export const LayoutHeaderBlank = (p: Props) => {
	return (
		<Root>
			<RootWidth>
				{p.contentLeft}
				<ButtonLogo />
				{/*<Logo />*/}
				<ButtonListNavigation />
				{p.contentCenter}
				<Spacer />
				{p.contentRight}
				<ButtonLanguage />
			</RootWidth>
		</Root>
	);
};
