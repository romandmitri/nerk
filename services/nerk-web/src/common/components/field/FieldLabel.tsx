import { StyleColor } from "@/src/common/style/StyleColor";
import { ReactNode } from "react";
import styled from "styled-components";

const Root = styled.label`
	& {
		align-items: center;
		color: ${StyleColor.FieldLabel};
		cursor: inherit;
		display: flex;
		flex-direction: row;
		font-size: 0.8em;
		//font-size: 1.2em;
		font-weight: normal;
		//font-weight: bold;
		//text-transform: uppercase;
	}
`;

interface Props {
	children: ReactNode;
}

export const FieldLabel = (p: Props) => {
	return <Root>{p.children}</Root>;
};
