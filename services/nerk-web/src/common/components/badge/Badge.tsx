import { BadgeColor, BadgeColorInfo, getBadgeColorInfo } from "@/src/common/components/badge/BadgeColor";
import { StyleColor } from "@/src/common/style/StyleColor";
import { ReactNode } from "react";
import styled from "styled-components";

const Root = styled.div<{ $info: BadgeColorInfo }>`
	& {
		align-items: start;
		background: ${(p) => p.$info.Background};
		border: 1px solid ${(p) => p.$info.Border};
		border-radius: 4px;
		display: flex;
		flex-direction: row;
		font-size: 0.8em;

		gap: 4px;
		padding: 0 2px;
		//padding: 2px 4px;
	}

	& svg {
		font-size: 14px;
	}
`;

const RootHint = styled.div`
	& {
		color: ${StyleColor.TextDim};
		//font-size: 0.8em;
		//font-weight: bolder;
		white-space: nowrap;
	}
`;

const RootContent = styled.div<{ $info: BadgeColorInfo }>`
	& {
		align-items: center;
		color: ${(p) => p.$info.Text};
		display: flex;
		flex-direction: row;
		//font-size: 0.8em;
		gap: 4px;
	}
`;

interface Props {
	children: ReactNode;
	color?: BadgeColor;
	hint?: ReactNode;
}

export const Badge = (p: Props) => {
	const color = p.color ?? BadgeColor.Default;
	const colorInfo = getBadgeColorInfo(color);
	return (
		<Root $info={colorInfo}>
			{p.hint && <RootHint>{p.hint}</RootHint>}
			<RootContent $info={colorInfo}>{p.children}</RootContent>
		</Root>
	);
};
