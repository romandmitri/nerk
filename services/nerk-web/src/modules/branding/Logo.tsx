import { NerkLogoSquare } from "@/src/common/components/svg/Svg";
import { StyleContext } from "@/src/common/style/StyleProvider";
import { useContext } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		align-items: center;
		//align-items: start;
		display: flex;
		flex-direction: column;
		position: relative;
	}
`;

interface Props {
	height?: number;
	isVersion?: boolean;
}

export const Logo = (p: Props) => {
	const st = useContext(StyleContext);
	const height = p.height ?? 24;
	const width = (height * 100) / 100;
	return (
		<Root>
			<NerkLogoSquare height={height} width={width} />
		</Root>
	);
};
