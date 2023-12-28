import { StyleColor } from "@/src/common/style/StyleColor";
import { TranslationContext } from "@/src/common/utility/translation/TranslationProvider";
import { useContext } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		align-items: center;
		color: ${StyleColor.TipBorder};
		display: flex;
		flex-direction: row;
		gap: 12px;
		justify-content: center;
		min-width: 180px;
	}
`;

const RootStripe = styled.div`
	& {
		border-bottom: 1px solid ${StyleColor.TipBorder};
		flex: 1;
	}
`;

interface Props {}

export const TipDivider = (p: Props) => {
	const tc = useContext(TranslationContext);
	return (
		<Root>
			<RootStripe />
			<span>{tc.Translate("user_login_or")}</span>
			<RootStripe />
		</Root>
	);
};
