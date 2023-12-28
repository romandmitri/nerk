import { Field } from "@/src/common/components/field/Field";
import { FieldValidationTrigger, FieldValidationTriggerDefault } from "@/src/common/components/field/validator/FieldValidationTrigger";
import {
	FieldValidator,
	FieldValidatorResponse,
	getValidatorResponse,
	useFieldValidatorResponse,
} from "@/src/common/components/field/validator/FieldValidator";
import { StyleColor } from "@/src/common/style/StyleColor";
import { FocusEvent, ReactNode, useRef, useState } from "react";
import styled from "styled-components";

const RootContent = styled.div`
	& {
		align-items: flex-start;
		display: flex;
		flex: 1;
		flex-direction: row;
	}
`;

// https://css-tricks.com/the-cleanest-trick-for-autogrowing-textareas/
const RootGrow = styled.div`
	& {
		display: grid;
		flex: 1;
	}

	&::after {
		border: 1px solid transparent;
		color: ${StyleColor.Text};
		content: attr(data-replicated-value) " ";
		font: inherit;
		grid-area: 1 / 1 / 2 / 2;
		outline: none;
		padding: 1ch;
		visibility: hidden;
		white-space: pre-wrap;
	}
`;

const RootTextarea = styled.textarea`
	& {
		background: ${StyleColor.Background};
		border: 1px solid ${StyleColor.Border};
		color: ${StyleColor.Text};
		font: inherit;
		grid-area: 1 / 1 / 2 / 2;
		outline: none;
		padding: 1ch;
	}

	& {
		overflow: hidden;
		resize: none;
	}

	&:focus,
	&:hover {
		//background: ${StyleColor.Text};
		//border-color: ${StyleColor.Text};
		//color: ${StyleColor.Background};
		outline: none;
	}
`;

interface Props {
	isFocus?: boolean;
	label?: ReactNode;
	description?: ReactNode;
	onChange?: (v: string, vr: FieldValidatorResponse) => void;
	placeholder?: string;
	validationTriggers?: FieldValidationTrigger[];
	validators?: FieldValidator<string>[];
	value?: string;
}

/** @deprecated TODO: reidenzon - Refactor into {@link FormikTextarea} instead! */
export const FieldEditTextarea = (p: Props) => {
	const validationTriggers = p.validationTriggers || FieldValidationTriggerDefault;
	const isValidateOnChange = validationTriggers.includes(FieldValidationTrigger.OnChange);
	const isValidateOnFocus = validationTriggers.includes(FieldValidationTrigger.OnFocus);

	const [validation, setValidation] = useFieldValidatorResponse();

	const [replicatedValue, setReplicatedValue] = useState<string | undefined>(p.value);
	const refTextarea = useRef<HTMLTextAreaElement>(null);

	// const handleInputChange = (e: ChangeEvent<HTMLInputElement>) => {
	const handleInputChange = () => {
		const value = refTextarea.current!.value;
		let vr = validation;
		if (isValidateOnChange) {
			vr = getValidatorResponse(value, p.validators);
			setValidation(vr);
		}
		if (p.onChange) {
			p.onChange(value, vr);
		}
	};

	const handleInputFocus = (e: FocusEvent<HTMLTextAreaElement>) => {
		const value = e.target.value;
		if (isValidateOnFocus) {
			setValidation(getValidatorResponse(value, p.validators));
		}
	};

	const handleDeleteClick = () => {
		refTextarea.current!.value = "";
		refTextarea.current!.focus();
		handleInputChange();
	};

	return (
		<Field label={p.label} description={p.description} validation={validation}>
			<RootContent>
				<RootGrow data-replicated-value={replicatedValue}>
					<RootTextarea
						autoFocus={p.isFocus}
						defaultValue={p.value}
						onChange={handleInputChange}
						onInput={() => {
							setReplicatedValue(refTextarea.current!.value);
						}}
						onFocus={handleInputFocus}
						placeholder={p.placeholder}
						ref={refTextarea}
					/>
				</RootGrow>
				{/*<ButtonIcon onClick={handleDeleteClick}>*/}
				{/*	<Backspace />*/}
				{/*</ButtonIcon>*/}
			</RootContent>
		</Field>
	);
};
