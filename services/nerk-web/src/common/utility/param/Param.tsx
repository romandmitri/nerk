type newParamStringMap = {
	[key in string]: string | string[] | undefined | number;
};

export const getParamString = (base: string, map: newParamStringMap): string => {
	const p = new URLSearchParams();
	for (let k in map) {
		const v = map[k];
		if (v == undefined) {
			continue;
		}
		if (Array.isArray(v)) {
			v.forEach((v) => p.append(k, v));
		}
		p.set(k, v + "");
	}
	const out = p.toString();
	if (!out.length) {
		return base + "";
	}
	return base + "?" + out;
};

export const setParamKey = (k: string, v?: string) => {
	return (prev: URLSearchParams): URLSearchParams => {
		if (v == undefined || v == "") {
			prev.delete(k);
		} else {
			prev.set(k, v);
		}
		return prev;
	};
};
