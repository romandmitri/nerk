import { StyleColor } from "@/src/common/style/StyleColor";
import { css, CSSProp } from "styled-components";

export enum TooltipColor {
	Default = "default",

	Primary = "primary",

	Green = "green",
	Red = "red",

	// Status.
	Warning = "warning",
	Error = "error",
}

export interface TooltipColorInfo {
	Color: TooltipColor;
	Css: CSSProp;
}

const infoMap = new Map<TooltipColor, TooltipColorInfo>();
const infoList: TooltipColorInfo[] = [
	{
		Color: TooltipColor.Default,
		Css: css`
			background: ${StyleColor.Text};
			color: ${StyleColor.TextInverted};
		`,
	},
	{
		Color: TooltipColor.Primary,
		Css: css`
			background: ${StyleColor.Blue};
			color: ${StyleColor.TextInverted};
		`,
	},
	{
		Color: TooltipColor.Green,
		Css: css`
			background: ${StyleColor.Green};
			color: ${StyleColor.TextInverted};
		`,
	},
	{
		Color: TooltipColor.Red,
		Css: css`
			background: ${StyleColor.Red};
			color: ${StyleColor.TextInverted};
		`,
	},
	{
		Color: TooltipColor.Warning,
		Css: css`
			background: ${StyleColor.Warning};
			color: ${StyleColor.TextInverted};
			//background: ${StyleColor.FieldHighlight};
			//color: ${StyleColor.Text};
		`,
	},
	{
		Color: TooltipColor.Error,
		Css: css`
			background: ${StyleColor.Error};
			color: ${StyleColor.TextInverted};
		`,
	},
];

infoList.forEach((info) => infoMap.set(info.Color, info));

export const getTooltipColorInfo = (c: TooltipColor): TooltipColorInfo => {
	return infoMap.get(c) as TooltipColorInfo;
};
