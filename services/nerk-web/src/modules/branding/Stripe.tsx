import { StyleColor } from "@/src/common/style/StyleColor";
import styled from "styled-components";

const RootStripe = styled.div`
	& {
		border-bottom: 0 solid transparent;
		//height: 4px;
	}
`;

interface Props {
	color: StyleColor;
	size?: number;
}

export const Stripe = (p: Props) => {
	const size = p.size ?? 2;
	return (
		<RootStripe
			style={{
				borderColor: p.color,
				borderBottomWidth: size,
			}}
		/>
	);
};
