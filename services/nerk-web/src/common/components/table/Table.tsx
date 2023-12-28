import { StyleColor } from "@/src/common/style/StyleColor";
import { StyleCommon } from "@/src/common/style/StyleCommon";
import { Stripes } from "@/src/modules/branding/Stripes";
import { LayoutScroll } from "@/src/modules/layout/components/LayoutScroll";
import { ReactNode } from "react";
import styled, { css, CSSProp } from "styled-components";

const RootTable = styled.div`
	& {
		border-radius: 4px;
		display: flex;
		flex-direction: column;
		flex: 1;
		//padding: 4px 0;
	}
`;

const RootHead = styled.div<{
	$css?: CSSProp;
	$isScroll: boolean;
}>`
	& {
		align-items: stretch;
		display: flex;
		flex-direction: row;
	}

	${(p) => {
		if (p.$isScroll) {
			return css`
				overflow-y: auto;
				scrollbar-gutter: stable;
			`;
		}
		return "";
	}}

	${(p) => p.$css}
`;

const RootHeadCell = styled.div<{
	$cssCell?: CSSProp;
	$cssColumn?: CSSProp;
}>`
	& {
		display: flex;
		flex: 1;
	}

	${RootTable}.border & {
		border-bottom: 2px solid ${StyleColor.Border};
		border-left: 1px solid ${StyleColor.BorderDim};
		padding: 0 4px;
	}

	${RootTable}.border &:first-child {
		border-left: 1px solid transparent;
	}

	${RootTable}.border &:last-child {
		border-right-color: transparent;
	}

	& {
		${(p) => p.$cssCell}
		${(p) => p.$cssColumn}
	}
`;

const RootBody = styled.div`
	& {
		display: flex;
		flex: 1;
		flex-direction: column;
	}
`;

const RootRowEmpty = styled.div`
	& {
		margin: ${StyleCommon.ModalPadding / 2}px 0;
	}
`;

const RootRow = styled.div<{
	$css?: CSSProp;
}>`
	& {
		align-items: stretch;
		display: flex;
		flex-direction: row;
	}

	&:hover {
	}

	${(p) => p.$css}
`;

const RootRowCell = styled.div<{
	$cssCell?: CSSProp;
	$cssColumn?: CSSProp;
}>`
	& {
		display: flex;
		flex: 1;
	}

	${RootTable}.border & {
		border-bottom: 1px solid ${StyleColor.BorderDim};
		border-left: 1px solid ${StyleColor.BorderDim};
		padding: 0 4px;
	}

	${RootTable}.border &:first-child {
		border-left-color: transparent;
	}

	${RootTable}.border &:last-child {
		border-right-color: transparent;
	}

	${RootTable}.border ${RootRow}:last-child & {
		border-bottom-color: transparent;
	}

	& {
		${(p) => p.$cssCell}
		${(p) => p.$cssColumn}
	}
`;

interface Props<Row> {
	cssHead?: CSSProp;
	cssHeadCell?: CSSProp;
	cssRow?: CSSProp;
	cssRowCell?: CSSProp;

	columns: TableColumn<Row>[];

	empty?: ReactNode;

	isBorder?: boolean;
	isScroll?: boolean;
	isStripe?: boolean;

	rowKey: (r: Row) => string;
	rows: Row[];
}

export const Table = <Row extends TableRow>(p: Props<Row>) => {
	const isBorder = p.isBorder ?? false;
	const isScroll = p.isScroll ?? true;
	return (
		<RootTable className={`Table ${isBorder && "border"}`}>
			<RootHead $css={p.cssHead} $isScroll={isScroll}>
				{p.columns.map((c, cIndex) => {
					return (
						<RootHeadCell
							//
							key={cIndex}
							$cssCell={p.cssHeadCell}
							$cssColumn={c.css}
						>
							{c.header()}
						</RootHeadCell>
					);
				})}
			</RootHead>
			{p.isStripe && <Stripes size={2} />}
			{p.empty && <RootRowEmpty>{p.empty}</RootRowEmpty>}
			<LayoutScroll isScroll={isScroll} isStable>
				<RootBody>
					{p.rows.map((r, rIndex) => {
						const key = p.rowKey(r);
						return (
							<RootRow key={key} $css={p.cssRow}>
								{p.columns.map((c, cIndex) => {
									return (
										<RootRowCell
											//
											key={key + cIndex}
											$cssCell={p.cssRowCell}
											$cssColumn={c.css}
										>
											{c.cell(r, rIndex)}
										</RootRowCell>
									);
								})}
							</RootRow>
						);
					})}
				</RootBody>
			</LayoutScroll>
		</RootTable>
	);
};

export interface TableColumn<Row> {
	header: () => ReactNode;
	cell: (row: Row, rowIndex: number) => ReactNode;
	css?: CSSProp;
}

export interface TableRow {}
