import { StyleColor } from "@/src/common/style/StyleColor";
import { ReactNode } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		border-color: ${StyleColor.Error};
		color: ${StyleColor.Error};
		font-size: 0.8em;
	}
`;

interface Props {
	error?: ReactNode;
}

export const FieldError = (p: Props) => {
	if (!p.error) {
		return null;
	}
	return <Root>{p.error}</Root>;
};
