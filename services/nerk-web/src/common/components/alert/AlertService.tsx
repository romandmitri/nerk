import { AlertItemContentConstruction } from "@/src/common/components/alert/component/AlertItemContentConstruction";
import { AlertList } from "@/src/common/components/alert/component/AlertList";
import { AlertInstruction } from "@/src/common/components/alert/type/AlertInstruction";
import { AlertStatus } from "@/src/common/components/alert/type/AlertStatus";
import { generateGuid, GUID } from "@/src/common/utility/guid/GUID";
import { consoleLog } from "@/src/common/utility/log/Log";
import React, { ReactNode } from "react";
import { createRoot } from "react-dom/client";

const rootElement = document.createElement("div");
rootElement.className = "AlertList";
document.body.appendChild(rootElement);
const root = createRoot(rootElement);

let items: AlertInstruction[] = [];

export const doAlert = (a: AlertInstruction) => {
	consoleLog("doAlert...", a);
	items = [
		...items,
		{
			guid: generateGuid(),
			status: a.status,
			display: a.display,
			content: a.content,
		},
	];
	Render();
};

export const doAlertConstruction = (c?: ReactNode) => {
	doAlert({
		status: AlertStatus.Warning,
		content: <AlertItemContentConstruction title={"Construction..."}>{c}</AlertItemContentConstruction>,
	});
};

export const doAlertDemo = (c: ReactNode) => doAlert({ status: AlertStatus.Demo, content: c });
export const doAlertError = (c: ReactNode) => doAlert({ status: AlertStatus.Error, content: c });
export const doAlertInfo = (c: ReactNode) => doAlert({ status: AlertStatus.Info, content: c });
export const doAlertSuccess = (c: ReactNode) => doAlert({ status: AlertStatus.Success, content: c });
export const doAlertWarning = (c: ReactNode) => doAlert({ status: AlertStatus.Warning, content: c });

const handleItemClose = (guid: GUID) => {
	items = items.filter((item) => item.guid != guid);
	Render();
};

const Render = () => {
	// TODO: reidenzon - Need an AlertProvider to maintain hooks inside route context!
	root.render(<AlertList items={items} onItemClose={handleItemClose} />);
};
