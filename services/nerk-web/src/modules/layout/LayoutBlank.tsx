import { StyleColor } from "@/src/common/style/StyleColor";
import { StyleCommon } from "@/src/common/style/StyleCommon";
import { LayoutHeaderBlank } from "@/src/modules/layout/components/header/LayoutHeaderBlank";
import { DocumentTitleParts } from "@/src/modules/layout/context/LayoutProvider";
import { useDocumentTitle } from "@/src/modules/layout/context/useDocumentTitle";
import { ReactNode } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		// background: ${StyleColor.Background};
		overflow: auto;
	}
`;

const RootContent = styled.div`
	& {
	}
`;

const RootContentWidth = styled.div`
	& {
		${StyleCommon.LayoutWidth};
	}
`;

interface Props {
	title?: DocumentTitleParts;
	headerLeft?: ReactNode;
	headerCenter?: ReactNode;
	headerRight?: ReactNode;
	children?: ReactNode;
}

export const LayoutBlank = (p: Props) => {
	useDocumentTitle(p.title);
	return (
		<Root className={"LayoutBlank"}>
			<LayoutHeaderBlank
				//
				contentLeft={p.headerLeft}
				contentCenter={p.headerCenter}
				contentRight={p.headerRight}
			/>
			<RootContent>
				<RootContentWidth>{p.children}</RootContentWidth>
			</RootContent>
		</Root>
	);
};
