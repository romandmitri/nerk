import { DotStep } from "@/src/common/components/dot-stepper/DotStep";
import styled from "styled-components";

const Root = styled.div`
	& {
		align-items: center;
		display: flex;
		flex-direction: row;
		font-size: 0.8em;
		//gap: 4px;
	}
`;

interface Props {
	step: number;
	steps: number;
	onStep: (s: number) => void;
}

export const DotStepper = (p: Props) => {
	const stepList = Array.from({ length: p.steps }, (v, i) => i);
	return (
		<Root>
			{stepList.map((n) => {
				const isActive = n == p.step;
				return (
					<DotStep
						//
						key={"" + n}
						isActive={isActive}
						onClick={() => p.onStep(n)}
					/>
				);
			})}
		</Root>
	);
};
