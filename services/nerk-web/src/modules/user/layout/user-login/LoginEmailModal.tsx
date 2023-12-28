import { ButtonIcon } from "@/src/common/components/button/ButtonIcon";
import { getModalColorInfo, ModalColor } from "@/src/common/components/modal/ModalColor";
import { ModalContent } from "@/src/common/components/modal/ModalContent";
import { ModalFooter } from "@/src/common/components/modal/ModalFooter";
import { ModalHeader } from "@/src/common/components/modal/ModalHeader";
import { ModalContentFunctionProps } from "@/src/common/components/modal/ModalInstruction";
import { Symbol } from "@/src/common/components/symbol/Symbol";
import { TranslationContext } from "@/src/common/utility/translation/TranslationProvider";
import { useContext } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		display: flex;
		flex-direction: column;
		gap: 4px;
		width: 480px;
	}
`;

interface Props {
	m: ModalContentFunctionProps;
	email: string;
}

export const LoginEmailModal = (p: Props) => {
	const tc = useContext(TranslationContext);
	const colorInfo = getModalColorInfo(ModalColor.Green);
	return (
		<Root>
			<ModalHeader
				//
				css={colorInfo.Header}
				icon={"forward_to_inbox"}
				// icon={"link"}
				// icon={"mail_lock"}
				title={tc.Translate("user_login_modal_title")}
			/>
			<ModalContent>
				<p>
					{tc.Translate("user_login_modal_content", {
						mail: <b>{p.email}</b>,
					})}
				</p>
			</ModalContent>
			<ModalFooter>
				<ButtonIcon color={colorInfo.Button} onClick={p.m.onClose}>
					<Symbol icon={"check"} />
					<span>{tc.Translate("button_ok")}</span>
				</ButtonIcon>
			</ModalFooter>
		</Root>
	);
};
