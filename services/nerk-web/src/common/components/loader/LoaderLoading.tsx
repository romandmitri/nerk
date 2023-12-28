import { Symbol } from "@/src/common/components/symbol/Symbol";
import { TranslationContext } from "@/src/common/utility/translation/TranslationProvider";
import { useContext } from "react";
import styled, { keyframes } from "styled-components";

const RootAnimation = keyframes`
	from {
		opacity: 0;
	}
	to {
		opacity: 1;
	}
`;

const Root = styled.div`
	& {
		align-items: center;
		animation: ${RootAnimation} 200ms ease-out 400ms both;
		display: flex;
		flex: 1;
		flex-direction: row;
		justify-content: center;
		gap: 4px;
		padding: 12px;
	}

	& svg {
		display: inline-block;
	}
`;

interface Props {}

export const LoaderLoading = (p: Props) => {
	const tc = useContext(TranslationContext);
	return (
		<Root>
			<Symbol icon={"sync"} />
			<span>{tc.Translate("loading")}</span>
		</Root>
	);
};
