import { ButtonColor } from "@/src/common/components/button/ButtonColor";
import { ButtonIcon } from "@/src/common/components/button/ButtonIcon";
import { Symbol } from "@/src/common/components/symbol/Symbol";
import { StyleContext } from "@/src/common/style/StyleProvider";
import { TranslationContext } from "@/src/common/utility/translation/TranslationProvider";
import { AccountMenu } from "@/src/modules/layout/components/header/menu/AccountMenu";
import { CurrentUserContext } from "@/src/modules/user/context/CurrentUserProvider";
import { useContext } from "react";

interface Props {}

export const ButtonAccount = (p: Props) => {
	const tc = useContext(TranslationContext);
	const uc = useContext(CurrentUserContext);
	const st = useContext(StyleContext);

	const user = uc.User;
	const name = user?.details.name;
	// const name = getStringAcronym(user?.details.name);

	const color = st.IsInverted ? ButtonColor.TextInverted : ButtonColor.Text;

	return (
		<ButtonIcon
			//
			color={color}
			onClickPopup={() => <AccountMenu />}
			// tooltip={() => tc.TranslateLater("Account")}
		>
			<Symbol icon={"account_circle"} />
			<span>{name}</span>
		</ButtonIcon>
	);
};
