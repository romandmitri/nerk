import { ButtonIcon } from "@/src/common/components/button/ButtonIcon";
import { Spacer } from "@/src/common/components/layout/Spacer";
import { Symbol } from "@/src/common/components/symbol/Symbol";
import { TranslationContext } from "@/src/common/utility/translation/TranslationProvider";
import { CurrentUserContext } from "@/src/modules/user/context/CurrentUserProvider";
import { useContext } from "react";
import { useNavigate } from "react-router";

interface Props {}

export const ButtonLogout = (p: Props) => {
	const tc = useContext(TranslationContext);
	const uc = useContext(CurrentUserContext);

	const token = uc.TokenParse!;
	const date = new Date(token.exp * 1000);

	const navigate = useNavigate();

	const handleLogout = async () => {
		await uc.DoLogout();
	};

	return (
		<ButtonIcon
			//
			onClick={handleLogout}
			// tooltip={() => tc.TranslateLater("Session is valid until {date}", {
			// 	date: <b>{getDateAsDate(date)}</b>,
			// })}
		>
			<Symbol icon={"logout"} />
			<span>{tc.Translate("user_button_logout")}</span>
			<Spacer />
			{/*<DateStamp date={date} isTime={false} />*/}
		</ButtonIcon>
	);
};
