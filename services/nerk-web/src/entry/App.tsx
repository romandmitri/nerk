import {ModalProvider} from "@/src/common/components/modal/ModalProvider";
import {StyleGlobal} from "@/src/common/style/StyleGlobal";
import {TranslationProvider} from "@/src/common/utility/translation/TranslationProvider";
import {AppRouter} from "@/src/entry/router/AppRouter";
import {LayoutProvider} from "@/src/modules/layout/context/LayoutProvider";
import {store} from "@/src/modules/redux/store";
import {CurrentUserProvider} from "@/src/modules/user/context/CurrentUserProvider";
import {Provider} from "react-redux";
import {Outlet} from "react-router";
import styled from "styled-components";

// TODO: reidenzon - Using [position: fixed] is NOT good for printing [LayoutBlank] views!
const Root = styled.div`
	& {
		display: flex;
		flex-direction: column;
		position: fixed;
		top: 0;
		left: 0;
		right: 0;
		bottom: 0;
	}
`;

export const App = () => {
	return <AppRouter />;
};

export const AppRoot = () => {
	return (
		// <StrictMode>
		<Root>
			<StyleGlobal />
			<LayoutProvider>
				<TranslationProvider>
					<Provider store={store}>
						<ModalProvider>
							<CurrentUserProvider>
								<Outlet />
							</CurrentUserProvider>
						</ModalProvider>
					</Provider>
				</TranslationProvider>
			</LayoutProvider>
		</Root>
		// </StrictMode>
	);
};
