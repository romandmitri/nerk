import { LocalStorageKey } from "@/src/common/adapters/localStorage/LocalStorageKey";
import { ButtonColor } from "@/src/common/components/button/ButtonColor";
import { ButtonIcon } from "@/src/common/components/button/ButtonIcon";
import { FormikInputText } from "@/src/common/components/formik/field/FormikInputText";
import { Spacer } from "@/src/common/components/layout/Spacer";
import { ModalContent } from "@/src/common/components/modal/ModalContent";
import { ModalFooter } from "@/src/common/components/modal/ModalFooter";
import { ModalContext } from "@/src/common/components/modal/ModalProvider";
import { Symbol } from "@/src/common/components/symbol/Symbol";
import { StyleColor } from "@/src/common/style/StyleColor";
import { StyleCommon } from "@/src/common/style/StyleCommon";
import { generateGuid } from "@/src/common/utility/guid/GUID";
import { TranslationContext } from "@/src/common/utility/translation/TranslationProvider";
import { CurrentUserContext } from "@/src/modules/user/context/CurrentUserProvider";
import { LoginEmailModal } from "@/src/modules/user/layout/user-login/LoginEmailModal";
import { useLazyUserLoginEmailQuery } from "@/src/modules/user/redux/ApiCoreUser";
import { UserLoginEmailRequest } from "@/src/modules/user/redux/contracts/UserLoginEmail";
import { FormikProvider, useFormik } from "formik";
import React, { useContext } from "react";
import styled from "styled-components";
import { object, string } from "yup";

const Root = styled.form`
	& {
		//border: 1px solid ${StyleColor.Border};
		//border-radius: 4px;
		//padding: 4px;
		display: flex;
		flex-direction: column;
		gap: 4px;
		width: 320px;
	}
`;

const RootContent = styled.div`
	& {
		background: ${StyleColor.BackgroundCard};
		//border-top-right-radius: ${StyleCommon.ModalPadding}px;
		// border: 1px solid ${StyleColor.Border};
		//border-radius: 4px;
		overflow: hidden;
		padding: ${StyleCommon.ModalPadding}px;
	}
`;

interface State {
	email?: string;
}

interface Props {}

export const LoginEmail = (p: Props) => {
	const tc = useContext(TranslationContext);
	const mc = useContext(ModalContext);
	const uc = useContext(CurrentUserContext);

	const [apiLogin, apiLoginState] = useLazyUserLoginEmailQuery();

	const formik = useFormik<State>({
		initialValues: {
			email: localStorage.getItem(LocalStorageKey.UserEmail) ?? undefined,
		},
		validationSchema: object({
			email: string()
				.required(() => tc.Translate("field_required"))
				.email(() => tc.Translate("field_email_invalid")),
		}),
		onSubmit: async (s: State) => {
			await apiLogin({
				email: s.email!,
			} as UserLoginEmailRequest).unwrap();
			mc.AddModal({
				guid: generateGuid(),
				isDismissible: false,
				content: (m) => {
					return <LoginEmailModal m={m} email={s.email!} />;
				},
			});
		},
	});

	return (
		<FormikProvider value={formik}>
			<Root onSubmit={formik.handleSubmit}>
				<RootContent>
					<ModalContent>
						<h1>{tc.Translate("user_button_login")}</h1>
						<FormikInputText
							//
							label={tc.Translate("user_email")}
							name={"email"}
						/>
					</ModalContent>
					<ModalFooter>
						<Spacer />
						<ButtonIcon
							//
							color={ButtonColor.TextGreen}
							// isDisabled={!formik.isValid}
							isLoading={formik.isSubmitting}
							onClick={() => formik.handleSubmit()}
						>
							<Symbol icon={"login"} />
							<span>{tc.Translate("user_button_login")}</span>
						</ButtonIcon>
					</ModalFooter>
				</RootContent>
			</Root>
		</FormikProvider>
	);
};
