import { createContext, ReactNode, useContext } from "react";

export interface StyleContextInterface {
	IsInverted: boolean;
}

export const StyleContext = createContext<StyleContextInterface>({
	IsInverted: false,
});

interface Props {
	children: ReactNode;
	isInverted?: boolean;
}

export const StyleProvider = (p: Props) => {
	const st = useContext(StyleContext);
	const context: StyleContextInterface = {
		IsInverted: p.isInverted ?? st.IsInverted,
	};
	return <StyleContext.Provider value={context}>{p.children}</StyleContext.Provider>;
};
