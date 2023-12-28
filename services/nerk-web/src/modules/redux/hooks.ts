import { AppDispatch, RootState } from "@/src/modules/redux/store";
import { TypedUseSelectorHook, useDispatch, useSelector } from "react-redux";

// https://redux.js.org/usage/usage-with-typescript#define-typed-hooks
export const useAppDispatch: () => AppDispatch = useDispatch;
export const useAppSelector: TypedUseSelectorHook<RootState> = useSelector;
