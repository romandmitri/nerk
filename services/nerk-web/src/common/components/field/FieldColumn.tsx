import { StyleCommon } from "@/src/common/style/StyleCommon";
import { ReactNode } from "react";
import styled, { css } from "styled-components";

const Root = styled.div<{
	$flex?: number;
}>`
	& {
		display: flex;
		flex-direction: column;
		gap: ${StyleCommon.ModalPadding}px;
	}

	${(p) => {
		if (p.$flex) {
			return css`
				& {
					flex: ${p.$flex};
				}
			`;
		}
		return "";
	}};
`;

interface Props {
	children: ReactNode;
	flex?: number;
}

export const FieldColumn = (p: Props) => {
	return <Root $flex={p.flex}>{p.children}</Root>;
};
