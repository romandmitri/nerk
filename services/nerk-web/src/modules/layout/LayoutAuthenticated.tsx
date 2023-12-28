import { StyleColor } from "@/src/common/style/StyleColor";
import { StyleCommon } from "@/src/common/style/StyleCommon";
import { LayoutHeaderAuthenticated } from "@/src/modules/layout/components/header/LayoutHeaderAuthenticated";
import { LayoutFooter } from "@/src/modules/layout/components/LayoutFooter";
import { DocumentTitleParts } from "@/src/modules/layout/context/LayoutProvider";
import { useDocumentTitle } from "@/src/modules/layout/context/useDocumentTitle";
import { ReactNode } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		background: ${StyleColor.Background};
		display: flex;
		flex: 1;
		flex-direction: column;
		overflow: hidden;
	}
`;

const RootContent = styled.div`
	& {
		align-items: center;
		display: flex;
		flex: 1;
		flex-direction: column;
		overflow: auto;
		scrollbar-gutter: stable both-edges;
	}
`;

const RootContentWidth = styled.div`
	& {
		${StyleCommon.LayoutWidth};
		display: flex;
		flex: 1;
		flex-direction: column;
	}
`;

interface Props {
	isLogo?: boolean;
	title?: DocumentTitleParts;
	headerLeft?: ReactNode;
	headerCenter?: ReactNode;
	headerRight?: ReactNode;
	footerLeft?: ReactNode;
	footerRight?: ReactNode;
	children?: ReactNode;
}

export const LayoutAuthenticated = (p: Props) => {
	useDocumentTitle(p.title);
	return (
		<Root>
			<LayoutHeaderAuthenticated
				//
				isLogo={p.isLogo}
				contentLeft={p.headerLeft}
				contentCenter={p.headerCenter}
				contentRight={p.headerRight}
			/>
			<RootContent>
				<RootContentWidth>{p.children}</RootContentWidth>
			</RootContent>
			<LayoutFooter contentLeft={p.footerLeft} contentRight={p.footerRight} />
		</Root>
	);
};
