import { ButtonColor } from "@/src/common/components/button/ButtonColor";
import { ButtonIcon } from "@/src/common/components/button/ButtonIcon";
import { getLanguageInfoList } from "@/src/common/utility/translation/LanguageInfo";
import { TranslationContext } from "@/src/common/utility/translation/TranslationProvider";
import { LayoutDividerStripes } from "@/src/modules/layout/components/LayoutDividerStripes";
import { CurrentUserContext } from "@/src/modules/user/context/CurrentUserProvider";
import { useContext } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		align-items: stretch;
		display: flex;
		flex-direction: column;
		gap: 2px;
		min-width: 120px;
		padding: 4px;
		white-space: nowrap;
	}
`;

interface Props {}

export const ButtonLanguageMenu = (p: Props) => {
	const tc = useContext(TranslationContext);
	const uc = useContext(CurrentUserContext);
	const user = uc.User;

	const infoList = getLanguageInfoList();

	return (
		<Root>
			<div>{tc.Translate("user_language")}</div>
			<LayoutDividerStripes />
			{infoList.map((info) => {
				return (
					<ButtonIcon
						//
						key={info.Language}
						color={ButtonColor.SelectItem}
						isActive={info.Language == tc.Language}
						onClick={() => tc.LanguageSet(info.Language)}
					>
						{info.Name}
					</ButtonIcon>
				);
			})}
		</Root>
	);
};
