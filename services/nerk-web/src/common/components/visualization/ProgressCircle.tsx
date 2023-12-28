import { StyleColor } from "@/src/common/style/StyleColor";
import styled from "styled-components";

const Root = styled.div`
	& {
		//border: 1px solid ${StyleColor.Border};
		border-radius: 100%;
		overflow: hidden;
	}
`;

const RootIndicator = styled.div<{
	$color: StyleColor | string;
	$percentage: number;
	$size: number;
}>`
	& {
		background: conic-gradient(${(p) => p.$color} ${(p) => p.$percentage}%, transparent 0);
		width: ${(p) => p.$size}px;
		height: ${(p) => p.$size}px;
	}
`;

interface Props {
	color: StyleColor | string;
	value: number; // 0-100
	size?: number;
}

// https://nikitahl.com/circle-progress-bar-css
export const ProgressCircle = (p: Props) => {
	return (
		<Root>
			<RootIndicator
				//
				$color={p.color}
				$percentage={p.value}
				$size={p.size ?? 12}
			/>
		</Root>
	);
};
