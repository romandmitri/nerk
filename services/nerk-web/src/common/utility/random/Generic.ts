import { getRandomInt } from "@/src/common/utility/random/Number";

export const getRandomItem = <T = any>(inList: T[]): T | undefined => {
	// return inList[Math.floor(Math.random()*inList.length)];
	return inList[getRandomInt(0, inList.length - 1)];
};
