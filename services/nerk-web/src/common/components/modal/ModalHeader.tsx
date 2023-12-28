import { Symbol, SymbolIcon } from "@/src/common/components/symbol/Symbol";
import { StyleColor } from "@/src/common/style/StyleColor";
import { StyleCommon } from "@/src/common/style/StyleCommon";
import { Stripes } from "@/src/modules/branding/Stripes";
import React, { ReactNode } from "react";
import styled, { CSSProp } from "styled-components";

const Root = styled.div`
	& {
		display: flex;
		flex-direction: column;
		gap: 2px;
		margin: -${StyleCommon.ModalPadding}px;
		margin-bottom: ${StyleCommon.ModalPadding}px;
	}
`;

const RootHeader = styled.div<{
	$css?: CSSProp;
}>`
	& {
		align-items: center;
		background: ${StyleColor.Border};
		//border-top-left-radius: 3px;
		//border-top-right-radius: 3px;
		color: ${StyleColor.TextInverted};
		display: flex;
		flex-direction: row;
		gap: 4px;
		padding: ${StyleCommon.ModalPadding / 2}px ${StyleCommon.ModalPadding}px;

		${(p) => p.$css}
	}
`;

const RootTitle = styled.div`
	& {
		display: flex;
		flex: 1;
		font-weight: normal;
	}
`;

interface Props {
	css?: CSSProp;
	icon?: SymbolIcon;
	title?: ReactNode;
	right?: ReactNode;
}

export const ModalHeader = (p: Props) => {
	const css = p.css;
	return (
		<Root>
			<RootHeader $css={css}>
				<Symbol icon={p.icon} />
				<RootTitle>{p.title}</RootTitle>
				{p.right && <div>{p.right}</div>}
			</RootHeader>
			<Stripes size={2} />
			{/*<Stripe size={2} color={StyleColor.Green} />*/}
			{/*<Stripe size={2} color={StyleColor.Yellow} />*/}
			{/*<Stripe size={2} color={StyleColor.Red} />*/}
		</Root>
	);
};
