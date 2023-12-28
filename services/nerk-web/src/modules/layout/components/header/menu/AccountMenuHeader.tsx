import { GridRow } from "@/src/common/components/grid/GridRow";
import { StyleColor } from "@/src/common/style/StyleColor";
import { StyleCommon } from "@/src/common/style/StyleCommon";
import { TranslationContext } from "@/src/common/utility/translation/TranslationProvider";
import { CurrentUserContext } from "@/src/modules/user/context/CurrentUserProvider";
import { useContext } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		align-items: stretch;
		display: flex;
		flex-direction: column;
		//gap: 2px;
		padding-right: 2ch;
		min-width: 24ch;
		//margin: -${StyleCommon.ModalPadding}px;
		margin-bottom: ${StyleCommon.ModalPadding / 2}px;
		//white-space: nowrap;
		white-space: pre-wrap;
	}
`;

const RootIcon = styled.div`
	& {
		font-size: 2em;
	}
`;

const RootName = styled.h6`
	& {
		//color: ${StyleColor.Border};
		line-height: 1;
		font-weight: normal;
	}
`;

const RootSchool = styled.div`
	& {
		//font-size: 0.8em;
	}
`;

const RootEmail = styled.div`
	& {
		//font-size: 0.8em;
	}
`;

interface Props {}

export const AccountMenuHeader = (p: Props) => {
	const tc = useContext(TranslationContext);
	const uc = useContext(CurrentUserContext);

	const user = uc.User!;
	const token = uc.TokenParse!;

	return (
		<Root>
			<GridRow>
				{/*<RootIcon>*/}
				{/*	<Symbol icon={"account_circle"} />*/}
				{/*</RootIcon>*/}
				<div>
					<RootName>{user.details.name}</RootName>
					<RootEmail>{user.email}</RootEmail>
					{/*<AppVersion />*/}
				</div>
			</GridRow>

			{/*<RootSchool>{school?.details.name}</RootSchool>*/}
			{/*<DateStamp date={new Date(token.exp * 1000)} />*/}
			{/*<LayoutDividerStripes />*/}
		</Root>
	);
};
