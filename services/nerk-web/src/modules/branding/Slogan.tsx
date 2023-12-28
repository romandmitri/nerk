import { StyleColor } from "@/src/common/style/StyleColor";
import styled from "styled-components";

const Root = styled.div`
	& {
		//color: ${StyleColor.TextDim};
		//font-weight: bold;
		//font-weight: lighter;
	}
`;

interface Props {}

export const Slogan = (p: Props) => {
	const slogan = "Yard duty schedules.";
	// const slogan = "Yard duty schedules, done.";
	// const slogan = "Finish the schedule, do something else."
	return <Root>{slogan}</Root>;
};
