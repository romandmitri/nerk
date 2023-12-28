export const ArraySwap = <Type>(arr: Array<Type>, a: number, b: number): Array<Type> => {
	const arrNew = [...arr];
	const tmp = arrNew[a];
	arrNew[a] = arrNew[b];
	arrNew[b] = tmp;
	return arrNew;
};
