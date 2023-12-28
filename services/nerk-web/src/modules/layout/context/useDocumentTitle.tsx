import { DocumentTitleParts, LayoutContext } from "@/src/modules/layout/context/LayoutProvider";
import { useContext, useEffect } from "react";

export const useDocumentTitle = (parts?: DocumentTitleParts) => {
	const lc = useContext(LayoutContext);
	useEffect(() => {
		lc.DocumentTitleSet(parts);
	}, [parts]);
};
