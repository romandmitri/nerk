import { TooltipColor } from "@/src/common/components/tooltip/TooltipColor";
import { StyleColor } from "@/src/common/style/StyleColor";
import { css, CSSProp } from "styled-components";

export enum ButtonColor {
	Anchor = "anchor",
	AnchorInverted = "anchor-inverted",

	Blank = "blank",

	SelectDropdown = "select-dropdown",
	SelectItem = "select-item",

	Solid = "solid",
	SolidGreen = "solid-green",
	SolidPrimary = "solid-primary",

	Text = "text",
	TextInverted = "text-inverted",

	TextDim = "text-dim",
	TextPrimary = "text-primary",
	TextGreen = "text-green",
	TextRed = "text-red",
}

export interface ButtonColorInfo {
	Color: ButtonColor;
	ColorTooltip?: TooltipColor;
	CssRest: CSSProp;
	CssActive: CSSProp;
}

const infoMap = new Map<ButtonColor, ButtonColorInfo>();
const infoList: ButtonColorInfo[] = [
	{
		Color: ButtonColor.Anchor,
		CssRest: css`
			background: transparent;
			color: ${StyleColor.Text};
		`,
		CssActive: css`
			color: ${StyleColor.Text};

			& span {
				text-decoration: underline;
			}
		`,
	},
	{
		Color: ButtonColor.AnchorInverted,
		CssRest: css`
			background: transparent;
			color: ${StyleColor.TextInverted};
		`,
		CssActive: css`
			color: ${StyleColor.TextInverted};

			& span {
				text-decoration: underline;
			}
		`,
	},
	{
		Color: ButtonColor.Blank,
		CssRest: css`
			background: transparent;
			color: inherit;
			text-decoration: none;
		`,
		CssActive: css`
			background: transparent;
			color: inherit;
			text-decoration: none;
		`,
	},
	{
		Color: ButtonColor.SelectDropdown,
		CssRest: css`
			background: transparent;
			//border-radius: 0;
			color: ${StyleColor.Text};
			font-weight: lighter;
		`,
		CssActive: css`
			background: ${StyleColor.FieldHighlight};
			border-color: ${StyleColor.FieldBorder};
			background: ${StyleColor.CardActive};
			border-color: ${StyleColor.CardBorder};
			color: ${StyleColor.Text};
		`,
	},
	{
		Color: ButtonColor.SelectItem,
		CssRest: css`
			background: transparent;
			border-radius: 0;
			color: ${StyleColor.Text};
			//font-weight: lighter;
		`,
		CssActive: css`
			background: ${StyleColor.FieldHighlight};
			color: ${StyleColor.Text};
		`,
	},
	{
		Color: ButtonColor.Solid,
		// ColorTooltip: TooltipColor.Default,
		CssRest: css`
			background: ${StyleColor.Text};
			color: ${StyleColor.TextInverted};
		`,
		CssActive: css`
			//background: ${StyleColor.Text};
			// color: ${StyleColor.TextInverted};
			opacity: 0.8;
		`,
	},
	{
		Color: ButtonColor.SolidGreen,
		ColorTooltip: TooltipColor.Green,
		CssRest: css`
			background: ${StyleColor.Green};
			color: ${StyleColor.TextInverted};
		`,
		CssActive: css`
			//background: ${StyleColor.Green};
			// color: ${StyleColor.TextInverted};
			opacity: 0.8;
		`,
	},
	{
		Color: ButtonColor.SolidPrimary,
		ColorTooltip: TooltipColor.Primary,
		CssRest: css`
			background: ${StyleColor.Blue};
			color: ${StyleColor.TextInverted};
		`,
		CssActive: css`
			opacity: 0.8;
		`,
	},
	{
		Color: ButtonColor.Text,
		CssRest: css`
			background: transparent;
			color: ${StyleColor.Text};
		`,
		CssActive: css`
			background: ${StyleColor.Text};
			color: ${StyleColor.TextInverted};
		`,
	},
	{
		Color: ButtonColor.TextInverted,
		CssRest: css`
			background: transparent;
			color: ${StyleColor.TextInverted};

			&.disabled {
				opacity: 1;
			}
		`,
		CssActive: css`
			background: ${StyleColor.TextInverted};
			color: ${StyleColor.Text};
		`,
	},
	{
		Color: ButtonColor.TextDim,
		CssRest: css`
			background: transparent;
			color: ${StyleColor.TextDim};
		`,
		CssActive: css`
			background: ${StyleColor.TextInverted};
			//border-color: ${StyleColor.TextDim};
			color: ${StyleColor.Text};
		`,
	},
	{
		Color: ButtonColor.TextPrimary,
		ColorTooltip: TooltipColor.Primary,
		CssRest: css`
			background: transparent;
			color: ${StyleColor.Blue};
		`,
		CssActive: css`
			background: ${StyleColor.Blue};
			color: ${StyleColor.TextInverted};
		`,
	},
	{
		Color: ButtonColor.TextGreen,
		ColorTooltip: TooltipColor.Green,
		CssRest: css`
			background: transparent;
			color: ${StyleColor.Green};
		`,
		CssActive: css`
			background: ${StyleColor.Green};
			color: ${StyleColor.TextInverted};
		`,
	},
	{
		Color: ButtonColor.TextRed,
		ColorTooltip: TooltipColor.Red,
		CssRest: css`
			background: transparent;
			color: ${StyleColor.Red};
		`,
		CssActive: css`
			background: ${StyleColor.Red};
			color: ${StyleColor.TextInverted};
		`,
	},
];

infoList.forEach((info) => infoMap.set(info.Color, info));

export const getButtonColorInfo = (c: ButtonColor): ButtonColorInfo => {
	return infoMap.get(c) as ButtonColorInfo;
};
