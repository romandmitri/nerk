import { LayoutAuthenticated } from "@/src/modules/layout/LayoutAuthenticated";
import { LayoutBasic } from "@/src/modules/layout/LayoutBasic";
import { CurrentUserContext } from "@/src/modules/user/context/CurrentUserProvider";
import { ReactNode, useContext } from "react";

interface Props {
	title?: string[];
	headerLeft?: ReactNode;
	headerCenter?: ReactNode;
	headerRight?: ReactNode;
	children?: ReactNode;
}

export const LayoutDynamic = (p: Props) => {
	const uc = useContext(CurrentUserContext);

	return (
		<>
			{!uc.IsAuthenticated && (
				<LayoutBasic
					//
					title={p.title}
					headerLeft={p.headerLeft}
					headerCenter={p.headerCenter}
					headerRight={p.headerRight}
				>
					{p.children}
				</LayoutBasic>
			)}
			{uc.IsAuthenticated && (
				<LayoutAuthenticated
					//
					title={p.title}
					headerLeft={p.headerLeft}
					headerCenter={p.headerCenter}
					headerRight={p.headerRight}
				>
					{p.children}
				</LayoutAuthenticated>
			)}
		</>
	);
};
