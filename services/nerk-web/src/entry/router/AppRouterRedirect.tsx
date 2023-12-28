import { getPathTo, RouteInfo, RouteKey } from "@/src/entry/router/AppRouter";
import { AppRouterProvider } from "@/src/entry/router/AppRouterProvider";
import { CurrentUserContext } from "@/src/modules/user/context/CurrentUserProvider";
import { CurrentUserStateAuthenticatedForSure, CurrentUserStateAuthenticatedMaybe } from "@/src/modules/user/context/CurrentUserState";
import { ReactNode, useContext } from "react";
import { Navigate } from "react-router";

const useRedirect = (info: RouteInfo): string | undefined => {
	const uc = useContext(CurrentUserContext);
	if (info.IsUserRequired) {
		if (CurrentUserStateAuthenticatedMaybe.includes(uc.UserState)) {
			// TODO: reidenzon - Confirm permissions/actions to view.
		} else {
			// TODO: Reidenzon - Do this!
			return;
			// return getPathTo(RouteKey.UserLogin);
		}
	}
	if (info.IsUserRedirect) {
		if (CurrentUserStateAuthenticatedForSure.includes(uc.UserState)) {
			return getPathTo(RouteKey.Home);
		}
	}
	return;
};

interface Props {
	children: ReactNode;
	info: RouteInfo;
}

export const RouterRedirect = (p: Props) => {
	const info = p.info;
	const pathTo = useRedirect(info);
	if (pathTo) {
		return <Navigate to={pathTo} replace />;
	}
	return <AppRouterProvider info={info}>{p.children}</AppRouterProvider>;
};
