import { Symbol, SymbolIcon } from "@/src/common/components/symbol/Symbol";
import { getTipColorInfo, TipColor } from "@/src/common/components/tip/TipColor";
import { ReactNode } from "react";
import styled, { CSSProp } from "styled-components";

const Root = styled.div`
	& {
		//align-items: center;
		display: flex;
		//flex: 1;
		//flex: 0.5;
		flex-direction: column;
		justify-content: center;
		gap: 0.5em;
		//text-align: center;
	}
`;

const RootBox = styled.div<{
	$css?: CSSProp;
}>`
	& {
		align-items: start;
		border-radius: 4px;
		display: flex;
		//flex: 1;
		flex-direction: row;
		gap: 4px;
		overflow: hidden;
	}

	${(p) => p.$css}
`;

const RootBoxColumn = styled.div`
	& {
		align-items: stretch;
		display: flex;
		flex: 1;
		flex-direction: column;
		gap: 4px;
	}
`;

const RootHeader = styled.h3<{
	$css?: CSSProp;
}>`
	& {
		align-items: center;
		display: flex;
		flex-direction: row;
		gap: 0.5ch;
	}

	${(p) => p.$css}
`;

const RootContent = styled.div`
	& {
		display: flex;
		flex-direction: column;
		gap: 0.5em;
		white-space: pre-wrap;
	}
`;

const RootFooter = styled.div`
	& {
		align-items: center;
		display: flex;
		flex-direction: row;
		justify-content: end;
		gap: 1ch;
	}
`;

interface Props {
	color?: TipColor;
	iconLeft?: SymbolIcon;
	icon?: SymbolIcon;
	header?: ReactNode;
	content?: ReactNode;
	footer?: ReactNode;
}

export const Tip = (p: Props) => {
	const colorInfo = getTipColorInfo(p.color ?? TipColor.Default);
	return (
		<Root>
			<RootBox $css={colorInfo.CssBox}>
				{p.iconLeft && (
					<RootHeader $css={colorInfo.CssHeader}>
						<Symbol icon={p.iconLeft} />
					</RootHeader>
				)}
				<RootBoxColumn>
					{p.header && (
						<RootHeader $css={colorInfo.CssHeader}>
							<Symbol icon={p.icon} />
							{p.header}
						</RootHeader>
					)}
					{p.content && <RootContent>{p.content}</RootContent>}
					{p.footer && <RootFooter>{p.footer}</RootFooter>}
				</RootBoxColumn>
			</RootBox>
		</Root>
	);
};
