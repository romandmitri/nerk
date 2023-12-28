import { TranslationContext } from "@/src/common/utility/translation/TranslationProvider";
import { useContext } from "react";

export const useTimeStampAsLocaleDate = (timestamp?: EpochTimeStamp): string | undefined => {
	const tc = useContext(TranslationContext);
	if (!timestamp) {
		return undefined;
	}
	const d = new Date(timestamp * 1000);
	return d.toLocaleDateString(tc.Language, {
		year: "numeric",
		month: "2-digit",
		day: "2-digit",
	});
};

export const useTimeStampAsLocaleDateTime = (timestamp: EpochTimeStamp): string => {
	return useTimeStampAsLocaleDate(timestamp) + " @ " + useTimeStampAsLocaleTime(timestamp);
};

export const useTimeStampAsLocaleTime = (timestamp?: EpochTimeStamp): string | undefined => {
	const tc = useContext(TranslationContext);
	if (!timestamp) {
		return undefined;
	}
	const d = new Date(timestamp * 1000);
	return d.toLocaleTimeString(tc.Language, {
		timeZoneName: "short",
	});
};
