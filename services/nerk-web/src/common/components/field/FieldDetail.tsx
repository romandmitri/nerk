import { StyleColor } from "@/src/common/style/StyleColor";
import { ReactNode } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		align-items: baseline;
		display: flex;
		flex-direction: row;
		gap: 12px;
	}
`;

const RootLabel = styled.div`
	& {
		//color: ${StyleColor.TextDim};
		//font-size: 0.8em;
		opacity: 0.8;
		//white-space: nowrap;
	}
`;
const RootContent = styled.div`
	& {
		text-align: left;
	}
`;

interface Props {
	label?: ReactNode;
	children: ReactNode;
}

export const FieldDetail = (p: Props) => {
	return (
		<>
			<RootLabel>{p.label}</RootLabel>
			<RootContent>{p.children}</RootContent>
		</>
	);
};
