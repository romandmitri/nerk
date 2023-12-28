import { TabSeparator } from "@/src/common/components/tab/TabSeparator";
import { ReactNode } from "react";

interface Props {
	isFirst: boolean;
	child: ReactNode;
}

export const TabHeaderItem = (p: Props) => {
	return (
		<>
			{!p.isFirst && <TabSeparator />}
			{p.child}
		</>
	);
};
