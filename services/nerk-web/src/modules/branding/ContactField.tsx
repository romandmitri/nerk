import { SymbolIcon } from "@/src/common/components/symbol/Symbol";
import { ReactNode } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		align-items: center;
		display: flex;
		flex-direction: row;
		gap: 4px;
	}
`;

const RootIcon = styled.div`
	& {
		//background: red;
		//font-size: 0.8em;
		min-width: 24px;
		text-align: right;
	}
`;

const RootContent = styled.div`
	& {
	}
`;

interface Props {
	icon?: SymbolIcon;
	children?: ReactNode;
}

export const ContactField = (p: Props) => {
	return (
		<Root>
			{/*<RootIcon>{p.icon && <Symbol icon={p.icon} />}</RootIcon>*/}
			<RootContent>{p.children}</RootContent>
		</Root>
	);
};
