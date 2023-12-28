import { getPathTo, RouteKey, RouteLayoutProps } from "@/src/entry/router/AppRouter";
import { Navigate } from "react-router";

export const LayoutHome = (p: RouteLayoutProps) => {
	return <Navigate to={getPathTo(RouteKey.NetworkInput, {})} replace />;
};
