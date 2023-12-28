import { Symbol } from "@/src/common/components/symbol/Symbol";
import { StyleColor } from "@/src/common/style/StyleColor";
import { StyleContext } from "@/src/common/style/StyleProvider";
import { useContext } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		opacity: 0.25;
	}
`;

interface Props {}

export const CrumbSeparator = (p: Props) => {
	const st = useContext(StyleContext);
	const color = st.IsInverted ? StyleColor.TextInverted : StyleColor.Text;
	// return <Root>{"/"}</Root>;
	if (true) {
		return null;
	}
	return (
		<Root>
			<Symbol
				//
				color={color}
				// icon={"arrow_forward_ios"}
				icon={"chevron_right"}
			/>
		</Root>
	);
};
