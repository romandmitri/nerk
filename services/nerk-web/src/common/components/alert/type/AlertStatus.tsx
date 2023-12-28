import { SymbolIcon } from "@/src/common/components/symbol/Symbol";
import { StyleColor } from "@/src/common/style/StyleColor";
import { css, CSSProp } from "styled-components";

export enum AlertStatus {
	Demo = "demo",
	Error = "error",
	Info = "info",
	Success = "success",
	Warning = "warning",
}

export interface AlertStatusInfo {
	Status: AlertStatus;
	Css: CSSProp;
	Icon: SymbolIcon;
	Name: string;
	Timeout: number; // ms
}

const alertStatusInfoMap = new Map<AlertStatus, AlertStatusInfo>();
const alertStatusInfoList: AlertStatusInfo[] = [
	{
		Status: AlertStatus.Demo,
		Css: css`
			& {
				background: ${StyleColor.TipBackground};
				border: 1px solid ${StyleColor.TipBorder};

				color: ${StyleColor.TipBorder};
			}

			& .AlertItem-RootContent {
				color: ${StyleColor.Text};
			}
		`,
		// Icon: "play_circle",
		Icon: "lightbulb",
		Name: "Demo",
		Timeout: 5000,
	},
	{
		Status: AlertStatus.Error,
		Css: css`
			& {
				background: ${StyleColor.Error};
				color: ${StyleColor.TextInverted};
			}
		`,
		Icon: "error",
		Name: "Error",
		Timeout: 20000,
	},
	{
		Status: AlertStatus.Info,
		Css: css`
			& {
				background: ${StyleColor.Info};
				color: ${StyleColor.TextInverted};
			}
		`,
		Icon: "info",
		Name: "Info",
		Timeout: 5000,
	},
	{
		Status: AlertStatus.Success,
		Css: css`
			& {
				background: ${StyleColor.Success};
				color: ${StyleColor.TextInverted};
			}
		`,
		Icon: "check_circle",
		Name: "Success",
		Timeout: 3000,
	},
	{
		Status: AlertStatus.Warning,
		Css: css`
			& {
				background: ${StyleColor.Warning};
				color: ${StyleColor.TextInverted};
			}
		`,
		Icon: "warning",
		Name: "Warning",
		Timeout: 10000,
	},
];
alertStatusInfoList.forEach((info) => alertStatusInfoMap.set(info.Status, info));

export const getAlertStatusInfo = (s: AlertStatus): AlertStatusInfo => {
	const info = alertStatusInfoMap.get(s);
	return (
		info || {
			Status: s,
			Css: css`
				& {
					border-color: ${StyleColor.Border};
				}
			`,
			Icon: "help",
			Name: "status",
			Timeout: 10000,
		}
	);
};

export const getAlertStatusList = (): AlertStatus[] => {
	return alertStatusInfoList.map((s) => s.Status);
};