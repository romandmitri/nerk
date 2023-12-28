import { StyleColor } from "@/src/common/style/StyleColor";

type Color = StyleColor | string;

export enum BadgeColor {
	Default = "default",
}

export interface BadgeColorInfo {
	Color: BadgeColor;

	Background: Color;
	Border: Color;
	Text: Color;
}

const infoMap = new Map<BadgeColor, BadgeColorInfo>();
const infoList: BadgeColorInfo[] = [
	{
		Color: BadgeColor.Default,
		Background: StyleColor.Background,
		Border: StyleColor.Border,
		Text: StyleColor.Text,
	},
];

infoList.forEach((info) => infoMap.set(info.Color, info));

export const getBadgeColorInfo = (c: BadgeColor): BadgeColorInfo => {
	return infoMap.get(c) as BadgeColorInfo;
};
