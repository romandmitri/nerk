import { StyleColor } from "@/src/common/style/StyleColor";
import { ReactNode } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		//align-items: center;
		color: ${StyleColor.FieldDescription};
		//display: flex;
		//flex-wrap: wrap;
		font-size: 0.8em;
		font-weight: normal;
		margin-bottom: 2px;
		overflow-wrap: break-word;
		white-space: pre-wrap;
	}

	& b {
		font-weight: bold;
	}
`;

interface Props {
	children: ReactNode;
}

export const FieldDescription = (p: Props) => {
	return <Root>{p.children}</Root>;
};
``;
