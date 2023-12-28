import { ButtonColor } from "@/src/common/components/button/ButtonColor";
import { StyleContext } from "@/src/common/style/StyleProvider";
import { AppRouterContext } from "@/src/entry/router/AppRouterProvider";
import { useContext } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		align-items: center;
		display: flex;
		flex-direction: row;
		gap: 4px;
	}
`;

interface Props {}

export const ButtonListNavigation = (p: Props) => {
	const rc = useContext(AppRouterContext);
	const st = useContext(StyleContext);

	const routeKey = rc.RouteInfo.RouteKey;

	const color = ButtonColor.Text;
	const isActive = false;

	return <Root></Root>;
};
