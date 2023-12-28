import { Symbol } from "@/src/common/components/symbol/Symbol";
import { ReactNode } from "react";

export enum AlertDisplay {
	Default = "default",
	Muted = "muted",
}

export interface AlertDisplayInfo {
	Display: AlertDisplay;
	Opacity: number;
	Icon?: () => ReactNode;
}

const alertDisplayInfoMap = new Map<AlertDisplay, AlertDisplayInfo>();
const alertDisplayInfoList: AlertDisplayInfo[] = [
	{
		Display: AlertDisplay.Default,
		Opacity: 1,
	},
	{
		Display: AlertDisplay.Muted,
		Opacity: 0.5,
		Icon: () => <Symbol icon={"construction"} />,
	},
];
alertDisplayInfoList.forEach((info) => alertDisplayInfoMap.set(info.Display, info));

export const getAlertDisplayInfo = (d: AlertDisplay): AlertDisplayInfo => {
	const info = alertDisplayInfoMap.get(d);
	return (
		info || {
			Display: d,
			Opacity: 1,
		}
	);
};

export const getAlertDisplayList = (): AlertDisplay[] => {
	return alertDisplayInfoList.map((d) => d.Display);
};
