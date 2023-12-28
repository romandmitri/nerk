import { Config } from "@/src/common/config/Config";
import { getParamString } from "@/src/common/utility/param/Param";
import { AppRoot } from "@/src/entry/App";
import { RouterRedirect } from "@/src/entry/router/AppRouterRedirect";
import { LayoutHome } from "@/src/modules/layout/LayoutHome";
import { LayoutNotFound } from "@/src/modules/layout/LayoutNotFound";
import { LayoutNetworkInput } from "@/src/modules/network/layout/LayoutNetworkInput";
import { ComponentType } from "react";
import { RouteObject, RouterProvider } from "react-router";
import { createBrowserRouter } from "react-router-dom";

export enum RouteKey {
	Home = "home",

	NetworkInput = "network-input",

	NotFound = "not-found",
}

export type RouteInfo<K = RouteKey> = {
	RouteKey: K;
	Component: ComponentType<RouteLayoutProps>;
	IsUserRedirect?: boolean;
	IsUserRequired?: boolean;
	PathMatch: string;
	PathTo: PathToFunction;
} & RouteKeyInfo;

type RouteKeyInfo =
	| { RouteKey: RouteKey.Home; PathTo: PathToFunction<undefined> }
	| { RouteKey: RouteKey.NetworkInput; PathTo: PathToFunction<PathToNetworkInput> }
	| { RouteKey: RouteKey.NotFound; PathTo: PathToFunction<undefined> };

// TODO: reidenzon - Figure out a way to avoid duplication!
type getPathToInterface = {
	(k: RouteKey.Home): string;
	(k: RouteKey.NetworkInput, p: PathToNetworkInput): string;
	(k: RouteKey.NotFound): string;
};

export const getPathTo: getPathToInterface = (k: RouteKey, p?: PathToProps): string => getRouteInfo(k).PathTo(p);

export interface RouteLayoutProps {}

interface PathToFunction<Props = PathToProps> {
	(p?: Props): string;
}

type PathToProps = any | undefined;

export interface PathToNetworkInput {}

const routeInfoMap = new Map<RouteKey, RouteInfo>();
const routeInfoList: RouteInfo[] = [
	{
		RouteKey: RouteKey.Home,
		Component: LayoutHome,
		IsUserRequired: true,
		PathMatch: "/",
		PathTo: () => "/",
	},
	{
		RouteKey: RouteKey.NetworkInput,
		Component: LayoutNetworkInput,
		// IsUserRequired: true,
		PathMatch: "/network-input",
		PathTo: (p: PathToNetworkInput) => getParamString("/network-input", {}),
	},
	{
		RouteKey: RouteKey.NotFound,
		Component: LayoutNotFound,
		PathMatch: "*",
		PathTo: () => "/not-found",
	},
];

routeInfoList.forEach((info) => routeInfoMap.set(info.RouteKey, info));

/** @deprecated TODO: reidenzon - Use {@link getPathTo} instead! */
export const getRouteInfo = (k: RouteKey): RouteInfo => routeInfoMap.get(k) as RouteInfo;

interface Props {}

export const AppRouter = (p: Props) => {
	const router = createBrowserRouter(
		[
			{
				path: "/",
				element: <AppRoot />,
				children: routeInfoList.map<RouteObject>((info) => {
					return {
						path: info.PathMatch,
						element: (
							<RouterRedirect info={info}>
								<info.Component />
							</RouterRedirect>
						),
					};
				}),
			},
		],
		{
			basename: Config.UrlPath,
		},
	);
	return <RouterProvider router={router} />;
};
