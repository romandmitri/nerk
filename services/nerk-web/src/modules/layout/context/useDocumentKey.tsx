import { useEffect } from "react";

interface Props {
	onEscape?: (e: KeyboardEvent) => void;
}

export const useDocumentKey = (p: Props) => {
	const isListen = Boolean(p.onEscape);

	const handleKey = (e: KeyboardEvent) => {
		if (e.key == "Escape" || e.keyCode == 27) {
			p.onEscape?.(e);
		}
	};

	useEffect(() => {
		if (isListen) {
			document.addEventListener("keydown", handleKey);
		}
		return () => {
			document.removeEventListener("keydown", handleKey);
		};
	}, [isListen]);
};
