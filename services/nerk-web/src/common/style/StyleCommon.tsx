import { StyleColor } from "@/src/common/style/StyleColor";
import { css } from "styled-components";

const ModalPadding = 16;

export const StyleCommon = {
	BoxShadow: css`
		box-shadow: 0 1px 3px ${StyleColor.Shadow};
	`,
	Header: css`
		// box-shadow: 0 1px 3px ${StyleColor.Shadow};
		//background: ${StyleColor.BackgroundHeader};
		//border-bottom: 1px solid ${StyleColor.Border};
		//border-bottom: 2px solid ${StyleColor.Background};
		//border-bottom: 1px solid transparent;
		//padding-top: ${ModalPadding}px;
	`,
	LayoutRoot: css`
		& {
			display: flex;
			flex: 1;
			flex-direction: column;
			//padding-top: ${ModalPadding / 2}px;
			padding-bottom: ${ModalPadding}px;
		}
	`,
	LayoutWidth: css`
		& {
			box-sizing: border-box;
			flex: 1;

			width: 100%;
			//max-width: 480px;
			//max-width: 640px;
			//max-width: 840px;
			//max-width: 1200px;

			padding: 0 8px;
		}
	`,
	ModalPadding: ModalPadding,
};
