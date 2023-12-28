import { StyleColor } from "@/src/common/style/StyleColor";
import { Stripe } from "@/src/modules/branding/Stripe";
import styled from "styled-components";

const Root = styled.div`
	& {
		//border-bottom: 1px dashed ${StyleColor.Border};
		//border-bottom: 2px solid ${StyleColor.Red};
		margin: 4px 0;
		opacity: 0.5;
	}
`;

interface Props {}

export const LayoutDivider = (p: Props) => {
	return (
		<Root>
			{/*<Stripe size={1} color={StyleColor.Border} />*/}
			<Stripe size={1} color={StyleColor.Border} />
		</Root>
	);
};
