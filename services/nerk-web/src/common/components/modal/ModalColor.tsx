import { ButtonColor } from "@/src/common/components/button/ButtonColor";
import { StyleColor } from "@/src/common/style/StyleColor";
import { css, CSSProp } from "styled-components";

export enum ModalColor {
	Default = "default",

	Primary = "primary",

	Green = "green", // add
	Yellow = "yellow", // edit
	Red = "red", // delete
}

export interface ModalColorInfo {
	Color: ModalColor;
	Header?: CSSProp;
	Button?: ButtonColor;
}

const infoMap = new Map<ModalColor, ModalColorInfo>();
const infoList: ModalColorInfo[] = [
	{
		Color: ModalColor.Default,
		Header: css`
			background: ${StyleColor.Text};
		`,
		Button: ButtonColor.Text,
	},
	{
		Color: ModalColor.Primary,
		Header: css`
			background: ${StyleColor.Blue};
		`,
		Button: ButtonColor.TextPrimary,
	},
	{
		Color: ModalColor.Green,
		Header: css`
			background: ${StyleColor.Green};
		`,
		Button: ButtonColor.TextGreen,
	},
	{
		Color: ModalColor.Yellow,
		Header: css`
			background: ${StyleColor.Yellow};
			//color: ${StyleColor.Text};
		`,
		Button: ButtonColor.TextGreen,
	},
	{
		Color: ModalColor.Red,
		Header: css`
			background: ${StyleColor.Red};
		`,
		Button: ButtonColor.TextRed,
	},
];

infoList.forEach((info) => infoMap.set(info.Color, info));

export const getModalColorInfo = (c: ModalColor): ModalColorInfo => {
	return infoMap.get(c) as ModalColorInfo;
};
