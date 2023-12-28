import { CrumbSeparator } from "@/src/common/components/crumb/CrumbSeparator";
import { ReactNode } from "react";

interface Props {
	crumb: ReactNode;
	isLast: boolean;
}

export const CrumbListItem = (p: Props) => {
	return (
		<>
			{p.crumb}
			{!p.isLast && <CrumbSeparator />}
		</>
	);
};
