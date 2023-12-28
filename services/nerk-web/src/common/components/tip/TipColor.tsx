import { StyleColor } from "@/src/common/style/StyleColor";
import { StyleCommon } from "@/src/common/style/StyleCommon";
import { css, CSSProp } from "styled-components";

export enum TipColor {
	Default = "default",
	Demo = "demo",
	Empty = "empty",
}

export interface TipColorInfo {
	Color: TipColor;
	CssBox: CSSProp;
	CssHeader: CSSProp;
}

const infoMap = new Map<TipColor, TipColorInfo>();
const infoList: TipColorInfo[] = [
	{
		Color: TipColor.Default,
		CssBox: css`
			background: ${StyleColor.TipBackground};
			color: ${StyleColor.Text};
			border: 1px solid ${StyleColor.TipBorder};
			padding: ${StyleCommon.ModalPadding}px;
		`,
		CssHeader: css`
			color: ${StyleColor.TipBorder};
			margin-bottom: ${StyleCommon.ModalPadding}px;
		`,
	},
	{
		Color: TipColor.Demo,
		CssBox: css`
			background: ${StyleColor.TipBackground};
			border: 1px solid ${StyleColor.TipBorder};
			color: ${StyleColor.Text};
			font-size: 0.8em;
			padding: ${StyleCommon.ModalPadding / 2}px;
		`,
		CssHeader: css`
			color: ${StyleColor.TipBorder};
			font-size: inherit;
			font-weight: bold;
		`,
	},
	{
		Color: TipColor.Empty,
		CssBox: css`
			background: ${StyleColor.TipBackground};
			color: ${StyleColor.Text};
			border: 1px dashed ${StyleColor.TipBorder};
			padding: ${StyleCommon.ModalPadding}px;
		`,
		CssHeader: css`
			color: ${StyleColor.TipBorder};
			margin-bottom: ${StyleCommon.ModalPadding}px;
		`,
	},
];

infoList.forEach((info) => infoMap.set(info.Color, info));

export const getTipColorInfo = (c: TipColor): TipColorInfo => {
	return infoMap.get(c) as TipColorInfo;
};
