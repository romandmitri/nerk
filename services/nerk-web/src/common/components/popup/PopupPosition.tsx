import { CSSProperties } from "react";

export const getPopupPositionStyle = (target: HTMLElement, popup: HTMLElement): CSSProperties => {
	const style: CSSProperties = {};

	const tar = target.getBoundingClientRect();
	const pop = popup.getBoundingClientRect();

	// Align [left bottom] of target.
	let x = tar.x;
	let y = tar.y + tar.height;

	// Limit to [right] side.
	x = Math.min(x, window.innerWidth - pop.width);

	// Limit y [bottom] side.
	y = Math.min(y, window.innerHeight - pop.height);

	style.width = `${pop.width}px`;
	style.height = `${pop.height}px`;
	style.left = `${x}px`;
	style.top = `${y}px`;

	return style;
};
