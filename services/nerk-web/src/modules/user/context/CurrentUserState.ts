export enum CurrentUserState {
	Booting = "booting",
	Blank = "blank",
	// Authenticating = "authenticating",
	// Storage = "in-local-storage",
	Fetching = "in-local-storage-and-fetching",
	Loaded = "in-local-storage-and-fetched",
}

export const CurrentUserStateLoaded = [CurrentUserState.Blank, CurrentUserState.Loaded];

export const CurrentUserStateAuthenticatedMaybe = [
	CurrentUserState.Booting,
	// CurrentUserState.Authenticating,
	// CurrentUserState.Storage,
	CurrentUserState.Fetching,
	CurrentUserState.Loaded,
];

export const CurrentUserStateAuthenticatedForSure = [
	// CurrentUserState.Booting,
	// CurrentUserState.Authenticating,
	// CurrentUserState.Storage,
	// CurrentUserState.Fetching,
	CurrentUserState.Loaded,
];
