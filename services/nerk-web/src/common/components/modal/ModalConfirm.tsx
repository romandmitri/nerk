import { ButtonColor } from "@/src/common/components/button/ButtonColor";
import { ButtonIcon } from "@/src/common/components/button/ButtonIcon";
import { getModalColorInfo, ModalColor } from "@/src/common/components/modal/ModalColor";
import { ModalFooter } from "@/src/common/components/modal/ModalFooter";
import { ModalHeader } from "@/src/common/components/modal/ModalHeader";
import { ModalContentFunctionProps } from "@/src/common/components/modal/ModalInstruction";
import { Symbol, SymbolIcon } from "@/src/common/components/symbol/Symbol";
import { TranslationContext } from "@/src/common/utility/translation/TranslationProvider";
import { ReactNode, useContext } from "react";
import styled from "styled-components";

const Root = styled.div`
	& {
		display: flex;
		flex-direction: column;
		gap: 4px;
		width: 320px;
	}
`;

interface Props {
	m: ModalContentFunctionProps;
	color?: ModalColor;
	icon?: SymbolIcon;
	title: ReactNode;
	content?: ReactNode;
	onConfirm: () => void;
}

export const ModalConfirm = (p: Props) => {
	const tc = useContext(TranslationContext);
	const colorInfo = getModalColorInfo(p.color ?? ModalColor.Default);

	const handleConfirm = async () => {
		p.onConfirm();
		p.m.onClose();
	};

	return (
		<Root>
			<ModalHeader css={colorInfo.Header} icon={p.icon} title={p.title} />
			{p.content && <div>{p.content}</div>}
			<ModalFooter>
				<ButtonIcon color={ButtonColor.TextDim} onClick={p.m.onClose}>
					<Symbol icon={"undo"} />
					<span>{tc.Translate("button_no")}</span>
				</ButtonIcon>
				<ButtonIcon color={colorInfo.Button} onClick={handleConfirm}>
					<Symbol icon={"check"} />
					<span>{tc.Translate("button_yes")}</span>
				</ButtonIcon>
			</ModalFooter>
		</Root>
	);
};
