import { RouteInfo } from "@/src/entry/router/AppRouter";
import { createContext, ReactNode } from "react";

export interface AppRouterContextInterface {
	RouteInfo: RouteInfo;
}

export const AppRouterContext = createContext<AppRouterContextInterface>({
	RouteInfo: {} as RouteInfo,
});

interface Props {
	children: ReactNode;
	info: RouteInfo;
}

export const AppRouterProvider = (p: Props) => {
	const info = p.info;
	const context: AppRouterContextInterface = {
		RouteInfo: info,
	};
	return <AppRouterContext.Provider value={context}>{p.children}</AppRouterContext.Provider>;
};
