import { StyleColor } from "@/src/common/style/StyleColor";
import { Stripe } from "@/src/modules/branding/Stripe";
import styled, { css } from "styled-components";

const Root = styled.div<{
	$isFlex?: boolean;
}>`
	& {
		//border-radius: 4px;
		display: flex;
		//flex: 1;
		flex-direction: column;
		gap: 2px;
		//opacity: 0.3;
		//padding: 12px;
		//margin-bottom: 240px;
		${(p) => {
			if (p.$isFlex) {
				return css`
					flex: 1;
				`;
			}
			return "";
		}}
	}
`;

interface Props {
	isFlex?: boolean;
	size?: number;
}

export const Stripes = (p: Props) => {
	return (
		<Root $isFlex={p.isFlex}>
			{/*<Stripe color={StyleColor.Border} />*/}
			<Stripe size={p.size} color={StyleColor.Green} />
			<Stripe size={p.size} color={StyleColor.Yellow} />
			<Stripe size={p.size} color={StyleColor.Red} />
		</Root>
	);
};
