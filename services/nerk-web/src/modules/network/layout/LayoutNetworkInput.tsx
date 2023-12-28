import { RouteLayoutProps } from "@/src/entry/router/AppRouter";
import { LayoutBasic } from "@/src/modules/layout/LayoutBasic";
import { Mnist02Input } from "@/src/modules/network/layout/network-input/Mnist02Input";
import styled from "styled-components";

const Root = styled.div`
	& {
		//align-items: center;
		display: flex;
		flex-direction: column;
		gap: 8px;
		//justify-content: center;
		padding: 24px;
	}
`;

export const LayoutNetworkInput = (p: RouteLayoutProps) => {
	return (
		<LayoutBasic title={["Network", "Input"]}>
			<Root>
				{/*<h1>Networks...</h1>*/}
				<Mnist02Input />
			</Root>
		</LayoutBasic>
	);
};
