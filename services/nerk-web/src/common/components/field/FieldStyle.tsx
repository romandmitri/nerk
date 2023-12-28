import {StyleColor} from "@/src/common/style/StyleColor";
import {css} from "styled-components";

/** @deprecated TODO: reidenzon - Move to {@link StyleCommon} perhaps?! */
export const FieldStyle = {
	Rest: css`
		& {
			background: transparent;
			//border: 1px solid transparent;
			border: none;
			border-top: 1px solid transparent;
			border-bottom: 1px dotted ${StyleColor.FieldBorder};
			box-sizing: border-box;
			color: ${StyleColor.Text};
			outline: none;
		}

		&[type="email"],
		&[type="number"],
		&[type="password"],
		&[type="text"],
		&[type="time"] {
			height: 1.4em;
		}
	`,
	Active: css`
		& {
			background: ${StyleColor.FieldHighlight};
			//border: 1px solid transparent;
			border: none;
			border-top: 1px solid transparent;
			border-bottom: 1px dotted ${StyleColor.Blue};
			color: ${StyleColor.Text};
			outline: none;
		}
	`,
};
