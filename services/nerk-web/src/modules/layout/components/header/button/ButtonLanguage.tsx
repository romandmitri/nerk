import { ButtonColor } from "@/src/common/components/button/ButtonColor";
import { ButtonIcon } from "@/src/common/components/button/ButtonIcon";
import { Symbol } from "@/src/common/components/symbol/Symbol";
import { StyleContext } from "@/src/common/style/StyleProvider";
import { Language } from "@/src/common/utility/translation/Language";
import { getLanguageInfo } from "@/src/common/utility/translation/LanguageInfo";
import { TranslationContext } from "@/src/common/utility/translation/TranslationProvider";
import { useContext } from "react";

interface Props {}

export const ButtonLanguage = (p: Props) => {
	const tc = useContext(TranslationContext);
	const st = useContext(StyleContext);

	const info = getLanguageInfo(tc.Language);

	const color = st.IsInverted ? ButtonColor.TextInverted : ButtonColor.Text;

	const handleToggle = () => {
		tc.LanguageSet(tc.Language == Language.EnglishCanada ? Language.FrenchCanada : Language.EnglishCanada);
	};

	return (
		<ButtonIcon
			//
			color={color}
			onClick={handleToggle}
			// onClickPopup={<ButtonLanguageMenu />}
			tooltip={() => tc.Translate("user_language")}
		>
			<Symbol icon={"language"} />
			<span>{info.NameShort}</span>
		</ButtonIcon>
	);
};
