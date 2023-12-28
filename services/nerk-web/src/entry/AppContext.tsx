import { TranslationContext, TranslationContextInterface } from "@/src/common/utility/translation/TranslationProvider";
import { CurrentUserContext, CurrentUserContextInterface } from "@/src/modules/user/context/CurrentUserProvider";
import { useContext } from "react";

export interface AppContext {
	tc: TranslationContextInterface;
	uc: CurrentUserContextInterface;
}

export const useAppContext = (): AppContext => {
	return {
		tc: useContext(TranslationContext),
		uc: useContext(CurrentUserContext),
	};
};
