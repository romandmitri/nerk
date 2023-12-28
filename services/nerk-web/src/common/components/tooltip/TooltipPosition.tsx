import { CSSProperties } from "react";

export const getTooltipPositionStyle = (target: HTMLDivElement, tooltip: HTMLDivElement): CSSProperties => {
	const style: CSSProperties = {};

	const tar = target.getBoundingClientRect();
	const tip = tooltip.getBoundingClientRect();

	// Align [top center] of target.
	let x = tar.x + tar.width / 2 - tip.width / 2;
	let y = tar.y - tip.height;

	// Limit to [right] side.
	x = Math.min(x, window.innerWidth - tip.width);

	// Swap to [bottom] position if no space above.
	if (y < 0) y = tar.y + tar.height;

	style.width = `${tip.width}px`;
	style.height = `${tip.height}px`;
	style.left = `${x}px`;
	style.top = `${y}px`;

	return style;
};
