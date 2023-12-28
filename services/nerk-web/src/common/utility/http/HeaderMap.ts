import { Header } from "@/src/common/utility/http/Header";
import { HeaderValue } from "@/src/common/utility/http/HeaderValue";

export type HeaderMap = {
	[key in Header]: string;
};

export const getHeader = (hm: HeaderMap, ...hl: Header[]): HeaderValue | undefined => {
	for (const key in hm) {
		for (let i = 0; i < hl.length; i++) {
			const h = hl[i];
			if (key.toLowerCase() == h.toLowerCase()) {
				return {
					header: h,
					value: hm[key as Header],
				};
			}
		}
	}
	return undefined;
};

export const getHeaderList = (hm: HeaderMap): HeaderValue[] => {
	const hl: HeaderValue[] = [];
	for (const key in hm) {
		const v = hm[key as Header];
		hl.push({
			header: key as Header,
			value: v,
		});
	}
	return hl;
};
